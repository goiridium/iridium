package notification

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/goiridium/iridium/core/context/ctxnotification"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/network/wrapper"
)

// A toast's button works for 24 hours, and a Sticky toast can stay longer.
// Pressing one that had expired said "404 page not found", and the toast
// stayed with its button.
func TestAnExpiredNotificationActionSaysSoAndClosesItsToast(t *testing.T) {
	configureNotificationActionSigning(t)
	resetNotificationActionRegistry(t)
	Register(NewAction("undo", func(*ctxnotification.Action[notificationActionPayload]) error {
		t.Error("an expired button ran its action")
		return nil
	}))
	mux := http.NewServeMux()
	RegisterActionRoutes(wrapper.NewGeneralMux(mux))
	token := signedTemporaryActionClaims(t, temporaryActionClaims{
		Key:       "undo",
		ActionID:  "a1",
		Payload:   json.RawMessage(`{}`),
		Session:   sessionDigest("its-browser"),
		ToastID:   "archived-toast",
		ExpiresAt: time.Now().Add(-time.Hour).UnixMilli(),
	})
	press := func(browser string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(http.MethodPost, notificationActionRoute("undo")+"?token="+url.QueryEscape(token), nil)
		request.AddCookie(&http.Cookie{Name: apptest.Config().AnonCookieName(), Value: browser})
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		return response
	}

	response := press("its-browser")
	if message := strings.TrimSpace(response.Body.String()); response.Code != http.StatusGone || message != "This button has expired." {
		t.Errorf("status %d and %q, want %d and %q", response.Code, message, http.StatusGone, "This button has expired.")
	}
	var triggers map[string]map[string]string
	if err := json.Unmarshal([]byte(response.Header().Get("HX-Trigger")), &triggers); err != nil || triggers["toast-burn"]["id"] != "archived-toast" {
		t.Errorf("HX-Trigger %q, want toast-burn for the button's toast", response.Header().Get("HX-Trigger"))
	}

	// Another browser learns nothing about it.
	response = press("another-browser")
	if message := strings.TrimSpace(response.Body.String()); response.Code != http.StatusNotFound || message != "Notification not found" {
		t.Errorf("another browser: status %d and %q, want %d and %q", response.Code, message, http.StatusNotFound, "Notification not found")
	}
	if got := response.Header().Get("HX-Trigger"); got != "" {
		t.Errorf("another browser: HX-Trigger %q, want none", got)
	}
}
