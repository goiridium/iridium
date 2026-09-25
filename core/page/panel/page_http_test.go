package panel_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/network/wrapper"
)

// servePage registers a compiled page on a fresh mux and serves one request,
// reporting a panic instead of letting it end the test binary.
func servePage(t *testing.T, page interface {
	CompileRoute(string)
	RegisterRoutes(wrapper.IMux)
}, method, target string) (response *httptest.ResponseRecorder, panicked any) {
	t.Helper()
	defaults.RegisterDefaultViews()
	page.CompileRoute("")
	mux := http.NewServeMux()
	page.RegisterRoutes(wrapper.NewGeneralMux(mux))

	response = httptest.NewRecorder()
	func() {
		defer func() { panicked = recover() }()
		mux.ServeHTTP(response, httptest.NewRequest(method, target, nil))
	}()
	return response, panicked
}

// A page tab whose route needs a value the current request lacks (here a list
// page sharing its tabs with a record sub-page) failed to resolve the page
// chrome. The page resolvers used the Must variant, which logs and returns nil,
// and the view then dereferenced the nil page: a panic instead of an error.
func TestPageTabWithUnavailableRouteValueFailsCleanly(t *testing.T) {
	list := panel.NewCustomPanelPage("List", "/list")
	list.SubPages(panel.NewCustomPanelPage("Record", "/{id}"))

	response, panicked := servePage(t, list, http.MethodGet, "/list")
	if panicked != nil {
		t.Fatalf("rendering the page panicked: %v", panicked)
	}
	if response.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d for a tab the page cannot link", response.Code, http.StatusInternalServerError)
	}

	// The record page itself has every value its tabs need.
	response, panicked = servePage(t, list, http.MethodGet, "/list/7")
	if panicked != nil || response.Code != http.StatusOK {
		t.Fatalf("record page: status %d, panic %v; want 200", response.Code, panicked)
	}
}
