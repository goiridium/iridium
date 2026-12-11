package panel

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// newCrossingApp serves panels at paths that know each other, as an app's
// do (its Context carries them).
func newCrossingApp(t *testing.T, paths ...string) *http.ServeMux {
	t.Helper()
	baseMux := http.NewServeMux()
	var panels []*Panel
	appContext := func(ctx context.Context) context.Context { return NewPanelsContext(ctx, panels) }
	for _, path := range paths {
		panels = append(panels, New(baseMux).Path(path).AppContext(appContext))
	}
	for _, p := range panels {
		p.generateStack().Root.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		})
	}
	return baseMux
}

func newCrossingPanels(t *testing.T) *http.ServeMux {
	return newCrossingApp(t, "admin", "operator")
}

func contentNavigation(target, current string) *http.Request {
	request := httptest.NewRequest(http.MethodGet, target, nil)
	request.Header.Set("HX-Request", "true")
	request.Header.Set("HX-Target", "div#content")
	request.Header.Set("HX-Current-URL", current)
	return request
}

// The mounted panels were one registry for the process, so another app's
// panel counted as this app's: a page of North's admin panel at a path where
// South mounts a panel of its own loaded in full, as if it had left the
// panel.
func TestAPanelKnowsOnlyItsOwnAppsPanels(t *testing.T) {
	north := newCrossingApp(t, "admin")
	newCrossingApp(t, "admin", "admin/reports")

	response := httptest.NewRecorder()
	north.ServeHTTP(response, contentNavigation("/admin/users", "http://localhost/admin/reports/weekly"))
	if got := response.Header().Get("HX-Redirect"); got != "" {
		t.Fatalf("a navigation within North's admin panel was reloaded in full (HX-Redirect %q)", got)
	}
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
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, contentNavigation(tc.target, tc.current))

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
