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

// Panels and pages keep the middleware they are given. Middleware (and
// PanelMiddleware, AuthMiddleware) kept the caller's slice, and the Append
// variants appended to it, so reusing one list that had room to spare wrote
// every addition into the same array: a panel or page ran the middleware
// added last, anywhere, instead of its own, such as another panel's access
// check in place of its own.
func TestPanelsAndPagesKeepTheirOwnMiddleware(t *testing.T) {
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
	// A shared list with room to spare, as append usually leaves one.
	shared := make([]func(http.Handler) http.Handler, 0, 8)
	shared = append(shared, record("shared"))

	base := http.NewServeMux()
	for _, name := range []string{"first", "second"} {
		panel.NewPanel(base).ID("shared-" + name).Path("shared-" + name).
			Middleware(shared...).AppendMiddleware(record(name + "-root")).
			PanelMiddleware(shared...).AppendPanelMiddleware(record(name + "-panel")).
			AuthMiddleware(shared...).AppendAuthMiddleware(record(name + "-auth")).
			PanelItems(
				pagepanel.NewCustomPanelPage("Reports", "/reports").
					Middleware(shared...).AppendMiddleware(record(name + "-page")),
			).
			RegisterRoutes()
	}

	for _, name := range []string{"first", "second"} {
		ran = nil
		response := httptest.NewRecorder()
		base.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/shared-"+name+"/reports", nil))
		want := strings.Join([]string{
			"shared", name + "-root", "shared", name + "-panel", "shared", name + "-auth", "shared", name + "-page",
		}, ",")
		if got := strings.Join(ran, ","); got != want || response.Code != http.StatusOK {
			t.Errorf("%s panel: status %d, middleware ran %q, want %q", name, response.Code, got, want)
		}
	}
}
