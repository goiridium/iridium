package notification_test

import (
	"bufio"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/sessions"
	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/core/notification"
	"github.com/iridiumgo/iridium/network/sse"
)

// TestNotifyDispatch_AnonSessionReceivesNotification exercises the full
// dispatch path that broke: notification.Send(ctx) -> Notify -> GlobalBroker ->
// connected client. The broker's internal routing is unit-tested in the sse
// package; this guards the integration so a Send() actually reaches a client
// listening on the same anonymous session.
func TestNotifyDispatch_AnonSessionReceivesNotification(t *testing.T) {
	// UserPtr() (called by both ServeHTTP and Notify) dereferences auth.Store,
	// which is nil unless an app has booted. Seed a cookie store so the
	// unauthenticated path returns a nil user cleanly instead of panicking.
	auth.Store = sessions.NewCookieStore([]byte("test-secret"))

	sse.NewBroker().Start()
	server := httptest.NewServer(sse.GlobalBroker)
	defer server.Close()

	const sessionID = "test-session-123"

	// Connect a client to the SSE stream, identifying via the anon-session cookie.
	connReq, _ := http.NewRequest("GET", server.URL, nil)
	connReq.AddCookie(&http.Cookie{Name: ctxkeys.AnonSessionID, Value: sessionID})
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
	sendReq.AddCookie(&http.Cookie{Name: ctxkeys.AnonSessionID, Value: sessionID})
	ctx := context.NewContext(sendReq, httptest.NewRecorder())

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
	ctx := context.NewContext(sendReq, httptest.NewRecorder())

	// Must return cleanly rather than panic on a nil broker.
	notification.New("x").Send(&ctx)
	notification.New("x").SendAll()
}

func TestNotifyDispatch_SendAllReachesEveryConnectedSession(t *testing.T) {
	auth.Store = sessions.NewCookieStore([]byte("test-secret"))

	sse.NewBroker().Start()
	server := httptest.NewServer(sse.GlobalBroker)
	defer server.Close()

	connect := func(sessionID string) (<-chan string, func()) {
		t.Helper()
		req, _ := http.NewRequest(http.MethodGet, server.URL, nil)
		req.AddCookie(&http.Cookie{Name: ctxkeys.AnonSessionID, Value: sessionID})
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("connect SSE client: %v", err)
		}
		received := make(chan string, 1)
		go func() {
			scanner := bufio.NewScanner(resp.Body)
			for scanner.Scan() {
				line := scanner.Text()
				if strings.HasPrefix(line, "data: ") {
					received <- strings.TrimPrefix(line, "data: ")
					return
				}
			}
		}()
		return received, func() { _ = resp.Body.Close() }
	}

	first, closeFirst := connect("broadcast-session-1")
	defer closeFirst()
	second, closeSecond := connect("broadcast-session-2")
	defer closeSecond()
	time.Sleep(150 * time.Millisecond)

	notification.New("Broadcast notice").SendAll()
	for i, received := range []<-chan string{first, second} {
		select {
		case data := <-received:
			if !strings.Contains(data, "Broadcast notice") {
				t.Errorf("client %d received unexpected frame: %q", i+1, data)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("client %d did not receive the broadcast", i+1)
		}
	}
}
