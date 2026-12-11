package ctxbase

import (
	stdcontext "context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/guard"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/gorilla/sessions"
)

// outsideGuard is an app's own guard: its users sign in elsewhere.
type outsideGuard struct {
	user  user.IUser
	err   error
	asked int
}

func (g *outsideGuard) User(*http.Request) (user.IUser, error) {
	g.asked++
	return g.user, g.err
}

func (g *outsideGuard) LoginURL(_ *http.Request, _, returnTo string) string {
	return "https://accounts.example/login?next=" + returnTo
}

func (g *outsideGuard) Logout(w http.ResponseWriter, _ *http.Request, _ string) (string, error) {
	w.Header().Add("Set-Cookie", "app_session=; Max-Age=0")
	return "https://accounts.example/signed-out", nil
}

// useGuard sets up an app whose guard is g, for the rest of the test.
func useGuard(t *testing.T, g guard.Guard) {
	t.Helper()
	previousConfig, previousStore := apptest.Config(), auth.Store
	t.Cleanup(func() { apptest.SetConfig(previousConfig); auth.Store = previousStore })
	apptest.SetConfig(config.New())
	apptest.Config().AppEnv = config.EnvTest
	apptest.Config().Guard = g
	auth.Store = sessions.NewCookieStore([]byte("0123456789abcdef0123456789abcdef"))
}

// Signing in with a password needs a guard that takes one; an app whose users
// sign in elsewhere, or that has no guard, is told so rather than refusing
// the password as wrong or panicking.
func TestLoginUserNeedsAPasswordGuard(t *testing.T) {
	for name, g := range map[string]guard.Guard{"no guard": nil, "a guard of the app's own": &outsideGuard{}} {
		t.Run(name, func(t *testing.T) {
			useGuard(t, g)
			signIn := func() (err error) {
				defer func() {
					if recovered := recover(); recovered != nil {
						err = fmt.Errorf("panicked: %v", recovered)
					}
				}()
				ctx := NewContext(httptest.NewRequest("POST", "http://localhost/admin/login", nil), httptest.NewRecorder())
				_, err = ctx.LoginUser("ada@example.com", "secret")
				return err
			}
			if err := signIn(); !errors.Is(err, guard.ErrNoPasswordSignIn) {
				t.Fatalf("LoginUser: %v, want ErrNoPasswordSignIn", err)
			}
		})
	}
}

// ctx.User() is the user the auth middleware found, or else the app's guard's
// answer, asked once for a request that has a memo. A guard that fails is no
// user here; the auth middleware answers such a request with 500.
func TestUserAsksTheAppsGuard(t *testing.T) {
	g := &outsideGuard{user: &loginTestUser{id: "sub-7"}}
	useGuard(t, g)

	request := httptest.NewRequest(http.MethodGet, "/admin", nil)
	request = request.WithContext(guard.WithMemo(request.Context()))
	ctx := NewContext(request, httptest.NewRecorder())
	for range 2 {
		if u, ok := ctx.User(); !ok || u.GetID() != "sub-7" {
			t.Fatalf("User() = (%v, %v), want sub-7", u, ok)
		}
	}
	if g.asked != 1 {
		t.Fatalf("the guard was asked %d times, want once", g.asked)
	}

	found := httptest.NewRequest(http.MethodGet, "/admin", nil)
	found = found.WithContext(stdcontext.WithValue(found.Context(), ctxkeys.User, user.IUser(&loginTestUser{id: "mw"})))
	foundCtx := NewContext(found, httptest.NewRecorder())
	if u, ok := foundCtx.User(); !ok || u.GetID() != "mw" {
		t.Fatalf("User() = (%v, %v), want the middleware's user", u, ok)
	}

	g.user, g.err = nil, errors.New("session store unavailable")
	failing := NewContext(httptest.NewRequest(http.MethodGet, "/admin", nil), httptest.NewRecorder())
	if u, ok := failing.User(); ok || u != nil {
		t.Fatalf("User() = (%v, %v) from a failing guard, want none", u, ok)
	}
}

// Signing out goes through the app's guard, which says where the browser goes
// next, and starts Iridium's state in the browser over as Iridium's own
// sign-out does.
func TestLogoutUserFollowsTheGuard(t *testing.T) {
	useGuard(t, &outsideGuard{user: &loginTestUser{id: "sub-7"}})
	request := httptest.NewRequest(http.MethodPost, "/admin/menu/logout/callback", nil)
	request = request.WithContext(stdcontext.WithValue(request.Context(), ctxkeys.PanelPath, "/admin"))
	request.Header.Set("HX-Request", "true")
	recorder := httptest.NewRecorder()

	logoutCtx := NewContext(request, recorder)
	if err := logoutCtx.LogoutUser(); err != nil {
		t.Fatal(err)
	}
	if got := recorder.Header().Get("HX-Redirect"); got != "https://accounts.example/signed-out" {
		t.Fatalf("HX-Redirect = %q, want the guard's destination", got)
	}
	expired := map[string]bool{}
	for _, cookie := range recorder.Result().Cookies() {
		if cookie.MaxAge < 0 {
			expired[cookie.Name] = true
		}
	}
	for _, name := range []string{"app_session", apptest.Config().CSRFCookieName(), apptest.Config().AnonCookieName()} {
		if !expired[name] {
			t.Errorf("%s was not expired: %v", name, recorder.Header().Values("Set-Cookie"))
		}
	}
	var triggers map[string]any
	if err := json.Unmarshal([]byte(recorder.Header().Get("HX-Trigger")), &triggers); err != nil {
		t.Fatal(err)
	}
	if _, ok := triggers["ClearHTMXSession"]; !ok {
		t.Error("signing out did not clear saved table state")
	}
}
