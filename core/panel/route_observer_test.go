package panel

import (
	"github.com/goiridium/iridium/network/wrapper"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

// A composed middleware/prefix route must be reported at its public mounted URL.
func TestObservedRoutesReachTheMountedHandler(t *testing.T) {
	base := http.NewServeMux()
	var patterns []string
	p := NewPanel(base).Path("operator").ObserveRoutes(func(pattern string) { patterns = append(patterns, pattern) })
	stack := p.generateStack()
	wrapper.NewPrefixMux(stack.Auth, "/events").WithMiddleware(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Audit-Middleware", "ran")
			next.ServeHTTP(w, r)
		})
	}).HandleFunc("POST /{id}/save", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("id") != "42" {
			t.Errorf("selected ID = %q", r.PathValue("id"))
		}
		w.WriteHeader(http.StatusNoContent)
	})
	want := []string{"/operator/{path...}", "/operator", "POST /operator/events/{id}/save"}
	if !reflect.DeepEqual(patterns, want) {
		t.Fatalf("registered patterns = %v, want %v", patterns, want)
	}
	rec := httptest.NewRecorder()
	base.ServeHTTP(rec, httptest.NewRequest("POST", "/operator/events/42/save", nil))
	if rec.Code != http.StatusNoContent || rec.Header().Get("X-Audit-Middleware") != "ran" {
		t.Fatalf("mounted handler: status %d, middleware %q", rec.Code, rec.Header().Get("X-Audit-Middleware"))
	}
	rec = httptest.NewRecorder()
	base.ServeHTTP(rec, httptest.NewRequest("GET", "/operator/events/42/save", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET save = %d, want 405", rec.Code)
	}
}

func TestConflictingRegistrationIsNotReportedAsInstalled(t *testing.T) {
	mux := wrapper.NewGeneralMux(http.NewServeMux())
	var patterns []string
	mux.ObserveRoutes("/admin", func(pattern string) { patterns = append(patterns, pattern) })
	mux.HandleFunc("GET /form", func(http.ResponseWriter, *http.Request) {})
	func() {
		defer func() {
			if recover() == nil {
				t.Error("duplicate registration did not panic")
			}
		}()
		mux.HandleFunc("GET /form", func(http.ResponseWriter, *http.Request) {})
	}()
	if !reflect.DeepEqual(patterns, []string{"GET /admin/form"}) {
		t.Fatalf("recorded %v", patterns)
	}
}
