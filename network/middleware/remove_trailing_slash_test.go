package middleware

import (
	"bufio"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// In front of the mux, the middleware sees the request target exactly as the
// client sent it. A target such as "//evil.example/" must not come back as a
// protocol-relative Location that sends the browser to another site.
func TestRemoveTrailingSlashRedirectsStayOnSite(t *testing.T) {
	cases := map[string]string{
		"//evil.example/":        "/evil.example",
		"///evil.example/":       "/evil.example",
		"/%2Fevil.example/":      "/%2Fevil.example",
		`/\evil.example/`:        "/%5Cevil.example",
		"//evil.example/?next=1": "/evil.example?next=1",
		"/users/":                "/users",
		"/users/?page=2":         "/users?page=2",
	}
	for target, wantLocation := range cases {
		t.Run(target, func(t *testing.T) {
			request, err := http.ReadRequest(bufio.NewReader(strings.NewReader("GET " + target + " HTTP/1.1\r\nHost: site.example\r\n\r\n")))
			if err != nil {
				t.Fatalf("parse request line: %v", err)
			}
			response := httptest.NewRecorder()
			RemoveTrailingSlash(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
				t.Error("the request was passed on instead of redirected")
			})).ServeHTTP(response, request)

			location := response.Header().Get("Location")
			if response.Code != http.StatusMovedPermanently || location != wantLocation {
				t.Fatalf("status %d, Location %q; want 301 to %q", response.Code, location, wantLocation)
			}
			base, _ := url.Parse("https://site.example/page")
			resolved, err := base.Parse(strings.ReplaceAll(location, `\`, "/"))
			if err != nil || resolved.Host != "site.example" {
				t.Fatalf("Location %q leaves the site (resolves to %v)", location, resolved)
			}
		})
	}
}
