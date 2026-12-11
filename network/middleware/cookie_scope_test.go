package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/internal/testauth"
	"github.com/gorilla/sessions"
)

type scopedCookieUser struct {
	id   string
	hash string
}

func (u *scopedCookieUser) GetID() string           { return u.id }
func (u *scopedCookieUser) GetIdentifier() string   { return "admin@example.test" }
func (u *scopedCookieUser) GetPasswordHash() string { return u.hash }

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
	previousConfig, previousStore := apptest.Config(), auth.Store
	t.Cleanup(func() { apptest.SetConfig(previousConfig); auth.Store = previousStore })
	apptest.SetConfig(config.New())
	apptest.Config().CookiePath = "/admin"
	apptest.Config().CookieDomain = "example.test"
	auth.Store = sessions.NewCookieStore([]byte("0123456789abcdef0123456789abcdef"), []byte("fedcba9876543210fedcba9876543210"))
	hash, err := ctxbase.HashPassword("correct horse")
	if err != nil {
		t.Fatal(err)
	}
	testauth.Use(t, &scopedCookieUser{id: "7", hash: hash})

	csrf := httptest.NewRecorder()
	CSRF(okHandler).ServeHTTP(csrf, httptest.NewRequest(http.MethodGet, "/admin", nil))
	checkScope(t, "CSRF token", setCookie(t, csrf, apptest.Config().CSRFCookieName()), false)

	login := httptest.NewRecorder()
	loginCtx := ctxbase.NewContext(httptest.NewRequest(http.MethodPost, "/admin/login", nil), login)
	if _, err := loginCtx.LoginUser("admin@example.test", "correct horse"); err != nil {
		t.Fatalf("LoginUser: %v", err)
	}
	checkScope(t, "auth session at login", setCookie(t, login, apptest.Config().SessionCookieName()), false)
	checkScope(t, "CSRF token rotated at login", setCookie(t, login, apptest.Config().CSRFCookieName()), true)
	checkScope(t, "anonymous session cleared at login", setCookie(t, login, apptest.Config().AnonCookieName()), true)

	logoutRequest := httptest.NewRequest(http.MethodPost, "/admin/logout", nil)
	logoutRequest.AddCookie(setCookie(t, login, apptest.Config().SessionCookieName()))
	logout := httptest.NewRecorder()
	logoutCtx := ctxbase.NewContext(logoutRequest, logout)
	if err := logoutCtx.LogoutUser(); err != nil {
		t.Fatalf("LogoutUser: %v", err)
	}
	checkScope(t, "auth session at logout", setCookie(t, logout, apptest.Config().SessionCookieName()), true)
	checkScope(t, "CSRF token rotated at logout", setCookie(t, logout, apptest.Config().CSRFCookieName()), true)

	anonymous := httptest.NewRecorder()
	anonymousCtx := ctxbase.NewContext(httptest.NewRequest(http.MethodGet, "/admin", nil), anonymous)
	anonymousCtx.AnonSession()
	checkScope(t, "anonymous session", setCookie(t, anonymous, apptest.Config().AnonCookieName()), false)

	binding := httptest.NewRecorder()
	bindingCtx := ctxbase.NewContext(httptest.NewRequest(http.MethodGet, "/admin", nil), binding)
	bindingCtx.GetFormBindingID()
	checkScope(t, "form binding, beside the CSRF token", setCookie(t, binding, apptest.Config().CSRFCookieName()), false)

	// A cookie signed with another key is a guest's, sent to sign in again,
	// which replaces it.
	stale := httptest.NewRequest(http.MethodGet, "/admin/users", nil)
	stale.AddCookie(&http.Cookie{Name: apptest.Config().SessionCookieName(), Value: "signed-elsewhere"})
	refused := httptest.NewRecorder()
	RequireUserAccount(okHandler).ServeHTTP(refused, withPanelPath(stale, "/admin"))
	if refused.Code != http.StatusSeeOther || refused.Header().Get("Location") != "/admin/login?return=%2Fadmin%2Fusers" {
		t.Errorf("an undecodable session: status %d to %q, want the login page", refused.Code, refused.Header().Get("Location"))
	}
}

// Two Iridium apps on one host name share the browser's cookies (they are
// kept per host, not per port). With a CookiePrefix each, every cookie one
// app writes carries its own names, and it leaves the other app's session
// alone: signing in to one no longer signs you out of the other.
func TestCookiesUseTheConfiguredPrefix(t *testing.T) {
	previousConfig, previousStore := apptest.Config(), auth.Store
	t.Cleanup(func() { apptest.SetConfig(previousConfig); auth.Store = previousStore })
	apptest.SetConfig(config.New())
	apptest.Config().CookiePrefix = "app-"
	auth.Store = sessions.NewCookieStore([]byte("0123456789abcdef0123456789abcdef"), []byte("fedcba9876543210fedcba9876543210"))
	hash, err := ctxbase.HashPassword("correct horse")
	if err != nil {
		t.Fatal(err)
	}
	testauth.Use(t, &scopedCookieUser{id: "7", hash: hash})
	otherApp := &http.Cookie{Name: "ir-session", Value: "signed-in-to-the-other-app"}

	csrf := httptest.NewRecorder()
	CSRF(okHandler).ServeHTTP(csrf, httptest.NewRequest(http.MethodGet, "/admin", nil))
	setCookie(t, csrf, "app-csrf")

	loginRequest := httptest.NewRequest(http.MethodPost, "/admin/login", nil)
	loginRequest.AddCookie(otherApp)
	login := httptest.NewRecorder()
	loginCtx := ctxbase.NewContext(loginRequest, login)
	if _, err := loginCtx.LoginUser("admin@example.test", "correct horse"); err != nil {
		t.Fatalf("LoginUser: %v", err)
	}
	session := setCookie(t, login, "app-session")
	setCookie(t, login, "app-anon-id")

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
