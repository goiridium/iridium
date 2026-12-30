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
// The toast said "Please try again...", as if trying again would do; it says
// what was wrong, though not which of the two.
func TestARefusedSignInSaysSoInItsResponse(t *testing.T) {
	h := newLoginHarness(t, "refused", config.LoginThrottle{MaxFailures: 1})
	const client = "203.0.113.11:4100"
	for _, want := range []string{"Wrong email or password.", "Too many attempts"} {
		response := h.signIn(client, "ada@example.com", "guess")
		if response.Code != http.StatusOK {
			t.Fatalf("a refused sign-in answered %d", response.Code)
		}
		if toast := toastIn(t, response); !strings.Contains(toast, want) {
			t.Errorf("the toast is %s, want %q", toast, want)
		}
	}
}

// A refused sign-in reloaded #content, which the page's own view didn't have:
// htmx warned of a missing target at every wrong password, and the password
// stayed in its box. A reload would lose the email too, so the form comes
// back in the response instead, with the email in it and never the password,
// and the page is told to clear that.
func TestARefusedSignInKeepsItsForm(t *testing.T) {
	h := newLoginHarness(t, "kept", config.LoginThrottle{})
	if page := h.get("203.0.113.12:4100"); !strings.Contains(page.Body.String(), `id="content"`) {
		t.Error("the login page has no #content for a reload to replace")
	}

	response := h.signIn("203.0.113.12:4100", "ada@example.com", "guess")
	if location := response.Header().Get("HX-Location"); location != "" {
		t.Errorf("a refused sign-in reloads the page (HX-Location %s)", location)
	}
	if body := response.Body.String(); !strings.Contains(body, `value="ada@example.com"`) || strings.Contains(body, "guess") {
		t.Errorf("the response should hold the form with its email and no password: %s", body)
	}
	if trigger := response.Header().Get("HX-Trigger"); !strings.Contains(trigger, loginRefused) {
		t.Errorf("HX-Trigger %q doesn't tell the page to clear the password", trigger)
	}
}
