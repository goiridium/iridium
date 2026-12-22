package example

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/notification"
)

var responseToasts = regexp.MustCompile(`<!--iridium-toasts:([A-Za-z0-9+/=]+)-->$`)

// toastIn returns the markup of the one toast response ends with.
func toastIn(t *testing.T, response *httptest.ResponseRecorder) string {
	t.Helper()
	match := responseToasts.FindStringSubmatch(response.Body.String())
	if match == nil {
		t.Fatalf("the response (%d) carries no toast: %q", response.Code, response.Body)
	}
	payload, err := base64.StdEncoding.DecodeString(match[1])
	if err != nil {
		t.Fatal(err)
	}
	var toasts []notification.NotifySSE
	if err := json.Unmarshal(payload, &toasts); err != nil || len(toasts) != 1 {
		t.Fatalf("the response carries %s, want one toast (%v)", payload, err)
	}
	return toasts[0].HTML
}

// A refused sign-in said so over the notification stream alone. A guest whose
// stream wasn't open (the page had just loaded, the connection had dropped,
// another tab had changed the browser's anonymous session) saw nothing at all.
func TestARefusedSignInSaysSoInItsResponse(t *testing.T) {
	h := newLoginHarness(t, "refused", config.LoginThrottle{MaxFailures: 1})
	const client = "203.0.113.11:4100"
	for _, want := range []string{"Login failed", "Too many attempts"} {
		response := h.signIn(client, "ada@example.com", "guess")
		if response.Code != http.StatusOK {
			t.Fatalf("a refused sign-in answered %d", response.Code)
		}
		if toast := toastIn(t, response); !strings.Contains(toast, want) {
			t.Errorf("the toast is %s, want %q", toast, want)
		}
	}
}
