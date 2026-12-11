package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/internal/apptest"
)

func serveWithCSPMode(t *testing.T, cspMode bool) (policy string, nonce string) {
	t.Helper()
	previous := apptest.Config()
	t.Cleanup(func() { apptest.SetConfig(previous) })
	apptest.SetConfig(config.New())
	apptest.Config().CSPMode = cspMode

	recorder := httptest.NewRecorder()
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nonce, _ = r.Context().Value(ctxkeys.NonceKey).(string)
	})
	SecurityHeadersCSP(handler).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/admin", nil))
	return recorder.Header().Get("Content-Security-Policy"), nonce
}

func directive(policy, name string) string {
	for _, part := range strings.Split(policy, ";") {
		part = strings.TrimSpace(part)
		if part == name || strings.HasPrefix(part, name+" ") {
			return part
		}
	}
	return ""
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

// With 'strict-dynamic', a script created by a trusted script is trusted, and
// htmx (in the nonce'd bundle) re-creates every <script> in swapped HTML: a
// script from any site reaching a response would run. Scripts now need this
// site or the page's nonce.
func TestScriptsNeedThisSiteOrTheNonce(t *testing.T) {
	policy, nonce := serveWithCSPMode(t, true)
	if got, want := directive(policy, "script-src"), "script-src 'self' 'nonce-"+nonce+"'"; got != want {
		t.Errorf("script-src = %q, want %q", got, want)
	}
	if strings.Contains(policy, "strict-dynamic") {
		t.Errorf("the policy trusts scripts created by scripts: %q", policy)
	}
}

// style-src had no nonce, so every nonce'd <style> was blocked: the CSS
// variables block, a RootTags or HeadFunc style, ApexCharts' stylesheet.
func TestStyleElementsCanUseTheNonce(t *testing.T) {
	policy, nonce := serveWithCSPMode(t, true)
	if got, want := directive(policy, "style-src"), "style-src 'self' 'nonce-"+nonce+"'"; got != want {
		t.Errorf("style-src = %q, want %q", got, want)
	}
}
