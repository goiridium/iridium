package panel

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// Reviewer probe: a root page registered as "/{$}" (what BasePage now does)
// behind a mounted panel still answers the panel root with and without the
// trailing slash, and unknown URLs are 404.
func TestReviewerRootPagePatternBehindAMountedPanel(t *testing.T) {
	baseMux := http.NewServeMux()
	panel := NewPanel(baseMux).Path("admin")
	stack := panel.generateStack()
	stack.Auth.HandleFunc("/{$}", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	for target, want := range map[string]int{
		"/admin":          http.StatusNoContent,
		"/admin/":         http.StatusNoContent,
		"/admin/?feid=x":  http.StatusNoContent,
		"/admin/missing":  http.StatusNotFound,
		"/admin/a/b":      http.StatusNotFound,
		"/administrators": http.StatusNotFound,
	} {
		response := httptest.NewRecorder()
		baseMux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, target, nil))
		if response.Code != want {
			t.Errorf("%s: status %d (location %q), want %d", target, response.Code, response.Header().Get("Location"), want)
		}
	}
}
