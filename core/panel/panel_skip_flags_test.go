package panel_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/views/defaults"
	pagepanel "github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/core/resource"
)

// Resource pages and navigation-group children were always registered behind
// the panel's AuthMiddleware, so their SkipAuth and SkipPanel were ignored: a
// public page placed in a group or a resource demanded a login. They now get
// the tier their flags ask for, as top-level pages do.
func TestGroupedAndResourcePagesKeepTheirSkipFlags(t *testing.T) {
	defaults.RegisterDefaultViews()
	var ran []string
	record := func(name string, status int) func(http.Handler) http.Handler {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				ran = append(ran, name)
				if status != 0 {
					w.WriteHeader(status)
					return
				}
				next.ServeHTTP(w, r)
			})
		}
	}

	help := pagepanel.NewPanelNavGroup("Help").Children(
		pagepanel.NewCustomPanelPage("Status", "/status").SkipAuth(),
		pagepanel.NewCustomPanelPage("Private", "/private"),
		pagepanel.NewPanelNavGroup("Legal").Children(
			pagepanel.NewCustomPanelPage("Terms", "/terms").SkipAuth().SkipPanel(),
		),
	)
	docs := resource.NewResource[struct{}]("Docs").Pages(
		pagepanel.NewCustomPanelPage("Guide", "/guide").SkipAuth(),
		pagepanel.NewCustomPanelPage("Drafts", "/drafts"),
	)
	base := http.NewServeMux()
	panel.NewPanel(base).Path("admin").
		Middleware(record("root", 0)).
		PanelMiddleware(record("panel", 0)).
		AuthMiddleware(record("auth", http.StatusUnauthorized)).
		PanelItems(help, docs).
		RegisterRoutes()

	for _, test := range []struct {
		target, ran string
		status      int
	}{
		{"/admin/help/status", "root,panel", http.StatusOK},
		{"/admin/help/private", "root,panel,auth", http.StatusUnauthorized},
		{"/admin/help/legal/terms", "root", http.StatusOK},
		{"/admin/docs/guide", "root,panel", http.StatusOK},
		{"/admin/docs/drafts", "root,panel,auth", http.StatusUnauthorized},
	} {
		ran = nil
		response := httptest.NewRecorder()
		base.ServeHTTP(response, httptest.NewRequest(http.MethodGet, test.target, nil))
		if got := strings.Join(ran, ","); got != test.ran || response.Code != test.status {
			t.Errorf("%s: status %d, middleware ran %q; want %d and %q", test.target, response.Code, got, test.status, test.ran)
		}
	}
}
