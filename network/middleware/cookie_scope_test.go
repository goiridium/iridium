package middleware

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/user"
	corecontext "github.com/goiridium/iridium/core/context"
	"github.com/gorilla/sessions"
)

type scopedCookieUser struct {
	id   uint
	hash string
}

func (u *scopedCookieUser) GetID() uint             { return u.id }
func (u *scopedCookieUser) GetIdentifier() string   { return "admin@example.test" }
func (u *scopedCookieUser) GetPasswordHash() string { return u.hash }
func (u *scopedCookieUser) GetByID(id uint) (user.IUser, error) {
	if id != u.id {
		return nil, errors.New("not found")
	}
	return u, nil
}
func (u *scopedCookieUser) GetByIdentifier(string) (user.IUser, error) { return u, nil }

func setCookie(t *testing.T, recorder *httptest.ResponseRecorder, name string) *http.Cookie {
	t.Helper()
	for _, cookie := range recorder.Result().Cookies() {
		if cookie.Name == name {
			return cookie
		}
	}
	t.Fatalf("no %s cookie in the response (Set-Cookie: %v)", name, recorder.Header().Values("Set-Cookie"))
	return nil
}

func checkScope(t *testing.T, what string, cookie *http.Cookie, deleted bool) {
	t.Helper()
	if cookie.Path != "/admin" || cookie.Domain != "example.test" {
		t.Errorf("%s: Path=%q Domain=%q, want the configured /admin and example.test", what, cookie.Path, cookie.Domain)
	}
	if deleted != (cookie.MaxAge < 0) {
		t.Errorf("%s: MaxAge=%d, want deleted=%v", what, cookie.MaxAge, deleted)
	}
}

// With CookiePath and CookieDomain configured, every cookie Iridium sets is
// deleted with the same path and domain; otherwise the browser keeps the
// original (the CSRF token that login and logout rotate survived both).
func TestCookiesAreSetAndDeletedWithTheConfiguredPathAndDomain(t *testing.T) {
	previousConfig, previousStore, previousFactory := config.Config, auth.Store, user.UserFactory
	t.Cleanup(func() { config.Config, auth.Store, user.UserFactory = previousConfig, previousStore, previousFactory })
	config.Config = config.NewIridiumConfig()
	config.Config.CookiePath = "/admin"
	config.Config.CookieDomain = "example.test"
	auth.Store = sessions.NewCookieStore([]byte("0123456789abcdef0123456789abcdef"), []byte("fedcba9876543210fedcba9876543210"))
	hash, err := corecontext.HashPassword("correct horse")
	if err != nil {
		t.Fatal(err)
	}
	account := &scopedCookieUser{id: 7, hash: hash}
	user.UserFactory = func() user.IUser { return account }

	csrf := httptest.NewRecorder()
	CSRFMiddleware(okHandler).ServeHTTP(csrf, httptest.NewRequest(http.MethodGet, "/admin", nil))
	checkScope(t, "CSRF token", setCookie(t, csrf, config.Config.CSRFCookieName()), false)

	login := httptest.NewRecorder()
	loginCtx := corecontext.NewContext(httptest.NewRequest(http.MethodPost, "/admin/login", nil), login)
	if _, err := loginCtx.LoginUser("admin@example.test", "correct horse"); err != nil {
		t.Fatalf("LoginUser: %v", err)
	}
	checkScope(t, "auth session at login", setCookie(t, login, config.Config.SessionCookieName()), false)
	checkScope(t, "CSRF token rotated at login", setCookie(t, login, config.Config.CSRFCookieName()), true)
	checkScope(t, "anonymous session cleared at login", setCookie(t, login, config.Config.AnonCookieName()), true)

	logoutRequest := httptest.NewRequest(http.MethodPost, "/admin/logout", nil)
	logoutRequest.AddCookie(setCookie(t, login, config.Config.SessionCookieName()))
	logout := httptest.NewRecorder()
	logoutCtx := corecontext.NewContext(logoutRequest, logout)
	if err := logoutCtx.LogoutUser(); err != nil {
		t.Fatalf("LogoutUser: %v", err)
	}
	checkScope(t, "auth session at logout", setCookie(t, logout, config.Config.SessionCookieName()), true)
	checkScope(t, "CSRF token rotated at logout", setCookie(t, logout, config.Config.CSRFCookieName()), true)

	anonymous := httptest.NewRecorder()
	anonymousCtx := corecontext.NewContext(httptest.NewRequest(http.MethodGet, "/admin", nil), anonymous)
	anonymousCtx.GetAnonSession()
	checkScope(t, "anonymous session", setCookie(t, anonymous, config.Config.AnonCookieName()), false)

	binding := httptest.NewRecorder()
	bindingCtx := corecontext.NewContext(httptest.NewRequest(http.MethodGet, "/admin", nil), binding)
	bindingCtx.GetFormBindingID()
	checkScope(t, "form binding session", setCookie(t, binding, config.Config.SessionCookieName()), false)

	// A cookie signed with another key is cleared on its way to the login page.
	stale := httptest.NewRequest(http.MethodGet, "/admin/users", nil)
	stale.AddCookie(&http.Cookie{Name: config.Config.SessionCookieName(), Value: "signed-elsewhere"})
	cleared := httptest.NewRecorder()
	RequireUserAccount(okHandler).ServeHTTP(cleared, withPanelPath(stale, "/admin"))
	checkScope(t, "undecodable auth session", setCookie(t, cleared, config.Config.SessionCookieName()), true)
}

// Two Iridium apps on one host name share the browser's cookies (they are
// kept per host, not per port). With a CookiePrefix each, every cookie one
// app writes carries its own names, and it leaves the other app's session
// alone: signing in to one no longer signs you out of the other.
func TestCookiesUseTheConfiguredPrefix(t *testing.T) {
	previousConfig, previousStore, previousFactory := config.Config, auth.Store, user.UserFactory
	t.Cleanup(func() { config.Config, auth.Store, user.UserFactory = previousConfig, previousStore, previousFactory })
	config.Config = config.NewIridiumConfig()
	config.Config.CookiePrefix = "cps-"
	auth.Store = sessions.NewCookieStore([]byte("0123456789abcdef0123456789abcdef"), []byte("fedcba9876543210fedcba9876543210"))
	hash, err := corecontext.HashPassword("correct horse")
	if err != nil {
		t.Fatal(err)
	}
	account := &scopedCookieUser{id: 7, hash: hash}
	user.UserFactory = func() user.IUser { return account }
	otherApp := &http.Cookie{Name: "ir-session", Value: "signed-in-to-the-other-app"}

	csrf := httptest.NewRecorder()
	CSRFMiddleware(okHandler).ServeHTTP(csrf, httptest.NewRequest(http.MethodGet, "/admin", nil))
	setCookie(t, csrf, "cps-csrf")

	loginRequest := httptest.NewRequest(http.MethodPost, "/admin/login", nil)
	loginRequest.AddCookie(otherApp)
	login := httptest.NewRecorder()
	loginCtx := corecontext.NewContext(loginRequest, login)
	if _, err := loginCtx.LoginUser("admin@example.test", "correct horse"); err != nil {
		t.Fatalf("LoginUser: %v", err)
	}
	session := setCookie(t, login, "cps-session")
	setCookie(t, login, "cps-anon-id")

	signedIn := httptest.NewRequest(http.MethodGet, "/admin/users", nil)
	signedIn.AddCookie(otherApp)
	signedIn.AddCookie(session)
	allowed := httptest.NewRecorder()
	RequireUserAccount(okHandler).ServeHTTP(allowed, withPanelPath(signedIn, "/admin"))
	if allowed.Code != http.StatusOK {
		t.Errorf("signed-in request: status %d, want 200", allowed.Code)
	}

	// Only the other app's session: this app isn't signed in, and doesn't
	// clear the cookie it can't decode.
	stranger := httptest.NewRequest(http.MethodGet, "/admin/users", nil)
	stranger.AddCookie(otherApp)
	refused := httptest.NewRecorder()
	RequireUserAccount(okHandler).ServeHTTP(refused, withPanelPath(stranger, "/admin"))
	if refused.Code == http.StatusOK {
		t.Error("the other app's session signed the request in")
	}
	for _, recorder := range []*httptest.ResponseRecorder{csrf, login, allowed, refused} {
		for _, cookie := range recorder.Result().Cookies() {
			if cookie.Name == "ir-session" || cookie.Name == "ir-csrf" || cookie.Name == "ir-anon-id" {
				t.Errorf("wrote the other app's %s cookie (MaxAge %d)", cookie.Name, cookie.MaxAge)
			}
		}
	}
}
