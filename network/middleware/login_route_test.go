package middleware

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/bootstrap/auth"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/internal/testauth"
	"github.com/goiridium/iridium/network/sse"
	"github.com/gorilla/sessions"
)

// The panel strips its path before routing, so RequireUserAccount sees
// panel-relative paths. Its login exemption compared them with the panel's
// full login path, so it skipped the session check for a protected page at
// /admin/login inside the panel (/admin/admin/login), and never for the
// panel's own login page. Only the routes registered as /login pass now.
func TestRequireUserAccountExemptsOnlyTheLoginRoutes(t *testing.T) {
	previousConfig, previousStore, previousBroker := apptest.Config(), auth.Store, sse.GlobalBroker
	t.Cleanup(func() {
		apptest.SetConfig(previousConfig)
		auth.Store, sse.GlobalBroker = previousStore, previousBroker
	})
	apptest.SetConfig(config.New())
	auth.Store = sessions.NewCookieStore(bytes.Repeat([]byte{0x44}, 32))
	testauth.Use(t)
	sse.GlobalBroker = nil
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
	if sse.GlobalBroker != nil {
		defer sse.GlobalBroker.Close()
	}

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
