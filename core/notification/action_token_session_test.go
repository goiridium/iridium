package notification

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/config"
	ircontext "github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxNotification"
	"github.com/iridiumgo/iridium/network/wrapper"
)

// A toast action's token travels in the URL, so it reaches access logs. One
// sent to an anonymous browser must not carry the session it is bound to:
// with it, the logged token alone would run the action.
func TestAnonymousNotificationActionTokenIsNotEnoughOnItsOwn(t *testing.T) {
	configureNotificationActionSigning(t)
	resetNotificationActionRegistry(t)
	const session = "2d7c4f8e-5b1a-4c3e-9f60-8a2b7d1e4c95"
	called := false
	registered := Register(NewAction("anonymous-token", func(*ctxNotification.Action[notificationActionPayload]) error {
		called = true
		return nil
	}))
	mux := http.NewServeMux()
	RegisterActionRoutes(wrapper.NewGeneralMux(mux))

	base := ircontext.NewContext(httptest.NewRequest(http.MethodGet, "/", nil), httptest.NewRecorder())
	token, err := encodeTemporaryAction(
		&ctxNotification.Action[notificationActionPayload]{Context: base, ToastID: "anonymous-toast", RecipientSessionID: session},
		Invoke(registered, notificationActionPayload{ExportID: 7}),
	)
	if err != nil {
		t.Fatalf("encode temporary action: %v", err)
	}
	payloadPart, _, _ := strings.Cut(token, ".")
	data, err := base64.RawURLEncoding.DecodeString(payloadPart)
	if err != nil {
		t.Fatalf("decode token: %v", err)
	}
	if strings.Contains(string(data), session) {
		t.Fatalf("the token carries the session it is bound to: %s", data)
	}

	post := func(cookie string) int {
		request := httptest.NewRequest(http.MethodPost, notificationActionRoute("anonymous-token")+"?token="+url.QueryEscape(token), nil)
		request.AddCookie(&http.Cookie{Name: config.Config.AnonCookieName(), Value: cookie})
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		return response.Code
	}
	var claims map[string]any
	if err := json.Unmarshal(data, &claims); err != nil {
		t.Fatalf("decode claims: %v", err)
	}
	for name, value := range claims {
		if text, ok := value.(string); ok && text != "" {
			if code := post(text); code == http.StatusOK || called {
				t.Fatalf("the token's %q value, used as the session, ran the action (%d)", name, code)
			}
		}
	}

	if code := post(session); code != http.StatusOK || !called {
		t.Fatalf("the browser the toast was sent to could not run its action (%d)", code)
	}
}
