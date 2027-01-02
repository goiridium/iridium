package panel_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/panel"
)

// A page's sub-pages and nested pages were registered on the page's own tier,
// so every child of a SkipAuth page, and every route beneath it, was served
// without the panel's AuthMiddleware. Each child now gets the tier its own
// flags ask for, still behind its parent page's middleware. Those of a
// standalone page answered at the panel's root, without their parent's route.
func TestPagesBeneathAPageGetTheTierTheirOwnFlagsAskFor(t *testing.T) {
	defaults.RegisterDefaultViews()
	// What ran is kept on the response: the tabs of an open page ask the
	// sign-in about their user too, with a response of their own.
	record := func(name string) func(http.Handler) http.Handler {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Add("Ran", name)
				next.ServeHTTP(w, r)
			})
		}
	}
	auth := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Add("Ran", "auth")
			if r.Header.Get("X-Signed-In") == "" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(w, r)
		})
	}

	for place, add := range map[string]func(p *panel.Panel, public, private *pages.CustomPanelPage) *panel.Panel{
		"PanelItems": func(p *panel.Panel, public, private *pages.CustomPanelPage) *panel.Panel {
			return p.PanelItems(public, private)
		},
		"StandalonePages": func(p *panel.Panel, public, private *pages.CustomPanelPage) *panel.Panel {
			return p.StandalonePages(public, private)
		},
	} {
		public := pages.NewCustomPanelPage("Public", "/public").SkipAuth().
			Middleware(record("public")).
			SubPages(
				pages.NewCustomPanelPage("Account", "/account"),
				pages.NewCustomPanelPage("About", "/about").SkipAuth().SubPages(
					pages.NewCustomPanelPage("Billing", "/billing"),
				),
			).
			NestedPages("docs", pages.NewCustomPanelPage("Draft", "/draft"))
		private := pages.NewCustomPanelPage("Private", "/private").SubPages(
			pages.NewCustomPanelPage("Status", "/status").SkipAuth(),
		)
		base := http.NewServeMux()
		add(panel.New(base).Path("admin"), public, private).
			Middleware(record("root")).
			PanelMiddleware(record("panel")).
			AuthMiddleware(auth).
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
			{target: "/admin/account", ran: "root,panel", status: http.StatusNotFound},
		} {
			request := httptest.NewRequest(http.MethodGet, test.target, nil)
			if test.signedIn {
				request.Header.Set("X-Signed-In", "1")
			}
			response := httptest.NewRecorder()
			base.ServeHTTP(response, request)
			if got := strings.Join(response.Header().Values("Ran"), ","); got != test.ran || response.Code != test.status {
				t.Errorf("%s: %s (signed in: %v): status %d, middleware ran %q; want %d and %q", place, test.target, test.signedIn, response.Code, got, test.status, test.ran)
			}
		}
	}
}
