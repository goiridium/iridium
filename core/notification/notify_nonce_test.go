package notification

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/context/ctxnotification"
	"github.com/goiridium/iridium/internal/apptest"
)

func withCSPMode(t *testing.T, on bool) {
	t.Helper()
	cfg := apptest.Config()
	previous := cfg.CSPMode
	cfg.CSPMode = on
	t.Cleanup(func() { cfg.CSPMode = previous })
}

func buttonNonce(t *testing.T, html string) string {
	t.Helper()
	document, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		t.Fatalf("parse toast: %v", err)
	}
	button := document.Find("button[hx-post]")
	if button.Length() != 1 {
		t.Fatalf("expected one action button, got %s", html)
	}
	return button.AttrOr("hx-nonce", "")
}

// The browser trusts the elements carrying the toast's nonce, so every toast
// needs one nobody has seen: not the sender's page's, and not another toast's.
func TestToastCarriesItsOwnNonceInCSPMode(t *testing.T) {
	configureNotificationActionSigning(t)
	resetNotificationActionRegistry(t)
	withCSPMode(t, true)
	registered := Register(NewAction("nonce-action", func(*ctxnotification.Action[struct{}]) error { return nil }))
	toast := New("Ready").Actions(Invoke(registered))

	request := authenticatedActionRequest(http.MethodGet, "/", notificationActionUser{id: "9"})
	request = request.WithContext(context.WithValue(request.Context(), ctxkeys.NonceKey, "sender-nonce"))
	sender := ctxbase.NewContext(request, httptest.NewRecorder())
	recipient := newRecipientNotificationContext(request.Context(), notificationActionUser{id: "10"})

	seen := map[string]bool{"": true, "sender-nonce": true}
	for name, ctx := range map[string]ctxbase.CustomContext{"sender": &sender, "recipient": &recipient} {
		for range 2 {
			cmd := GenerateNotifyCmdWithContext(ctx, toast)
			if seen[cmd.Nonce] {
				t.Errorf("%s: the toast's nonce %q is empty or was used before", name, cmd.Nonce)
			}
			seen[cmd.Nonce] = true
			if got := buttonNonce(t, cmd.HTML); got != cmd.Nonce {
				t.Errorf("%s: the button carries nonce %q, the payload %q", name, got, cmd.Nonce)
			}
		}
	}
}

func TestToastHasNoNonceOutsideCSPMode(t *testing.T) {
	configureNotificationActionSigning(t)
	resetNotificationActionRegistry(t)
	withCSPMode(t, false)
	registered := Register(NewAction("plain-action", func(*ctxnotification.Action[struct{}]) error { return nil }))

	request := authenticatedActionRequest(http.MethodGet, "/", notificationActionUser{id: "9"})
	ctx := ctxbase.NewContext(request, httptest.NewRecorder())
	cmd := GenerateNotifyCmdWithContext(&ctx, New("Ready").Actions(Invoke(registered)))
	if cmd.Nonce != "" {
		t.Errorf("expected no nonce, got %q", cmd.Nonce)
	}
	if got := buttonNonce(t, cmd.HTML); got != "" {
		t.Errorf("expected a button without a nonce, got %q", got)
	}
}
