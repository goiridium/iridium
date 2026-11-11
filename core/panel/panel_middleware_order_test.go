package panel_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/views/defaults"
	pagepanel "github.com/goiridium/iridium/core/page/panel"
	"github.com/goiridium/iridium/core/panel"
)

// The panel's middleware docs said PanelMiddleware runs after AuthMiddleware
// ("the request is already authenticated; use it for permission checks").
// The stack runs Middleware, then PanelMiddleware, then AuthMiddleware, so a
// check placed in PanelMiddleware saw no user. This pins the order the docs
// now describe, and which tiers SkipAuth and SkipPanel leave out.
func TestPanelMiddlewareRunsInTheDocumentedOrder(t *testing.T) {
	defaults.RegisterDefaultViews()
	var ran []string
	record := func(name string) func(http.Handler) http.Handler {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				ran = append(ran, name)
				next.ServeHTTP(w, r)
			})
		}
	}

	base := http.NewServeMux()
	panel.NewPanel(base).Path("admin").
		Middleware(record("root")).
		PanelMiddleware(record("panel")).
		AuthMiddleware(record("auth")).
		PanelItems(
			pagepanel.NewCustomPanelPage("Reports", "/reports"),
			pagepanel.NewCustomPanelPage("Welcome", "/welcome").SkipAuth(),
			pagepanel.NewCustomPanelPage("Login", "/login").SkipAuth().SkipPanel(),
			pagepanel.NewCustomPanelPage("Status", "/status").SkipPanel(),
		).
		RegisterRoutes()

	for target, want := range map[string]string{
		"/admin/reports": "root,panel,auth",
		"/admin/welcome": "root,panel",
		"/admin/login":   "root",
		"/admin/status":  "root,panel,auth",
	} {
		ran = nil
		response := httptest.NewRecorder()
		base.ServeHTTP(response, httptest.NewRequest(http.MethodGet, target, nil))
		if got := strings.Join(ran, ","); got != want || response.Code != http.StatusOK {
			t.Errorf("%s: status %d, middleware ran %q, want %q", target, response.Code, got, want)
		}
	}
}
