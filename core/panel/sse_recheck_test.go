package panel

import (
	"bufio"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/network/routes"
	"github.com/goiridium/iridium/network/sse"
)

// A stream lasts as long as its tab is open. It is authorized when it opens
// and checked again every sse.RecheckInterval: once the panel's middleware no
// longer gives the same answer, the stream asks the page to reconnect and
// ends, instead of receiving the panel's broadcasts and the user's messages
// for as long as the tab stays open.

type recheckUser struct{ id uint }

func (u *recheckUser) GetID() uint                                { return u.id }
func (u *recheckUser) GetIdentifier() string                      { return "someone" }
func (u *recheckUser) GetPasswordHash() string                    { return "" }
func (u *recheckUser) GetByIdentifier(string) (user.IUser, error) { return u, nil }
func (u *recheckUser) GetByID(id uint) (user.IUser, error)        { return &recheckUser{id: id}, nil }

const testRecheckInterval = 20 * time.Millisecond

func shortenRecheck(t *testing.T) {
	t.Helper()
	previous := sse.RecheckInterval
	sse.RecheckInterval = testRecheckInterval
	t.Cleanup(func() { sse.RecheckInterval = previous })
}

// requireSession refuses a request without a session that is unexpired and
// names a user, as RequireUserAccount does.
func requireSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session, err := auth.Store.Get(r, config.Config.SessionCookieName())
		if err != nil {
			http.Redirect(w, r, "/admin/login", http.StatusFound)
			return
		}
		if _, err := user.SessionUser(session.Values, time.Now()); err != nil {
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
	shortenRecheck(t)
	var allowed atomic.Bool
	allowed.Store(true)
	srv := newSSETestPanel(t, func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !allowed.Load() {
				http.Redirect(w, r, "/admin/login", http.StatusFound)
				return
			}
			next.ServeHTTP(w, r)
		})
	})
	stream := openWatchedSSE(t, srv, nil, nil)

	// While the answer holds, the checks leave the stream alone.
	time.Sleep(10 * testRecheckInterval)
	stream.receives(t, func() { sse.GlobalBroker.Broadcast("panel-data", nil) }, "panel-data")

	allowed.Store(false)
	stream.reconnects(t, 2*time.Second)
}

func TestSSE_StreamAsksToReconnectOnceItsSessionExpires(t *testing.T) {
	shortenRecheck(t)
	previousFactory := user.UserFactory
	user.UserFactory = func() user.IUser { return &recheckUser{} }
	t.Cleanup(func() { user.UserFactory = previousFactory })
	srv := newSSETestPanel(t, requireSession, requireHeader)

	// A session that ends in a second or two.
	seal := httptest.NewRequest(http.MethodGet, "/", nil)
	recorder := httptest.NewRecorder()
	session, err := auth.Store.New(seal, config.Config.SessionCookieName())
	if err != nil {
		t.Fatal(err)
	}
	session.Values["user_id"] = uint(7)
	session.Values["expires_at"] = time.Now().Unix() + 2
	if err := session.Save(seal, recorder); err != nil {
		t.Fatal(err)
	}
	cookies := recorder.Result().Cookies()

	// One stream the panel authorizes, and one it refuses (no header) that
	// still receives its user's messages.
	authorized := openWatchedSSE(t, srv, http.Header{"X-Test-Auth": {"ok"}}, cookies)
	refused := openWatchedSSE(t, srv, nil, cookies)
	authorized.receives(t, func() { sse.GlobalBroker.Broadcast("panel-data", nil) }, "panel-data")
	refused.receives(t, func() { sse.GlobalBroker.SendToUser(7, "for-user-7", nil) }, "for-user-7")

	authorized.reconnects(t, 4*time.Second)
	refused.reconnects(t, 4*time.Second)
}

// An anonymous stream has nothing to lose: it is not checked again.
func TestSSE_AnonymousStreamIsNotCheckedAgain(t *testing.T) {
	shortenRecheck(t)
	var checks atomic.Int32
	srv := newSSETestPanel(t, func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			checks.Add(1)
			http.Redirect(w, r, "/admin/login", http.StatusFound)
		})
	})
	stream := openWatchedSSE(t, srv, nil, []*http.Cookie{{Name: config.Config.AnonCookieName(), Value: "anon-recheck"}})
	stream.receives(t, func() { sse.GlobalBroker.SendToSession("anon-recheck", "for-session", nil) }, "for-session")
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
