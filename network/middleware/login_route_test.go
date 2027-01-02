package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/internal/testauth"
	"github.com/goiridium/iridium/network/wrapper"
)

// The panel strips its path before routing, so RequireUserAccount sees
// panel-relative paths. Its login exemption compared them with the panel's
// full login path, so it skipped the session check for a protected page at
// /admin/login inside the panel (/admin/admin/login), and never for the
// panel's own login page. Only the routes registered as /login pass now.
func TestRequireUserAccountExemptsOnlyTheLoginRoutes(t *testing.T) {
	previousConfig := apptest.Config()
	t.Cleanup(func() { apptest.SetConfig(previousConfig) })
	apptest.SetConfig(config.New())
	apptest.Keyed(apptest.Config())
	testauth.Use(t)
	viewdefaults.RegisterDefaultViews()

	mux := http.NewServeMux()
	panel.New(mux).ID("admin").Path("admin").
		AuthMiddleware(RequireUserAccount).
		PanelItems(
			pages.NewCustomPanelPage("Reports", "/reports"),
			pages.NewPanelNavGroup("Admin").Children(
				pages.NewCustomPanelPage("Login activity", "/login"),
			),
			pages.NewCustomPanelPage("Board", "/{team}/board"),
		).
		RegisterRoutes()
	// RequireUserAccount on every route, the login page included.
	panel.New(mux).ID("portal").Path("portal").
		PanelMiddleware(RequireUserAccount).
		PanelItems(
			pages.NewCustomPanelPage("Sign in", "/login").SkipAuth(),
			pages.NewCustomPanelPage("Reports", "/reports"),
		).
		RegisterRoutes()

	for _, tc := range []struct {
		path, login string
	}{
		// The login page returns the guest to the page (ctx.ReturnPage).
		{path: "/admin/reports", login: "/admin/login?return=%2Fadmin%2Freports"},
		{path: "/admin/admin/login", login: "/admin/login?return=%2Fadmin%2Fadmin%2Flogin"},
		{path: "/admin/login/board", login: "/admin/login?return=%2Fadmin%2Flogin%2Fboard"},
		{path: "/portal/reports", login: "/portal/login?return=%2Fportal%2Freports"},
	} {
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if response.Code != http.StatusSeeOther || response.Header().Get("Location") != tc.login {
			t.Errorf("GET %s without a session: status %d, Location %q; want a redirect to %s",
				tc.path, response.Code, response.Header().Get("Location"), tc.login)
		}
	}

	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/portal/login", nil))
	if response.Code != http.StatusOK {
		t.Errorf("GET /portal/login without a session: status %d, Location %q; want the login page",
			response.Code, response.Header().Get("Location"))
	}
}

// RequireUserAccount let a guest through to everything beneath /login, so a
// page an app put there was open to everyone though nothing marked it public.
// Only the page at /login and its own routes are, wherever the panel lists the
// check, and a handler of the app's own at that address.
func TestAPageBeneathTheLoginPageNeedsASession(t *testing.T) {
	previousConfig := apptest.Config()
	t.Cleanup(func() { apptest.SetConfig(previousConfig) })
	apptest.SetConfig(config.New())
	apptest.Keyed(apptest.Config())
	testauth.Use(t)
	viewdefaults.RegisterDefaultViews()

	serve := func(route string) func(wrapper.IMux) {
		return func(mux wrapper.IMux) {
			mux.HandleFunc("GET "+route, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
		}
	}
	login := func() *pages.CustomPanelPage {
		return pages.NewCustomPanelPage("Sign in", "/login").
			CustomRoutes(serve("/code")).
			SubPages(
				pages.NewCustomPanelPage("Audit", "/audit"),
				pages.NewCustomPanelPage("Help", "/help").SkipAuth(),
			)
	}
	reset := func() *pages.CustomPanelPage { return pages.NewCustomPanelPage("Reset", "/login/reset") }
	home := pages.NewCustomPanelPage("Home", "/").CustomRoutes(serve("/login"))

	for name, tc := range map[string]struct {
		build        func(p *panel.Panel)
		open, closed []string
	}{
		"in AuthMiddleware": {
			build: func(p *panel.Panel) {
				p.AuthMiddleware(RequireUserAccount).PanelItems(login().SkipAuth()).StandalonePages(reset())
			},
			open:   []string{"/login", "/login/code", "/login/help"},
			closed: []string{"/login/audit", "/login/reset"},
		},
		"in AuthMiddleware, with a login page that doesn't skip it": {
			build:  func(p *panel.Panel) { p.AuthMiddleware(RequireUserAccount).PanelItems(login()) },
			open:   []string{"/login", "/login/code", "/login/help"},
			closed: []string{"/login/audit"},
		},
		"with a standalone login page": {
			build: func(p *panel.Panel) {
				p.AuthMiddleware(RequireUserAccount).
					StandalonePages(pages.NewCustomPanelPage("Sign in", "/login").CustomRoutes(serve("/code")), reset())
			},
			open:   []string{"/login", "/login/code"},
			closed: []string{"/login/reset"},
		},
		"in PanelMiddleware": {
			build:  func(p *panel.Panel) { p.PanelMiddleware(RequireUserAccount).PanelItems(login().SkipAuth()) },
			open:   []string{"/login", "/login/code"},
			closed: []string{"/login/audit", "/login/help"},
		},
		"in Middleware": {
			build:  func(p *panel.Panel) { p.Middleware(RequireUserAccount).PanelItems(login().SkipAuth()) },
			open:   []string{"/login", "/login/code"},
			closed: []string{"/login/audit", "/login/help"},
		},
		"with a login of the app's own": {
			build:  func(p *panel.Panel) { p.AuthMiddleware(RequireUserAccount).PanelItems(home) },
			open:   []string{"/login"},
			closed: []string{"/"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			mux := http.NewServeMux()
			p := panel.New(mux).ID("admin").Path("admin")
			tc.build(p)
			p.RegisterRoutes()
			get := func(path string) *httptest.ResponseRecorder {
				response := httptest.NewRecorder()
				mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/admin"+path, nil))
				return response
			}
			for _, path := range tc.open {
				if response := get(path); response.Code != http.StatusOK {
					t.Errorf("GET %s as a guest: status %d, Location %q; want it served", path, response.Code, response.Header().Get("Location"))
				}
			}
			for _, path := range tc.closed {
				response := get(path)
				if to := response.Header().Get("Location"); response.Code != http.StatusSeeOther || !strings.HasPrefix(to, "/admin/login") {
					t.Errorf("GET %s as a guest: status %d, Location %q; want a redirect to sign in", path, response.Code, to)
				}
			}
		})
	}

	// The pattern of the app's own handler may name a host.
	app := http.NewServeMux()
	app.Handle("GET example.com/login", RequireUserAccount(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })))
	response := httptest.NewRecorder()
	app.ServeHTTP(response, withPanelPath(httptest.NewRequest(http.MethodGet, "http://example.com/login", nil), "/admin"))
	if response.Code != http.StatusOK {
		t.Errorf("GET example.com/login as a guest: status %d, Location %q; want it served", response.Code, response.Header().Get("Location"))
	}
}
