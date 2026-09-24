package panel

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func newCrossingPanels(t *testing.T) *http.ServeMux {
	t.Helper()
	baseMux := http.NewServeMux()
	for _, path := range []string{"admin", "operator"} {
		stack := NewPanel(baseMux).Path(path).generateStack()
		stack.Root.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		})
	}
	return baseMux
}

func TestContentNavigationIntoAnotherPanelForcesFullLoad(t *testing.T) {
	mux := newCrossingPanels(t)

	cases := []struct {
		name, current, target, wantRedirect string
	}{
		{"operator to admin", "http://localhost/operator/dashboard", "/admin/logs?page=2", "/admin/logs?page=2"},
		{"admin to operator", "http://localhost/admin/logs", "/operator", "/operator"},
		{"within admin", "http://localhost/admin/users", "/admin/logs", ""},
		{"from a page outside any panel", "http://localhost/login", "/admin/logs", ""},
		{"from a path sharing a panel prefix", "http://localhost/administrator", "/admin/logs", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, tc.target, nil)
			request.Header.Set("HX-Request", "true")
			request.Header.Set("HX-Target", "div#content")
			request.Header.Set("HX-Current-URL", tc.current)
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)

			if got := response.Header().Get("HX-Redirect"); got != tc.wantRedirect {
				t.Fatalf("HX-Redirect = %q, want %q", got, tc.wantRedirect)
			}
		})
	}
}

func TestCrossPanelRequestsOutsideContentAreServed(t *testing.T) {
	mux := newCrossingPanels(t)

	for _, configure := range []func(*http.Request){
		func(r *http.Request) { r.Header.Set("HX-Target", "div#notifications") },
		func(r *http.Request) { r.Method = http.MethodPost; r.Header.Set("HX-Target", "div#content") },
		func(r *http.Request) { r.Header.Del("HX-Request"); r.Header.Set("HX-Target", "div#content") },
	} {
		request := httptest.NewRequest(http.MethodGet, "/admin/logs", nil)
		request.Header.Set("HX-Request", "true")
		request.Header.Set("HX-Current-URL", "http://localhost/operator")
		configure(request)
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)

		if response.Code != http.StatusNoContent || response.Header().Get("HX-Redirect") != "" {
			t.Fatalf("status = %d, HX-Redirect = %q; want request served in place", response.Code, response.Header().Get("HX-Redirect"))
		}
	}
}
