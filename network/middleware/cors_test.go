package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/iridiumgo/iridium/config"
)

// Sandboxed iframes, file: pages and some cross-origin redirects all send
// "Origin: null". Listing "null" in AllowedOrigins would let any of them read
// responses with the user's cookies and the exposed CSRF token.
func TestCORSNeverAllowsTheNullOrigin(t *testing.T) {
	previous := config.Config.AllowedOrigins
	t.Cleanup(func() { config.Config.AllowedOrigins = previous })
	config.Config.AllowedOrigins = []string{"null", "", "https://allowed.example.com"}

	for _, origin := range []string{"null", ""} {
		request := httptest.NewRequest(http.MethodGet, "/admin", nil)
		if origin != "" {
			request.Header.Set("Origin", origin)
		}
		recorder := httptest.NewRecorder()
		CORSMiddleware(okHandler).ServeHTTP(recorder, request)
		if got := recorder.Header().Get("Access-Control-Allow-Origin"); got != "" || recorder.Header().Get("Access-Control-Allow-Credentials") != "" {
			t.Errorf("Origin %q was allowed (Access-Control-Allow-Origin %q)", origin, got)
		}
	}

	request := httptest.NewRequest(http.MethodGet, "/admin", nil)
	request.Header.Set("Origin", "https://allowed.example.com")
	recorder := httptest.NewRecorder()
	CORSMiddleware(okHandler).ServeHTTP(recorder, request)
	if got := recorder.Header().Get("Access-Control-Allow-Origin"); got != "https://allowed.example.com" {
		t.Errorf("a listed origin was refused: %q", got)
	}
}
