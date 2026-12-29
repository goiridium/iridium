package sse

import (
	"bufio"
	stdcontext "context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/internal/testauth"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/context/ctxkeys"
)

// setUpStreamLimitTest starts a broker, under a config with the given limits
// (config.Streams: negative is no limit).
func setUpStreamLimitTest(t *testing.T, maxStreams, perClient int, lifetime time.Duration) *Broker {
	t.Helper()
	previousConfig := apptest.Config()
	t.Cleanup(func() { apptest.SetConfig(previousConfig) })
	apptest.SetConfig(config.New())
	apptest.Keyed(apptest.Config())
	apptest.Config().Streams = config.Streams{Max: maxStreams, PerClient: perClient, AnonymousLifetime: lifetime}
	testauth.UseProvider(t, testauth.Anyone(func(id string) user.IUser { return &streamTestUser{id: id} }))
	broker := NewBroker().NoAuth().Start()
	t.Cleanup(broker.Close)
	return broker
}

// openAnonymousStream opens a stream for anonymousID through server. The
// stream stays open until close is called or the test ends.
func openAnonymousStream(t *testing.T, server *httptest.Server, anonymousID string) (response *http.Response, close func()) {
	t.Helper()
	ctx, cancel := stdcontext.WithCancel(stdcontext.Background())
	request, _ := http.NewRequestWithContext(ctx, http.MethodGet, server.URL, nil)
	request.AddCookie(&http.Cookie{Name: apptest.Config().AnonCookieName(), Value: anonymousID})
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	var once sync.Once
	close = func() {
		once.Do(func() {
			cancel()
			_ = response.Body.Close()
		})
	}
	t.Cleanup(close)
	return response, close
}

func waitForOpenStreams(t *testing.T, broker *Broker, want int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for {
		broker.streams.mu.Lock()
		total := broker.streams.total
		broker.streams.mu.Unlock()
		if total == want {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("%d streams open, want %d", total, want)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// Streams had no cap: each open stream holds a goroutine and a place in the
// broker for as long as its client keeps it open, so one client (or many) could
// open them without bound. A browser now has Streams.PerClient at most and
// the app Streams.Max; past either, a new stream is refused with 503.
func TestStreamsAreCapped(t *testing.T) {
	t.Run("per client", func(t *testing.T) {
		broker := setUpStreamLimitTest(t, -1, 2, -1)
		server := httptest.NewServer(broker)
		t.Cleanup(server.Close)

		for range 2 {
			if response, _ := openAnonymousStream(t, server, "browser-a"); response.StatusCode != http.StatusOK {
				t.Fatalf("a stream within the limit: status %d", response.StatusCode)
			}
		}
		refused, _ := openAnonymousStream(t, server, "browser-a")
		if refused.StatusCode != http.StatusServiceUnavailable || refused.Header.Get("Retry-After") == "" {
			t.Fatalf("a third stream of one browser: status %d, Retry-After %q; want 503 with Retry-After", refused.StatusCode, refused.Header.Get("Retry-After"))
		}
		if response, _ := openAnonymousStream(t, server, "browser-b"); response.StatusCode != http.StatusOK {
			t.Fatalf("another browser's stream: status %d, want 200", response.StatusCode)
		}
	})

	t.Run("in all", func(t *testing.T) {
		broker := setUpStreamLimitTest(t, 2, -1, -1)
		server := httptest.NewServer(broker)
		t.Cleanup(server.Close)

		_, closeFirst := openAnonymousStream(t, server, "browser-a")
		openAnonymousStream(t, server, "browser-b")
		if refused, _ := openAnonymousStream(t, server, "browser-c"); refused.StatusCode != http.StatusServiceUnavailable {
			t.Fatalf("a stream past Streams.Max: status %d, want 503", refused.StatusCode)
		}
		closeFirst()
		waitForOpenStreams(t, broker, 1)
		if response, _ := openAnonymousStream(t, server, "browser-c"); response.StatusCode != http.StatusOK {
			t.Fatalf("a stream once another closed: status %d, want 200", response.StatusCode)
		}
	})
}

// The stream limits were package variables, one set for every app in the
// process. They are the config's Streams now, read from the request: each
// app holds its streams to its own limits.
func TestEachAppHoldsItsStreamsToItsOwnLimits(t *testing.T) {
	serve := func(perClient int) *httptest.Server {
		cfg := apptest.Keyed(config.New())
		cfg.Streams.PerClient = perClient
		broker := NewBroker().NoAuth().Start()
		t.Cleanup(broker.Close)
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			broker.ServeHTTP(w, r.WithContext(config.NewContext(r.Context(), cfg)))
		}))
		t.Cleanup(server.Close)
		return server
	}
	strict, roomy := serve(1), serve(3)

	for range 3 {
		if response, _ := openAnonymousStream(t, roomy, "browser-a"); response.StatusCode != http.StatusOK {
			t.Fatalf("a stream within the roomy app's limit: status %d, want 200", response.StatusCode)
		}
	}
	if response, _ := openAnonymousStream(t, strict, "browser-a"); response.StatusCode != http.StatusOK {
		t.Fatalf("the strict app's first stream: status %d, want 200", response.StatusCode)
	}
	if refused, _ := openAnonymousStream(t, strict, "browser-a"); refused.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("a second stream in the strict app: status %d, want 503", refused.StatusCode)
	}
}

// streamRecorder is a ResponseWriter a stream can write to while the test
// reads it.
type streamRecorder struct {
	mu     sync.Mutex
	header http.Header
	body   strings.Builder
}

func (w *streamRecorder) Header() http.Header { return w.header }
func (w *streamRecorder) WriteHeader(int)     {}
func (w *streamRecorder) Flush()              {}
func (w *streamRecorder) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.body.Write(p)
}

// An anonymous stream lasted as long as its client kept it open. It ends
// after Streams.AnonymousLifetime with ReconnectEvent, so an open page opens a
// new one; a signed-in user's stream, authorized again every Streams.Recheck,
// stays open.
func TestAnAnonymousStreamEndsAfterItsLifetime(t *testing.T) {
	broker := setUpStreamLimitTest(t, -1, -1, 100*time.Millisecond)
	server := httptest.NewServer(broker)
	t.Cleanup(server.Close)

	response, _ := openAnonymousStream(t, server, "browser-a")
	ended := make(chan string, 1)
	go func() {
		var body strings.Builder
		scanner := bufio.NewScanner(response.Body)
		for scanner.Scan() {
			body.WriteString(scanner.Text() + "\n")
		}
		ended <- body.String()
	}()
	select {
	case body := <-ended:
		if !strings.Contains(body, ReconnectEvent) {
			t.Fatalf("the anonymous stream ended without asking the page to reconnect: %q", body)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the anonymous stream outlived Streams.AnonymousLifetime")
	}

	ctx, cancel := stdcontext.WithCancel(stdcontext.WithValue(stdcontext.Background(), ctxkeys.User, user.IUser(&streamTestUser{id: "7"})))
	request := httptest.NewRequest(http.MethodGet, "/events", nil).WithContext(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		broker.ServeHTTP(&streamRecorder{header: http.Header{}}, request)
	}()
	select {
	case <-done:
		cancel()
		t.Fatal("a signed-in user's stream ended at the anonymous lifetime")
	case <-time.After(400 * time.Millisecond):
	}
	cancel()
	<-done
}

// A stream that is sent ReconnectEvent ends, whatever its client does with
// the message. Other browsers' streams stay open.
func TestAReconnectEndsTheStreamsItIsSentTo(t *testing.T) {
	broker := setUpStreamLimitTest(t, -1, -1, -1)
	server := httptest.NewServer(broker)
	t.Cleanup(server.Close)

	var streams [3]*http.Response
	for i, browser := range []string{"leaving", "leaving", "staying"} {
		streams[i], _ = openAnonymousStream(t, server, browser)
	}
	var bodies [3]atomic.Value
	for i, stream := range streams {
		go func() {
			var body strings.Builder
			for scanner := bufio.NewScanner(stream.Body); scanner.Scan(); bodies[i].Store(body.String()) {
				body.WriteString(scanner.Text() + "\n")
			}
		}()
	}
	got := func(i int) string { body, _ := bodies[i].Load().(string); return body }
	// sent sends event until the streams answer as they should: a stream
	// joins the broker just after its response begins.
	sent := func(browser, event string, answered func() bool) {
		t.Helper()
		for deadline := time.Now().Add(2 * time.Second); !answered(); time.Sleep(10 * time.Millisecond) {
			if time.Now().After(deadline) {
				t.Fatalf("%s sent to %q: the streams received %q, %q and %q", event, browser, got(0), got(1), got(2))
			}
			broker.SendToSession(browser, event, nil)
		}
	}

	sent("staying", "for-staying", func() bool { return strings.Contains(got(2), "for-staying") })
	sent("leaving", "for-leaving", func() bool {
		return strings.Contains(got(0), "for-leaving") && strings.Contains(got(1), "for-leaving")
	})
	asked := func(i int) bool { return strings.HasSuffix(strings.TrimSpace(got(i)), "data: "+reconnectMessage) }
	sent("leaving", ReconnectEvent, func() bool { return asked(0) && asked(1) })
	waitForOpenStreams(t, broker, 1)
	sent("staying", "still-open", func() bool { return strings.Contains(got(2), "still-open") })
}
