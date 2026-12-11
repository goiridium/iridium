package panel

import (
	"bufio"
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/network/routes"
	"github.com/goiridium/iridium/network/sse"
	"github.com/gorilla/sessions"
)

// requireHeader stands in for a panel auth middleware: requests without the
// header are redirected away instead of reaching the handler.
func requireHeader(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Test-Auth") != "ok" {
			http.Redirect(w, r, "/admin/login", http.StatusFound)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// openSSE connects to the panel's SSE route and returns a line reader once the
// connection has been registered with the broker. The returned channel yields
// each "data:" payload.
func openSSE(t *testing.T, srv *httptest.Server, authorized bool, sessionID string) <-chan string {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, srv.URL+"/admin"+routes.SSERoute, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Accept", "text/event-stream")
	if authorized {
		req.Header.Set("X-Test-Auth", "ok")
	}
	req.AddCookie(&http.Cookie{Name: apptest.Config().AnonCookieName(), Value: sessionID})

	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = resp.Body.Close() })
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 from SSE route, got %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Fatalf("expected text/event-stream, got %q", ct)
	}

	reader := bufio.NewReader(resp.Body)
	line, err := reader.ReadString('\n')
	if err != nil || !strings.HasPrefix(line, ": connection established") {
		t.Fatalf("expected connection preamble, got %q (%v)", line, err)
	}

	data := make(chan string, 8)
	go func() {
		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				return
			}
			if strings.HasPrefix(line, "data: ") {
				data <- strings.TrimSpace(strings.TrimPrefix(line, "data: "))
			}
		}
	}()
	time.Sleep(20 * time.Millisecond) // let the broker register the client
	return data
}

// nextData returns the next "data:" payload, or "" if none arrives in time.
func nextData(data <-chan string) string {
	select {
	case line := <-data:
		return line
	case <-time.After(200 * time.Millisecond):
		return ""
	}
}

// newSSETestPanel returns an /admin panel with SSE registered on a fresh
// broker and a cookie store for resolving the (absent) session user.
func newSSETestPanel(t *testing.T, authMiddleware ...func(http.Handler) http.Handler) *httptest.Server {
	t.Helper()
	previousStore, previousBroker := auth.Store, sse.GlobalBroker
	auth.Store = sessions.NewCookieStore(bytes.Repeat([]byte{0x33}, 32), bytes.Repeat([]byte{0x44}, 32))
	sse.GlobalBroker = nil
	t.Cleanup(func() { auth.Store, sse.GlobalBroker = previousStore, previousBroker })

	p := &Panel{baseMux: http.NewServeMux(), path: "/admin", authMiddleware: authMiddleware}
	p.registerSSE()

	srv := httptest.NewServer(p.baseMux)
	t.Cleanup(srv.Close)
	return srv
}

func TestSSE_BroadcastsRequirePanelAuth(t *testing.T) {
	srv := newSSETestPanel(t, requireHeader)

	anon := openSSE(t, srv, false, "anon-1")
	authed := openSSE(t, srv, true, "authed-1")

	sse.GlobalBroker.Broadcast("secret-broadcast", nil)
	if got := nextData(authed); !strings.Contains(got, "secret-broadcast") {
		t.Errorf("authorized client should receive broadcasts, got %q", got)
	}
	if got := nextData(anon); got != "" {
		t.Errorf("anonymous client must not receive broadcasts, got %q", got)
	}

	sse.GlobalBroker.SendToSession("anon-1", "notify", nil)
	if got := nextData(anon); !strings.Contains(got, "notify") {
		t.Errorf("anonymous client should still receive its session events, got %q", got)
	}
}

func TestSSE_PanelWithoutAuthMiddlewareBroadcastsToEveryone(t *testing.T) {
	srv := newSSETestPanel(t)

	public := openSSE(t, srv, false, "public-1")
	sse.GlobalBroker.Broadcast("public-broadcast", nil)
	if got := nextData(public); !strings.Contains(got, "public-broadcast") {
		t.Errorf("public panel clients should receive broadcasts, got %q", got)
	}
}
