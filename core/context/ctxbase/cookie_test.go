package ctxbase

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/internal/testauth"
	"github.com/gorilla/sessions"
)

// loginTestUser is an account the tests sign in as.
type loginTestUser struct {
	id           string
	identifier   string
	passwordHash string
}

func (u *loginTestUser) GetID() string           { return u.id }
func (u *loginTestUser) GetIdentifier() string   { return u.identifier }
func (u *loginTestUser) GetPasswordHash() string { return u.passwordHash }

// useLoginUser makes users the accounts LoginUser can find, through
// sessionguard, with a config in appEnv ("" leaves it unset), for the rest of
// the test.
func useLoginUser(t *testing.T, appEnv string, users ...user.IUser) {
	t.Helper()
	previousConfig, previousStore := apptest.Config(), auth.Store
	t.Cleanup(func() { apptest.SetConfig(previousConfig); auth.Store = previousStore })
	apptest.SetConfig(config.New())
	if appEnv != "" {
		apptest.Config().AppEnv, _ = config.ParseEnv(appEnv)
	}
	auth.Store = sessions.NewCookieStore(
		[]byte("0123456789abcdef0123456789abcdef"),
		[]byte("0123456789abcdef0123456789abcdef"),
	)
	testauth.Use(t, users...)
}

func TestLoginUserEmitsOneValidAuthCookie(t *testing.T) {
	passwordHash, err := HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	testUser := &loginTestUser{
		id:           "42",
		identifier:   "user@example.com",
		passwordHash: passwordHash,
	}
	useLoginUser(t, "development", testUser)

	oldRequest := httptest.NewRequest("GET", "/admin", nil)
	oldResponse := httptest.NewRecorder()
	oldSession, err := auth.Store.New(oldRequest, apptest.Config().SessionCookieName())
	if err != nil {
		t.Fatalf("create old session: %v", err)
	}
	oldSession.Values["user_id"] = "7"
	oldSession.Values["stale"] = "must not survive login"
	if err := oldSession.Save(oldRequest, oldResponse); err != nil {
		t.Fatalf("save old session: %v", err)
	}
	oldAuthCookie := oldResponse.Result().Cookies()[0]

	request := httptest.NewRequest("POST", "http://localhost/admin/login", nil)
	request.AddCookie(oldAuthCookie)
	request.AddCookie(&http.Cookie{
		Name:  apptest.Config().CSRFCookieName(),
		Value: "not-a-valid-secure-cookie",
	})
	response := httptest.NewRecorder()
	ctx := NewContext(request, response)

	loggedInUser, err := ctx.LoginUser(testUser.identifier, "correct horse battery staple")
	if err != nil {
		t.Fatalf("login user: %v", err)
	}
	if loggedInUser.GetID() != testUser.id {
		t.Fatalf("logged in user ID = %q, want %q", loggedInUser.GetID(), testUser.id)
	}

	var authCookies int
	var authCookie *http.Cookie
	for _, cookie := range response.Result().Cookies() {
		if cookie.Name == apptest.Config().SessionCookieName() {
			authCookies++
			authCookie = cookie
		}
	}
	if authCookies != 1 {
		t.Fatalf("auth cookies = %d, want exactly one; Set-Cookie: %v", authCookies, response.Header().Values("Set-Cookie"))
	}
	if authCookie.Value == oldAuthCookie.Value {
		t.Fatal("successful login did not rotate the auth cookie")
	}
	if authCookie.Secure {
		t.Fatal("a development auth cookie over loopback HTTP must not be marked Secure")
	}

	var csrfCookies int
	for _, cookie := range response.Result().Cookies() {
		if cookie.Name != apptest.Config().CSRFCookieName() {
			continue
		}
		csrfCookies++
		if cookie.MaxAge >= 0 {
			t.Fatalf("CSRF cookie MaxAge = %d, want an expired cookie", cookie.MaxAge)
		}
	}
	if csrfCookies != 1 {
		t.Fatalf("CSRF cookies = %d, want exactly one; Set-Cookie: %v", csrfCookies, response.Header().Values("Set-Cookie"))
	}

	authenticatedRequest := httptest.NewRequest("GET", "/admin", nil)
	authenticatedRequest.AddCookie(authCookie)
	session, err := auth.Store.Get(authenticatedRequest, apptest.Config().SessionCookieName())
	if err != nil {
		t.Fatalf("decode auth cookie: %v", err)
	}
	if session.Values["user_id"] != testUser.id {
		t.Fatalf("session user ID = %#v, want %q", session.Values["user_id"], testUser.id)
	}
	if stale := session.Values["stale"]; stale != nil {
		t.Fatalf("new session retained stale value %v", stale)
	}
}

// A deployment that never sets AppEnv used to run with development settings,
// so the session cookie went out without Secure on a public host over plain
// HTTP (or behind a proxy ending TLS). Without AppEnv, the settings are
// production's, whatever the Host: a reverse proxy on the same machine
// forwards public traffic with a loopback Host (nginx's default), which also
// used to drop Secure.
func TestLoginCookieIsSecureOnAPublicHostWithoutAppEnv(t *testing.T) {
	passwordHash, err := HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	testUser := &loginTestUser{id: "42", identifier: "user@example.com", passwordHash: passwordHash}
	useLoginUser(t, "", testUser)

	for _, target := range []string{"http://admin.example.com/admin/login", "http://127.0.0.1:3333/admin/login"} {
		request := httptest.NewRequest("POST", target, nil)
		request.Header.Set("X-Forwarded-Proto", "https")
		response := httptest.NewRecorder()
		ctx := NewContext(request, response)
		if _, err := ctx.LoginUser(testUser.identifier, "correct horse battery staple"); err != nil {
			t.Fatalf("login user: %v", err)
		}
		var authCookie *http.Cookie
		for _, cookie := range response.Result().Cookies() {
			if cookie.Name == apptest.Config().SessionCookieName() {
				authCookie = cookie
			}
		}
		if authCookie == nil {
			t.Fatalf("%s: no auth cookie; Set-Cookie: %v", target, response.Header().Values("Set-Cookie"))
		}
		if !authCookie.Secure {
			t.Errorf("%s: the session cookie is not Secure: %s", target, response.Header().Values("Set-Cookie"))
		}
	}
}

// Form drafts bind to an ID kept beside the CSRF token, in Iridium's own
// cookie whatever the app's guard. A CSRF cookie this app can't read (signed
// by an earlier deployment's key) is replaced, and the ID it is given lasts.
func TestGetFormBindingIDReplacesAStaleCSRFCookie(t *testing.T) {
	useLoginUser(t, "")

	request := httptest.NewRequest("GET", "http://localhost/admin", nil)
	request.AddCookie(&http.Cookie{
		Name:  apptest.Config().CSRFCookieName(),
		Value: "signed-by-a-previous-app-instance",
	})
	response := httptest.NewRecorder()
	ctx := NewContext(request, response)

	bindingID := ctx.GetFormBindingID()
	if bindingID == "" {
		t.Fatal("GetFormBindingID returned an empty binding for a stale cookie")
	}
	if again := ctx.GetFormBindingID(); again != bindingID {
		t.Fatalf("a second GetFormBindingID in the request = %q, want %q", again, bindingID)
	}

	var replacement *http.Cookie
	written := 0
	for _, cookie := range response.Result().Cookies() {
		switch cookie.Name {
		case apptest.Config().CSRFCookieName():
			replacement = cookie
			written++
		case apptest.Config().SessionCookieName():
			t.Fatalf("the binding was written to the session cookie: %v", response.Header().Values("Set-Cookie"))
		}
	}
	if written != 1 {
		t.Fatalf("CSRF cookies written = %d, want 1: %v", written, response.Header().Values("Set-Cookie"))
	}
	if replacement.Value == "signed-by-a-previous-app-instance" {
		t.Fatal("stale CSRF cookie was not replaced")
	}

	followUpRequest := httptest.NewRequest("GET", "http://localhost/admin", nil)
	followUpRequest.AddCookie(replacement)
	followUpContext := NewContext(followUpRequest, httptest.NewRecorder())
	if followUpID := followUpContext.GetFormBindingID(); followUpID != bindingID {
		t.Fatalf("replacement cookie binding = %q, want %q", followUpID, bindingID)
	}
}
