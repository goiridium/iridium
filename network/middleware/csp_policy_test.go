package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
)

func serveWithCSPMode(t *testing.T, cspMode bool) (policy string, nonce string) {
	t.Helper()
	previous := config.Config
	t.Cleanup(func() { config.Config = previous })
	config.Config = config.NewIridiumConfig()
	config.Config.CSPMode = cspMode

	recorder := httptest.NewRecorder()
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nonce, _ = r.Context().Value(ctxkeys.NonceKey).(string)
	})
	SecurityHeadersMiddleware(handler).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/admin", nil))
	return recorder.Header().Get("Content-Security-Policy"), nonce
}

// The middleware sent its policy whatever CSPMode said, and the regular
// Alpine build evaluates expressions the policy refuses: an app that mounted
// it without CSPMode had every Alpine component broken.
func TestTheCSPIsSentOnlyInCSPMode(t *testing.T) {
	if policy, nonce := serveWithCSPMode(t, false); policy != "" || nonce == "" {
		t.Errorf("without CSPMode: policy %q (want none), nonce %q (want one)", policy, nonce)
	}
	if policy, nonce := serveWithCSPMode(t, true); policy == "" || !strings.Contains(policy, nonce) {
		t.Errorf("in CSPMode: policy %q, nonce %q", policy, nonce)
	}
}
