package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/internal/apptest"
)

// An app outside CSPMode (the default) needs frame protection and the other
// security headers without a CSP, whose script-src would stop the regular
// Alpine build.
func TestSecurityHeadersWithoutACSP(t *testing.T) {
	previous := apptest.Config()
	t.Cleanup(func() { apptest.SetConfig(previous) })
	apptest.SetConfig(config.New())
	apptest.Config().AppEnv = config.EnvProduction

	recorder := httptest.NewRecorder()
	SecurityHeaders(okHandler).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/admin", nil))
	want := map[string]string{
		"X-Frame-Options":            "SAMEORIGIN",
		"X-Content-Type-Options":     "nosniff",
		"Referrer-Policy":            "strict-origin-when-cross-origin",
		"Cross-Origin-Opener-Policy": "same-origin",
		"Permissions-Policy":         "camera=(), microphone=(), geolocation=()",
		"Strict-Transport-Security":  "max-age=31536000",
	}
	for name, value := range want {
		if got := recorder.Header().Get(name); got != value {
			t.Errorf("%s = %q, want %q", name, got, value)
		}
	}
	if csp := recorder.Header().Get("Content-Security-Policy"); csp != "" {
		t.Errorf("SecurityHeaders sent a CSP: %q", csp)
	}

	// SecurityHeadersCSP sends the same headers (and, in CSPMode, a CSP).
	withCSP := httptest.NewRecorder()
	SecurityHeadersCSP(okHandler).ServeHTTP(withCSP, httptest.NewRequest(http.MethodGet, "/admin", nil))
	for name, value := range want {
		if got := withCSP.Header().Get(name); got != value {
			t.Errorf("SecurityHeadersCSP: %s = %q, want %q", name, got, value)
		}
	}
}

// includeSubDomains and preload commit every subdomain (and, for preload, the
// browsers' built-in list) to HTTPS for a year or more; a framework must not
// send them on the app's behalf. The app can opt in.
func TestProductionHSTSLeavesSubdomainsAndPreloadToTheApp(t *testing.T) {
	previous := apptest.Config()
	t.Cleanup(func() { apptest.SetConfig(previous) })
	apptest.SetConfig(config.New())
	apptest.Config().AppEnv = config.EnvProduction

	hsts := func() string {
		recorder := httptest.NewRecorder()
		SecurityHeadersCSP(okHandler).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
		return recorder.Header().Get("Strict-Transport-Security")
	}
	if got := hsts(); got != "max-age=31536000" {
		t.Errorf("default Strict-Transport-Security = %q, want max-age=31536000 only", got)
	}
	apptest.Config().StrictTransportSecurity = "max-age=63072000; includeSubDomains; preload"
	if got := hsts(); got != "max-age=63072000; includeSubDomains; preload" {
		t.Errorf("configured Strict-Transport-Security = %q, want the configured value", got)
	}
}
