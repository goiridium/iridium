package panel_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/core/resource"
)

// Resource pages and navigation-group children were always registered behind
// the panel's AuthMiddleware, so their SkipAuth and SkipPanel were ignored: a
// public page placed in a group or a resource demanded a login. They now get
// the tier their flags ask for, as top-level pages do.
func TestGroupedAndResourcePagesKeepTheirSkipFlags(t *testing.T) {
	defaults.RegisterDefaultViews()
	// What ran is kept on the response: the tabs of an open page ask the
	// sign-in about their user too, with a response of their own.
	record := func(name string, status int) func(http.Handler) http.Handler {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Add("Ran", name)
				if status != 0 {
					w.WriteHeader(status)
					return
				}
				next.ServeHTTP(w, r)
			})
		}
	}

	help := pages.NewPanelNavGroup("Help").Children(
		pages.NewCustomPanelPage("Status", "/status").SkipAuth(),
		pages.NewCustomPanelPage("Private", "/private"),
		pages.NewPanelNavGroup("Legal").Children(
			pages.NewCustomPanelPage("Terms", "/terms").SkipAuth().SkipPanel(),
		),
	)
	docs := resource.New[struct{}]("Docs").Pages(
		pages.NewCustomPanelPage("Guide", "/guide").SkipAuth(),
		pages.NewCustomPanelPage("Drafts", "/drafts"),
	)
	base := http.NewServeMux()
	panel.New(base).Path("admin").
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
		response := httptest.NewRecorder()
		base.ServeHTTP(response, httptest.NewRequest(http.MethodGet, test.target, nil))
		if got := strings.Join(response.Header().Values("Ran"), ","); got != test.ran || response.Code != test.status {
			t.Errorf("%s: status %d, middleware ran %q; want %d and %q", test.target, response.Code, got, test.status, test.ran)
		}
	}
}
