package middleware

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/sessions"
	"github.com/iridiumgo/iridium/bootstrap/auth"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/config"
	pagepanel "github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/network/sse"
)

// The panel strips its path before routing, so RequireUserAccount sees
// panel-relative paths. Its login exemption compared them with the panel's
// full login path, so it skipped the session check for a protected page at
// /admin/login inside the panel (/admin/admin/login), and never for the
// panel's own login page. Only the routes registered as /login pass now.
func TestRequireUserAccountExemptsOnlyTheLoginRoutes(t *testing.T) {
	previousConfig, previousStore, previousBroker := config.Config, auth.Store, sse.GlobalBroker
	t.Cleanup(func() { config.Config, auth.Store, sse.GlobalBroker = previousConfig, previousStore, previousBroker })
	config.Config = config.NewIridiumConfig()
	auth.Store = sessions.NewCookieStore(bytes.Repeat([]byte{0x44}, 32))
	sse.GlobalBroker = nil
	viewdefaults.RegisterDefaultViews()

	mux := http.NewServeMux()
	panel.NewPanel(mux).ID("admin").Path("admin").
		AuthMiddleware(RequireUserAccount).
		PanelItems(
			pagepanel.NewCustomPanelPage("Reports", "/reports"),
			pagepanel.NewPanelNavGroup("Admin").Children(
				pagepanel.NewCustomPanelPage("Login activity", "/login"),
			),
			pagepanel.NewCustomPanelPage("Board", "/{team}/board"),
		).
		RegisterRoutes()
	// RequireUserAccount on every route, the login page included.
	panel.NewPanel(mux).ID("portal").Path("portal").
		PanelMiddleware(RequireUserAccount).
		PanelItems(
			pagepanel.NewCustomPanelPage("Sign in", "/login").SkipAuth(),
			pagepanel.NewCustomPanelPage("Reports", "/reports"),
		).
		RegisterRoutes()
	if sse.GlobalBroker != nil {
		defer sse.GlobalBroker.Close()
	}

	for _, tc := range []struct {
		path, login string
	}{
		{path: "/admin/reports", login: "/admin/login"},
		{path: "/admin/admin/login", login: "/admin/login"},
		{path: "/admin/login/board", login: "/admin/login"},
		{path: "/portal/reports", login: "/portal/login"},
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
