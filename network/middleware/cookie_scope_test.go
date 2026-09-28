package middleware

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/sessions"
	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/auth/user"
	corecontext "github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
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
	checkScope(t, "CSRF token", setCookie(t, csrf, string(ctxkeys.CSRF)), false)

	login := httptest.NewRecorder()
	loginCtx := corecontext.NewContext(httptest.NewRequest(http.MethodPost, "/admin/login", nil), login)
	if _, err := loginCtx.LoginUser("admin@example.test", "correct horse"); err != nil {
		t.Fatalf("LoginUser: %v", err)
	}
	checkScope(t, "auth session at login", setCookie(t, login, ctxkeys.AuthSessionID), false)
	checkScope(t, "CSRF token rotated at login", setCookie(t, login, string(ctxkeys.CSRF)), true)
	checkScope(t, "anonymous session cleared at login", setCookie(t, login, ctxkeys.AnonSessionID), true)

	logoutRequest := httptest.NewRequest(http.MethodPost, "/admin/logout", nil)
	logoutRequest.AddCookie(setCookie(t, login, ctxkeys.AuthSessionID))
	logout := httptest.NewRecorder()
	logoutCtx := corecontext.NewContext(logoutRequest, logout)
	if err := logoutCtx.LogoutUser(); err != nil {
		t.Fatalf("LogoutUser: %v", err)
	}
	checkScope(t, "auth session at logout", setCookie(t, logout, ctxkeys.AuthSessionID), true)
	checkScope(t, "CSRF token rotated at logout", setCookie(t, logout, string(ctxkeys.CSRF)), true)

	anonymous := httptest.NewRecorder()
	anonymousCtx := corecontext.NewContext(httptest.NewRequest(http.MethodGet, "/admin", nil), anonymous)
	anonymousCtx.GetAnonSession()
	checkScope(t, "anonymous session", setCookie(t, anonymous, ctxkeys.AnonSessionID), false)

	binding := httptest.NewRecorder()
	bindingCtx := corecontext.NewContext(httptest.NewRequest(http.MethodGet, "/admin", nil), binding)
	bindingCtx.GetFormBindingID()
	checkScope(t, "form binding session", setCookie(t, binding, ctxkeys.AuthSessionID), false)

	// A cookie signed with another key is cleared on its way to the login page.
	stale := httptest.NewRequest(http.MethodGet, "/admin/users", nil)
	stale.AddCookie(&http.Cookie{Name: ctxkeys.AuthSessionID, Value: "signed-elsewhere"})
	cleared := httptest.NewRecorder()
	RequireUserAccount(okHandler).ServeHTTP(cleared, withPanelPath(stale, "/admin"))
	checkScope(t, "undecodable auth session", setCookie(t, cleared, ctxkeys.AuthSessionID), true)
}
