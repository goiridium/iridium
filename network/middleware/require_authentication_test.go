package middleware

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/guard"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/internal/testauth"
	"github.com/goiridium/iridium/network/routes"
)

// account is a user the tests sign in as.
type account struct{ id string }

func (u *account) GetID() string { return u.id }

// valueAccount is a user type used by value, so a lookup can return its zero
// value (what GORM's Find leaves when no row matches).
type valueAccount struct{ ID string }

func (u valueAccount) GetID() string { return u.ID }

// useAuthApp sets up a config and cookie store for the rest of the test.
func useAuthApp(t *testing.T) {
	t.Helper()
	previousConfig := apptest.Config()
	t.Cleanup(func() { apptest.SetConfig(previousConfig) })
	apptest.SetConfig(config.New())
	apptest.Keyed(apptest.Config())
}

func TestRequireUserAccountRefusesASessionWhoseUserIsGone(t *testing.T) {
	useAuthApp(t)

	cases := map[string]func(string) user.IUser{
		"nil":               func(string) user.IUser { return nil },
		"typed nil pointer": func(string) user.IUser { return (*account)(nil) },
		"zero value":        func(string) user.IUser { return valueAccount{} },
		"another user":      func(string) user.IUser { return &account{id: "8"} },
	}
	for name, find := range cases {
		t.Run(name, func(t *testing.T) {
			testauth.UseProvider(t, testauth.Anyone(find))

			reached := false
			handler := RequireUserAccount(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				reached = true
			}))
			request := withPanelPath(httptest.NewRequest(http.MethodGet, "/admin/users", nil), "/admin")
			request.AddCookie(testauth.Cookie(t, map[any]any{"user_id": "7", "expires_at": time.Now().Add(time.Hour).Unix()}))
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if reached || response.Code != http.StatusSeeOther || response.Header().Get("Location") != "/admin/login?return=%2Fadmin%2Fusers" {
				t.Fatalf("protected route reached: %v, status %d, Location %q; want a redirect to /admin/login?return=%%2Fadmin%%2Fusers",
					reached, response.Code, response.Header().Get("Location"))
			}

			ctx := ctxbase.NewContext(request, httptest.NewRecorder())
			if u, ok := ctx.User(); ok || u != nil {
				t.Fatalf("ctx.User() = (%v, %v) for a session whose user is gone", u, ok)
			}
		})
	}
}

// outsideGuard is an app's own guard, for users who sign in on another site.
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
	return "https://accounts.example/login?" + url.Values{"next": {returnTo}}.Encode()
}

func (g *outsideGuard) Logout(http.ResponseWriter, *http.Request, string) (string, error) {
	return "https://accounts.example/", nil
}

// An upload made after the session ended followed the redirect to the login
// page, and the uploader could only say "Error during upload". A request that
// isn't for a page is told that the session ended; one a page is loaded for,
// or that htmx made, still goes to sign in.
func TestRequireUserAccountTellsAScriptThatTheSessionEnded(t *testing.T) {
	useAuthApp(t)
	testauth.Use(t)
	handler := RequireUserAccount(okHandler)
	for name, tc := range map[string]struct {
		method string
		header http.Header
		status int
	}{
		"an upload":                     {http.MethodPost, http.Header{"Wrap": {"false"}}, http.StatusUnauthorized},
		"an upload on a secure origin":  {http.MethodPost, http.Header{"Wrap": {"false"}, "Sec-Fetch-Mode": {"cors"}}, http.StatusUnauthorized},
		"an app's own fetch":            {http.MethodGet, http.Header{"Sec-Fetch-Mode": {"same-origin"}}, http.StatusUnauthorized},
		"a page":                        {http.MethodGet, http.Header{"Sec-Fetch-Mode": {"navigate"}}, http.StatusSeeOther},
		"a form the browser sends":      {http.MethodPost, http.Header{"Sec-Fetch-Mode": {"navigate"}}, http.StatusSeeOther},
		"a client that says nothing":    {http.MethodGet, http.Header{}, http.StatusSeeOther},
		"an htmx request":               {http.MethodPost, http.Header{"Hx-Request": {"true"}, "Sec-Fetch-Mode": {"same-origin"}}, http.StatusOK},
		"an htmx request for no layout": {http.MethodGet, http.Header{"Hx-Request": {"true"}, "Wrap": {"false"}}, http.StatusOK},
	} {
		t.Run(name, func(t *testing.T) {
			request := withPanelPath(httptest.NewRequest(tc.method, "/admin/orders", nil), "/admin")
			request.Header = tc.header
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code != tc.status {
				t.Fatalf("status %d, want %d", response.Code, tc.status)
			}
			body, login := strings.TrimSpace(response.Body.String()), response.Header().Get("Location")+response.Header().Get("HX-Redirect")
			if tc.status == http.StatusUnauthorized {
				if want := "Your session ended. Log in again to carry on."; body != want || login != "" {
					t.Fatalf("answered %q and sent to %q, want %q", body, login, want)
				}
			} else if !strings.HasPrefix(login, "/admin/login") {
				t.Fatalf("sent to %q, want the login page", login)
			}
		})
	}
}

// The app's guard decides who is signed in: its user reaches the route, once
// asked; a guest is sent where it says to sign in; a guard that fails, or an
// app without one, is answered with 500 rather than treated as a guest.
func TestRequireUserAccountAsksTheAppsGuard(t *testing.T) {
	useAuthApp(t)
	serve := func(g guard.Guard, htmx bool) (*httptest.ResponseRecorder, user.IUser) {
		t.Helper()
		apptest.Config().Guard = g
		var seen user.IUser
		handler := RequireUserAccount(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			seen, _ = r.Context().Value(ctxkeys.User).(user.IUser)
			ctx := ctxbase.NewContext(r, w)
			ctx.User()
		}))
		request := withPanelPath(httptest.NewRequest(http.MethodGet, "/admin/orders?page=2", nil), "/admin")
		if htmx {
			request.Header.Set("HX-Request", "true")
			request.Header.Set("HX-Current-Url", "/admin/orders")
		}
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		return response, seen
	}

	signedIn := &outsideGuard{user: &account{id: "sub-7"}}
	if response, seen := serve(signedIn, false); response.Code != http.StatusOK || seen == nil || seen.GetID() != "sub-7" {
		t.Fatalf("a signed-in user: status %d, user %v", response.Code, seen)
	}
	if signedIn.asked != 1 {
		t.Fatalf("the guard was asked %d times for one request, want 1", signedIn.asked)
	}

	response, _ := serve(&outsideGuard{}, false)
	if want := "https://accounts.example/login?next=%2Fadmin%2Forders%3Fpage%3D2"; response.Code != http.StatusSeeOther || response.Header().Get("Location") != want {
		t.Fatalf("a guest: status %d to %q, want 303 to %q", response.Code, response.Header().Get("Location"), want)
	}
	response, _ = serve(&outsideGuard{}, true)
	if want := "https://accounts.example/login?next=%2Fadmin%2Forders"; response.Header().Get("HX-Redirect") != want {
		t.Fatalf("an htmx request from a guest: HX-Redirect %q, want %q", response.Header().Get("HX-Redirect"), want)
	}
	// A page with unsaved edits stays: it has to tell this redirect from others.
	if response.Header().Get(routes.SignInHeader) != "true" {
		t.Fatalf("an htmx request from a guest: %s %q, want true", routes.SignInHeader, response.Header().Get(routes.SignInHeader))
	}

	for name, g := range map[string]guard.Guard{"failing guard": &outsideGuard{err: errors.New("session store unavailable")}, "no guard": nil} {
		if response, seen := serve(g, false); response.Code != http.StatusInternalServerError || seen != nil {
			t.Fatalf("%s: status %d, user %v; want 500", name, response.Code, seen)
		}
	}
}

// refreshingGuard is an app's guard that keeps sessions alive.
type refreshingGuard struct {
	outsideGuard
	refreshed int
}

func (g *refreshingGuard) Refresh(http.ResponseWriter, *http.Request) { g.refreshed++ }

// A guard that keeps sessions alive is asked to for each request let through
// with a user, and not for a guest's, nor for one the page makes by itself: a
// polled table kept its session alive with nobody there. The page's own
// requests still need the session.
func TestRequireUserAccountRefreshesTheSession(t *testing.T) {
	useAuthApp(t)
	user := outsideGuard{user: &account{id: "7"}}
	for name, c := range map[string]struct {
		guard      *refreshingGuard
		background bool
		refreshed  int
		served     bool
	}{
		"a signed-in user's request":                {&refreshingGuard{outsideGuard: user}, false, 1, true},
		"a page's own request for a signed-in user": {&refreshingGuard{outsideGuard: user}, true, 0, true},
		"a guest's request":                         {&refreshingGuard{}, false, 0, false},
		"a page's own request for a guest":          {&refreshingGuard{}, true, 0, false},
	} {
		t.Run(name, func(t *testing.T) {
			apptest.Config().Guard = c.guard
			served := false
			handler := RequireUserAccount(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { served = true }))
			request := withPanelPath(httptest.NewRequest(http.MethodGet, "/admin/orders/table/data", nil), "/admin")
			if c.background {
				request.Header.Set(routes.BackgroundHeader, "true")
			}
			handler.ServeHTTP(httptest.NewRecorder(), request)
			if c.guard.refreshed != c.refreshed {
				t.Errorf("it refreshed the session %d times, want %d", c.guard.refreshed, c.refreshed)
			}
			if served != c.served {
				t.Errorf("it was served: %t, want %t", served, c.served)
			}
		})
	}
}
