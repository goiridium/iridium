package notification_test

import (
	"bufio"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/network/sse"
)

type notifyDispatchUser struct{ id string }

func (u notifyDispatchUser) GetID() string { return u.id }

// TestNotifyDispatch_AnonSessionReceivesNotification exercises the full
// dispatch path that broke: notification.Send(ctx) -> Notify -> the broker of
// ctx's request -> connected client. The broker's internal routing is unit-tested in the sse
// package; this guards the integration so a Send() actually reaches a client
// listening on the same anonymous session.
func TestNotifyDispatch_AnonSessionReceivesNotification(t *testing.T) {
	broker := sse.NewBroker().Start()
	defer broker.Close()
	server := httptest.NewServer(broker)
	defer server.Close()

	const sessionID = "test-session-123"

	// Connect a client to the SSE stream, identifying via the anon-session cookie.
	connReq, _ := http.NewRequest("GET", server.URL, nil)
	connReq.AddCookie(&http.Cookie{Name: apptest.Config().AnonCookieName(), Value: sessionID})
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
	sendReq, _ := http.NewRequestWithContext(sse.NewContext(context.Background(), broker), "POST", "/", nil)
	sendReq.AddCookie(&http.Cookie{Name: apptest.Config().AnonCookieName(), Value: sessionID})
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

// TestNotifyDispatch_NilBrokerIsNoop ensures Send() is safe (no panic) when the
// context carries no broker - notifications are fire-and-forget and must
// never take down the request handler that triggered them.
func TestNotifyDispatch_NilBrokerIsNoop(t *testing.T) {
	sendReq, _ := http.NewRequest("POST", "/", nil)
	ctx := ctxbase.NewContext(sendReq, httptest.NewRecorder())

	// Must return cleanly rather than panic on a nil broker.
	notification.New("x").Send(&ctx)
	notification.New("x").SendTo(context.Background(), notifyDispatchUser{id: "1"})
}

// A user lookup can hand back a typed nil ((*User)(nil) in an IUser), which
// `recipient == nil` doesn't catch; reading its ID panicked in the caller.
func TestNotifyDispatchSendToSkipsTypedNilRecipients(t *testing.T) {
	broker := sse.NewBroker()

	var missing *notifyDispatchUser
	notification.New("Targeted notice").SendTo(sse.NewContext(context.Background(), broker), missing, notifyDispatchUser{id: "13"})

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

	first := notifyDispatchUser{id: "11"}
	second := notifyDispatchUser{id: "12"}
	notification.New("Targeted notice").SendTo(sse.NewContext(context.Background(), broker), first, second, first, nil, notifyDispatchUser{})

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
