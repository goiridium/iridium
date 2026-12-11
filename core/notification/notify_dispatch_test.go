package notification_test

import (
	"bufio"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/network/sse"
	"github.com/gorilla/sessions"
)

type notifyDispatchUser struct{ id string }

func (u notifyDispatchUser) GetID() string                              { return u.id }
func (u notifyDispatchUser) GetIdentifier() string                      { return "test" }
func (u notifyDispatchUser) GetPasswordHash() string                    { return "" }
func (u notifyDispatchUser) GetByID(string) (user.IUser, error)         { return u, nil }
func (u notifyDispatchUser) GetByIdentifier(string) (user.IUser, error) { return u, nil }

// TestNotifyDispatch_AnonSessionReceivesNotification exercises the full
// dispatch path that broke: notification.Send(ctx) -> Notify -> GlobalBroker ->
// connected client. The broker's internal routing is unit-tested in the sse
// package; this guards the integration so a Send() actually reaches a client
// listening on the same anonymous session.
func TestNotifyDispatch_AnonSessionReceivesNotification(t *testing.T) {
	// User() (called by both ServeHTTP and Send) dereferences auth.Store,
	// which is nil unless an app has booted. Seed a cookie store so the
	// unauthenticated path returns a nil user cleanly instead of panicking.
	auth.Store = sessions.NewCookieStore([]byte("test-secret"))

	sse.NewBroker().Start()
	server := httptest.NewServer(sse.GlobalBroker)
	defer server.Close()

	const sessionID = "test-session-123"

	// Connect a client to the SSE stream, identifying via the anon-session cookie.
	connReq, _ := http.NewRequest("GET", server.URL, nil)
	connReq.AddCookie(&http.Cookie{Name: config.Config.AnonCookieName(), Value: sessionID})
	resp, err := http.DefaultClient.Do(connReq)
	if err != nil {
		t.Fatalf("failed to connect SSE client: %v", err)
	}
	defer resp.Body.Close()

	received := make(chan string, 4)
	go func() {
		scanner := bufio.NewScanner(resp.Body)
		for scanner.Scan() {
			line := scanner.Text()
			// SSE comments (": ...") are heartbeats/handshake - we only want data frames.
			if strings.HasPrefix(line, "data: ") {
				received <- strings.TrimPrefix(line, "data: ")
			}
		}
	}()

	// Allow the broker loop to register the new client before we dispatch.
	time.Sleep(150 * time.Millisecond)

	// Build a request-scoped context that resolves to the SAME anon session and
	// no authenticated user, so Notify routes via SendToSession.
	sendReq, _ := http.NewRequest("POST", "/", nil)
	sendReq.AddCookie(&http.Cookie{Name: config.Config.AnonCookieName(), Value: sessionID})
	ctx := ctxbase.NewContext(sendReq, httptest.NewRecorder())

	notification.New("Hello").Description("World").Send(&ctx)

	select {
	case data := <-received:
		if !strings.Contains(data, "notify") {
			t.Errorf("expected a notify frame, got: %q", data)
		}
		if !strings.Contains(data, "Hello") {
			t.Errorf("expected rendered notification HTML to contain the title, got: %q", data)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for the notification to arrive over SSE")
	}
}

// TestNotifyDispatch_NilBrokerIsNoop ensures Send() is safe (no panic) when no
// broker has been started - notifications are fire-and-forget and must never
// take down the request handler that triggered them.
func TestNotifyDispatch_NilBrokerIsNoop(t *testing.T) {
	auth.Store = sessions.NewCookieStore([]byte("test-secret"))
	sse.GlobalBroker = nil

	sendReq, _ := http.NewRequest("POST", "/", nil)
	ctx := ctxbase.NewContext(sendReq, httptest.NewRecorder())

	// Must return cleanly rather than panic on a nil broker.
	notification.New("x").Send(&ctx)
	notification.New("x").SendTo(notifyDispatchUser{id: "1"})
}

// A user lookup can hand back a typed nil ((*User)(nil) in an IUser), which
// `recipient == nil` doesn't catch; reading its ID panicked in the caller.
func TestNotifyDispatchSendToSkipsTypedNilRecipients(t *testing.T) {
	broker := sse.NewBroker()
	t.Cleanup(func() { sse.GlobalBroker = nil })

	var missing *notifyDispatchUser
	notification.New("Targeted notice").SendTo(missing, notifyDispatchUser{id: "13"})

	message := <-broker.Notifier
	if message.TargetUserID == nil || *message.TargetUserID != "13" {
		t.Fatalf("expected the notification for user 13, got %+v", message)
	}
	select {
	case message := <-broker.Notifier:
		t.Fatalf("unexpected second notification: %+v", message)
	default:
	}
}

func TestNotifyDispatchSendToTargetsEachDistinctRecipient(t *testing.T) {
	broker := sse.NewBroker()
	t.Cleanup(func() { sse.GlobalBroker = nil })

	first := notifyDispatchUser{id: "11"}
	second := notifyDispatchUser{id: "12"}
	notification.New("Targeted notice").SendTo(first, second, first, nil, notifyDispatchUser{})

	seen := make(map[string]bool)
	for range 2 {
		message := <-broker.Notifier
		if message.TargetUserID == nil {
			t.Fatal("expected notification to target a user")
		}
		seen[*message.TargetUserID] = true
		if !strings.Contains(message.Content, "Targeted notice") {
			t.Fatalf("targeted notification did not contain its title: %s", message.Content)
		}
	}
	if !seen[first.id] || !seen[second.id] {
		t.Fatalf("expected one notification per distinct recipient, got %+v", seen)
	}
	select {
	case message := <-broker.Notifier:
		t.Fatalf("duplicate or invalid recipient received a notification: %+v", message)
	default:
	}
}
