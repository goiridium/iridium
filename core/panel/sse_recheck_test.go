package panel

import (
	"bufio"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/guard"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/internal/testauth"
	"github.com/goiridium/iridium/network/routes"
	"github.com/goiridium/iridium/network/sse"
)

// A stream lasts as long as its tab is open. It is authorized when it opens
// and checked again every Streams.Recheck: once the panel's middleware no
// longer gives the same answer, the stream asks the page to reconnect and
// ends, instead of receiving the panel's broadcasts and the user's messages
// for as long as the tab stays open.

type recheckUser struct{ id string }

func (u *recheckUser) GetID() string { return u.id }

const testRecheckInterval = 20 * time.Millisecond

// shortenRecheck has the panel's streams checked again every
// testRecheckInterval. It changes the config newSSETestPanel gives the test,
// so it comes after it.
func shortenRecheck(t *testing.T) {
	t.Helper()
	apptest.Config().Streams.Recheck = testRecheckInterval
}

// requireSession refuses a request whose user the app's guard doesn't name,
// as RequireUserAccount does.
func requireSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if u, err := guard.Resolve(apptest.Config().Guard, r); err != nil || u == nil {
			http.Redirect(w, r, "/admin/login", http.StatusFound)
			return
		}
		next.ServeHTTP(w, r)
	})
}

type watchedStream struct {
	data  chan string
	ended chan struct{}
}

func openWatchedSSE(t *testing.T, srv *httptest.Server, header http.Header, cookies []*http.Cookie) *watchedStream {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, srv.URL+"/admin"+routes.SSERoute, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Accept", "text/event-stream")
	for name, values := range header {
		req.Header[name] = values
	}
	for _, cookie := range cookies {
		req.AddCookie(cookie)
	}
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = resp.Body.Close() })
	stream := &watchedStream{data: make(chan string, 16), ended: make(chan struct{})}
	reader := bufio.NewReader(resp.Body)
	go func() {
		defer close(stream.ended)
		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				return
			}
			if strings.HasPrefix(line, "data: ") {
				stream.data <- strings.TrimSpace(strings.TrimPrefix(line, "data: "))
			}
		}
	}()
	time.Sleep(20 * time.Millisecond) // let the broker register the client
	return stream
}

// receives keeps sending until the stream gets the event: a stream registers
// with the broker after its first flush.
func (s *watchedStream) receives(t *testing.T, send func(), event string) {
	t.Helper()
	deadline := time.After(2 * time.Second)
	for {
		send()
		select {
		case line := <-s.data:
			if strings.Contains(line, event) {
				return
			}
		case <-time.After(20 * time.Millisecond):
		case <-deadline:
			t.Fatalf("the stream did not receive %q", event)
		}
	}
}

// reconnects waits for the stream's last message, ReconnectEvent, and its end.
func (s *watchedStream) reconnects(t *testing.T, within time.Duration) {
	t.Helper()
	deadline := time.After(within)
	for {
		select {
		case line := <-s.data:
			if strings.Contains(line, sse.ReconnectEvent) {
				select {
				case <-s.ended:
					return
				case <-time.After(time.Second):
					t.Fatal("the stream asked the page to reconnect but stayed open")
				}
			}
		case <-s.ended:
			// The reader queues every line it read before it reports the
			// end, so the reconnect message may still be waiting: a stream
			// checked after it has already ended has both ready at once.
			for {
				select {
				case line := <-s.data:
					if strings.Contains(line, sse.ReconnectEvent) {
						return
					}
				default:
					t.Fatal("the stream ended without asking the page to reconnect")
				}
			}
		case <-deadline:
			t.Fatal("the stream stayed open after its authorization changed")
		}
	}
}

func TestSSE_StreamAsksToReconnectOnceItsAccessIsRevoked(t *testing.T) {
	var allowed atomic.Bool
	allowed.Store(true)
	srv, broker := newSSETestPanel(t, func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !allowed.Load() {
				http.Redirect(w, r, "/admin/login", http.StatusFound)
				return
			}
			next.ServeHTTP(w, r)
		})
	})
	shortenRecheck(t)
	stream := openWatchedSSE(t, srv, nil, nil)

	// While the answer holds, the checks leave the stream alone.
	time.Sleep(10 * testRecheckInterval)
	stream.receives(t, func() { broker.Broadcast("panel-data", nil) }, "panel-data")

	allowed.Store(false)
	stream.reconnects(t, 2*time.Second)
}

func TestSSE_StreamAsksToReconnectOnceItsSessionExpires(t *testing.T) {
	srv, broker := newSSETestPanel(t, requireSession, requireHeader)
	shortenRecheck(t)
	testauth.UseProvider(t, testauth.Anyone(func(id string) user.IUser { return &recheckUser{id: id} }))

	// A session that ends in a second or two.
	cookies := []*http.Cookie{testauth.Cookie(t, map[any]any{"user_id": "7", "expires_at": time.Now().Unix() + 2})}

	// One stream the panel authorizes, and one it refuses (no header) that
	// still receives its user's messages.
	authorized := openWatchedSSE(t, srv, http.Header{"X-Test-Auth": {"ok"}}, cookies)
	refused := openWatchedSSE(t, srv, nil, cookies)
	authorized.receives(t, func() { broker.Broadcast("panel-data", nil) }, "panel-data")
	refused.receives(t, func() { broker.SendToUser("7", "for-user-7", nil) }, "for-user-7")

	authorized.reconnects(t, 4*time.Second)
	refused.reconnects(t, 4*time.Second)
}

// storedUsers finds every user, unless the database they are in is away.
type storedUsers struct{ away atomic.Bool }

func (s *storedUsers) FindByID(_ context.Context, id string) (user.IUser, error) {
	if s.away.Load() {
		return nil, errors.New("the database is away")
	}
	return &recheckUser{id: id}, nil
}

func (s *storedUsers) FindByIdentifier(context.Context, string) (user.IUser, error) { return nil, nil }

// requireStoredUser answers as middleware.RequireUserAccount does, which a test
// of this package can't import.
func requireStoredUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch found, err := guard.Resolve(config.From(r.Context()).Guard, r); {
		case err != nil:
			w.WriteHeader(http.StatusInternalServerError)
		case found == nil:
			http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
		default:
			next.ServeHTTP(w, r)
		}
	})
}

// With the database away for a moment, a stream that was opened or checked just
// then was taken for a guest's. Its page got none of the panel's updates for the
// next half hour, and nothing on it said so.
func TestSSE_AStreamWaitsUntilItsUserCanBeLookedUp(t *testing.T) {
	srv, broker := newSSETestPanel(t, requireStoredUser)
	shortenRecheck(t)
	users := &storedUsers{}
	testauth.UseProvider(t, users)
	cookies := []*http.Cookie{testauth.SessionCookie(t, &recheckUser{id: "7"})}
	update := func() { broker.Broadcast("panel-data", nil) }

	stream := openWatchedSSE(t, srv, nil, cookies)
	stream.receives(t, update, "panel-data")
	users.away.Store(true)
	stream.reconnects(t, 2*time.Second)

	req, err := http.NewRequest(http.MethodGet, srv.URL+"/admin"+routes.SSERoute, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.AddCookie(cookies[0])
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("a stream opened while the database is away: status %d, want 503, which its page tries again after", resp.StatusCode)
	}

	users.away.Store(false)
	openWatchedSSE(t, srv, nil, cookies).receives(t, update, "panel-data")
}

// An anonymous stream has nothing to lose: it is not checked again.
func TestSSE_AnonymousStreamIsNotCheckedAgain(t *testing.T) {
	var checks atomic.Int32
	srv, broker := newSSETestPanel(t, func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			checks.Add(1)
			http.Redirect(w, r, "/admin/login", http.StatusFound)
		})
	})
	shortenRecheck(t)
	stream := openWatchedSSE(t, srv, nil, []*http.Cookie{{Name: apptest.Config().AnonCookieName(), Value: "anon-recheck"}})
	stream.receives(t, func() { broker.SendToSession("anon-recheck", "for-session", nil) }, "for-session")
	before := checks.Load()
	time.Sleep(10 * testRecheckInterval)
	if after := checks.Load(); after != before {
		t.Fatalf("an anonymous stream was checked again %d times", after-before)
	}
	select {
	case <-stream.ended:
		t.Fatal("the anonymous stream ended")
	default:
	}
}
