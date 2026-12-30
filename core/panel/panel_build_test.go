package panel

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/core/asset"
)

// A page opened before a deploy keeps the old build's scripts and styles. A
// link there swapped the new build's page into it, whose components those
// scripts may not have: "appWelcome is not defined".
func TestALinkFromAnOlderBuildsPageLoadsInFull(t *testing.T) {
	const path = "/admin/logs?page=2"
	link := func(build string) *http.Request {
		request := contentNavigation(path, "http://localhost/admin/users")
		request.Header.Set(asset.BuildHeader, build)
		return request
	}
	back := func(build string) *http.Request {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		request.Header.Set("HX-History-Restore-Request", "true")
		request.Header.Set(asset.BuildHeader, build)
		return request
	}
	with := func(request *http.Request, change func(*http.Request)) *http.Request {
		change(request)
		return request
	}

	cases := []struct {
		name                      string
		request                   *http.Request
		wantRedirect, wantRefresh string
	}{
		{"a link", link("older"), path, ""},
		{"Back", back("older"), "", "true"},
		{"a link on a page of this build", link(asset.BuildID()), "", ""},
		{"Back on a page of this build", back(asset.BuildID()), "", ""},
		// An app's own shell, or a page that has just been loaded in full.
		{"a page that names no build", link(""), "", ""},
		{"a table's refresh", with(link("older"), func(r *http.Request) { r.Header.Set("HX-Target", "div#logs") }), "", ""},
		{"a save", with(link("older"), func(r *http.Request) { r.Method = http.MethodPost }), "", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			newCrossingPanels(t).ServeHTTP(response, tc.request)
			header := response.Header()

			if got := header.Get("HX-Redirect"); got != tc.wantRedirect {
				t.Errorf("HX-Redirect = %q, want %q", got, tc.wantRedirect)
			}
			if got := header.Get("HX-Refresh"); got != tc.wantRefresh {
				t.Errorf("HX-Refresh = %q, want %q", got, tc.wantRefresh)
			}
			wantStatus, wantCaching := http.StatusNoContent, ""
			if tc.wantRedirect+tc.wantRefresh != "" {
				wantStatus, wantCaching = http.StatusOK, "no-store"
			}
			if response.Code != wantStatus || header.Get("Cache-Control") != wantCaching {
				t.Errorf("status = %d, Cache-Control = %q; want %d, %q", response.Code, header.Get("Cache-Control"), wantStatus, wantCaching)
			}
			// The page learns of the new build from the answer.
			if got := header.Get(asset.BuildHeader); got != asset.BuildID() {
				t.Errorf("%s = %q, want the server's, %q", asset.BuildHeader, got, asset.BuildID())
			}
		})
	}
}

// The load the redirect asks for names no build, so it can't be redirected in
// its turn, whichever build answers.
func TestAFullLoadIsNeverSentOn(t *testing.T) {
	response := httptest.NewRecorder()
	newCrossingPanels(t).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/admin/logs", nil))
	if response.Code != http.StatusNoContent || response.Header().Get("HX-Redirect")+response.Header().Get("HX-Refresh") != "" {
		t.Fatalf("status = %d, headers %v; want the page", response.Code, response.Header())
	}
}
