package panel_test

import (
	stdcontext "context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type rvTenantKey struct{}

// Reviewer probe: two page middlewares that depend on each other (load the
// tenant, then require it) must run in the same order on the page route and
// on the routes beneath the page.
func TestReviewerPageMiddlewareRunsInTheSameOrderOnEveryRoute(t *testing.T) {
	defaults.RegisterDefaultViews()
	loadTenant := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r.WithContext(stdcontext.WithValue(r.Context(), rvTenantKey{}, "acme")))
		})
	}
	requireTenant := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Context().Value(rvTenantKey{}) == nil {
				http.Error(w, "no tenant", http.StatusTeapot)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
	page := panel.NewCustomPanelPage("Billing", "/billing").
		Middleware(loadTenant, requireTenant).
		CustomRoutes(func(mux wrapper.IMux) {
			mux.HandleFunc("/invoices", func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			})
		})
	page.CompileRoute("")
	mux := http.NewServeMux()
	page.RegisterRoutes(wrapper.NewGeneralMux(mux))

	got := map[string]int{}
	for _, target := range []string{"/billing", "/billing/invoices"} {
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, target, nil))
		got[target] = response.Code
	}
	t.Logf("statuses: %v", got)
	if got["/billing"] == http.StatusTeapot || got["/billing/invoices"] == http.StatusTeapot {
		t.Fatalf("page middleware ran in a different order on one route: %v", got)
	}
}
