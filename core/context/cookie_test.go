package context

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/gorilla/sessions"
)

type loginTestUser struct {
	id           uint
	identifier   string
	passwordHash string
}

func (u *loginTestUser) GetID() uint {
	return u.id
}

func (u *loginTestUser) GetIdentifier() string {
	return u.identifier
}

func (u *loginTestUser) GetPasswordHash() string {
	return u.passwordHash
}

func (u *loginTestUser) GetByID(id uint) (user.IUser, error) {
	if id != u.id {
		return nil, errors.New("user not found")
	}
	return u, nil
}

func (u *loginTestUser) GetByIdentifier(identifier string) (user.IUser, error) {
	if identifier != u.identifier {
		return nil, errors.New("user not found")
	}
	return u, nil
}

func TestLoginUserEmitsOneValidAuthCookie(t *testing.T) {
	previousConfig := config.Config
	previousStore := auth.Store
	previousUserFactory := user.UserFactory
	t.Cleanup(func() {
		config.Config = previousConfig
		auth.Store = previousStore
		user.UserFactory = previousUserFactory
	})

	passwordHash, err := HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	testUser := &loginTestUser{
		id:           42,
		identifier:   "user@example.com",
		passwordHash: passwordHash,
	}
	user.UserFactory = func() user.IUser {
		return testUser
	}
	config.Config = config.NewIridiumConfig()
	config.Config.AppEnv = config.EnvDevelopment
	auth.Store = sessions.NewCookieStore(
		[]byte("0123456789abcdef0123456789abcdef"),
		[]byte("0123456789abcdef0123456789abcdef"),
	)

	oldRequest := httptest.NewRequest("GET", "/admin", nil)
	oldResponse := httptest.NewRecorder()
	oldSession, err := auth.Store.New(oldRequest, config.Config.SessionCookieName())
	if err != nil {
		t.Fatalf("create old session: %v", err)
	}
	oldSession.Values["user_id"] = uint(7)
	oldSession.Values["stale"] = "must not survive login"
	if err := oldSession.Save(oldRequest, oldResponse); err != nil {
		t.Fatalf("save old session: %v", err)
	}
	oldAuthCookie := oldResponse.Result().Cookies()[0]

	request := httptest.NewRequest("POST", "http://localhost/admin/login", nil)
	request.AddCookie(oldAuthCookie)
	request.AddCookie(&http.Cookie{
		Name:  config.Config.CSRFCookieName(),
		Value: "not-a-valid-secure-cookie",
	})
	response := httptest.NewRecorder()
	ctx := NewContext(request, response)

	loggedInUser, err := ctx.LoginUser(testUser.identifier, "correct horse battery staple")
	if err != nil {
		t.Fatalf("login user: %v", err)
	}
	if loggedInUser.GetID() != testUser.id {
		t.Fatalf("logged in user ID = %d, want %d", loggedInUser.GetID(), testUser.id)
	}

	var authCookies int
	var authCookie *http.Cookie
	for _, cookie := range response.Result().Cookies() {
		if cookie.Name == config.Config.SessionCookieName() {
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
		if cookie.Name != config.Config.CSRFCookieName() {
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
	session, err := auth.Store.Get(authenticatedRequest, config.Config.SessionCookieName())
	if err != nil {
		t.Fatalf("decode auth cookie: %v", err)
	}
	if session.Values["user_id"] != testUser.id {
		t.Fatalf("session user ID = %v, want %d", session.Values["user_id"], testUser.id)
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
	previousConfig := config.Config
	previousStore := auth.Store
	previousUserFactory := user.UserFactory
	t.Cleanup(func() {
		config.Config = previousConfig
		auth.Store = previousStore
		user.UserFactory = previousUserFactory
	})

	passwordHash, err := HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	testUser := &loginTestUser{id: 42, identifier: "user@example.com", passwordHash: passwordHash}
	user.UserFactory = func() user.IUser { return testUser }
	config.Config = config.NewIridiumConfig()
	auth.Store = sessions.NewCookieStore(
		[]byte("0123456789abcdef0123456789abcdef"),
		[]byte("0123456789abcdef0123456789abcdef"),
	)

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
			if cookie.Name == config.Config.SessionCookieName() {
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

func TestGetFormBindingIDReplacesStaleSessionCookie(t *testing.T) {
	previousConfig := config.Config
	previousStore := auth.Store
	t.Cleanup(func() {
		config.Config = previousConfig
		auth.Store = previousStore
	})

	config.Config = config.NewIridiumConfig()
	auth.Store = sessions.NewCookieStore(
		[]byte("0123456789abcdef0123456789abcdef"),
		[]byte("0123456789abcdef0123456789abcdef"),
	)

	request := httptest.NewRequest("GET", "http://localhost/admin", nil)
	request.AddCookie(&http.Cookie{
		Name:  config.Config.SessionCookieName(),
		Value: "signed-by-a-previous-app-instance",
	})
	response := httptest.NewRecorder()
	ctx := NewContext(request, response)

	bindingID := ctx.GetFormBindingID()
	if bindingID == "" {
		t.Fatal("GetFormBindingID returned an empty binding for a stale session")
	}

	var replacement *http.Cookie
	for _, cookie := range response.Result().Cookies() {
		if cookie.Name == config.Config.SessionCookieName() {
			replacement = cookie
			break
		}
	}
	if replacement == nil {
		t.Fatal("stale session did not receive a replacement cookie")
	}
	if replacement.Value == "signed-by-a-previous-app-instance" {
		t.Fatal("stale session cookie was not replaced")
	}

	followUpRequest := httptest.NewRequest("GET", "http://localhost/admin", nil)
	followUpRequest.AddCookie(replacement)
	followUpResponse := httptest.NewRecorder()
	followUpContext := NewContext(followUpRequest, followUpResponse)
	followUpID := followUpContext.GetFormBindingID()
	if followUpID != bindingID {
		t.Fatalf("replacement session binding = %q, want %q", followUpID, bindingID)
	}
}
