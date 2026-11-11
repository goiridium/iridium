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

// A page's sub-pages and nested pages were registered on the page's own tier,
// so every child of a SkipAuth page, and every route beneath it, was served
// without the panel's AuthMiddleware. Each child now gets the tier its own
// flags ask for, still behind its parent page's middleware.
func TestPagesBeneathAPageGetTheTierTheirOwnFlagsAskFor(t *testing.T) {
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
	auth := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ran = append(ran, "auth")
			if r.Header.Get("X-Signed-In") == "" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(w, r)
		})
	}

	public := pagepanel.NewCustomPanelPage("Public", "/public").SkipAuth().
		Middleware(record("public")).
		SubPages(
			pagepanel.NewCustomPanelPage("Account", "/account"),
			pagepanel.NewCustomPanelPage("About", "/about").SkipAuth().SubPages(
				pagepanel.NewCustomPanelPage("Billing", "/billing"),
			),
		).
		NestedPages("docs", pagepanel.NewCustomPanelPage("Draft", "/draft"))
	private := pagepanel.NewCustomPanelPage("Private", "/private").SubPages(
		pagepanel.NewCustomPanelPage("Status", "/status").SkipAuth(),
	)
	base := http.NewServeMux()
	panel.NewPanel(base).Path("admin").
		Middleware(record("root")).
		PanelMiddleware(record("panel")).
		AuthMiddleware(auth).
		PanelItems(public, private).
		RegisterRoutes()

	for _, test := range []struct {
		target   string
		signedIn bool
		ran      string
		status   int
	}{
		{target: "/admin/public", ran: "root,panel,public", status: http.StatusOK},
		{target: "/admin/public/account", ran: "root,panel,auth", status: http.StatusUnauthorized},
		{target: "/admin/public/account", signedIn: true, ran: "root,panel,auth,public", status: http.StatusOK},
		{target: "/admin/public/about", ran: "root,panel,public", status: http.StatusOK},
		{target: "/admin/public/about/billing", ran: "root,panel,auth", status: http.StatusUnauthorized},
		{target: "/admin/public/docs/draft", ran: "root,panel,auth", status: http.StatusUnauthorized},
		{target: "/admin/private/status", ran: "root,panel", status: http.StatusOK},
	} {
		ran = nil
		request := httptest.NewRequest(http.MethodGet, test.target, nil)
		if test.signedIn {
			request.Header.Set("X-Signed-In", "1")
		}
		response := httptest.NewRecorder()
		base.ServeHTTP(response, request)
		if got := strings.Join(ran, ","); got != test.ran || response.Code != test.status {
			t.Errorf("%s (signed in: %v): status %d, middleware ran %q; want %d and %q", test.target, test.signedIn, response.Code, got, test.status, test.ran)
		}
	}
}
