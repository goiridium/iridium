package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/iridiumgo/iridium/config"
)

// includeSubDomains and preload commit every subdomain (and, for preload, the
// browsers' built-in list) to HTTPS for a year or more; a framework must not
// send them on the app's behalf. The app can opt in.
func TestProductionHSTSLeavesSubdomainsAndPreloadToTheApp(t *testing.T) {
	previous := config.Config
	t.Cleanup(func() { config.Config = previous })
	config.Config = config.NewIridiumConfig()
	config.Config.AppEnv = "production"

	hsts := func() string {
		recorder := httptest.NewRecorder()
		SecurityHeadersMiddleware(okHandler).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
		return recorder.Header().Get("Strict-Transport-Security")
	}
	if got := hsts(); got != "max-age=31536000" {
		t.Errorf("default Strict-Transport-Security = %q, want max-age=31536000 only", got)
	}
	config.Config.StrictTransportSecurity = "max-age=63072000; includeSubDomains; preload"
	if got := hsts(); got != "max-age=63072000; includeSubDomains; preload" {
		t.Errorf("configured Strict-Transport-Security = %q, want the configured value", got)
	}
}
