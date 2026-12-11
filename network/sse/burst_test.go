package sse

import (
	stdcontext "context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/internal/testauth"

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/gorilla/sessions"
)

// stalledWriter is a stream whose first event write blocks until released,
// like a client that reads slowly while a burst of events arrives.
type stalledWriter struct {
	header   http.Header
	mu       sync.Mutex
	body     strings.Builder
	stalled  chan struct{}
	release  chan struct{}
	stallOne sync.Once
}

func newStalledWriter() *stalledWriter {
	return &stalledWriter{header: http.Header{}, stalled: make(chan struct{}), release: make(chan struct{})}
}

func (w *stalledWriter) Header() http.Header { return w.header }
func (w *stalledWriter) WriteHeader(int)     {}
func (w *stalledWriter) Flush()              {}
func (w *stalledWriter) Write(p []byte) (int, error) {
	if strings.HasPrefix(string(p), "data: ") {
		w.stallOne.Do(func() {
			close(w.stalled)
			<-w.release
		})
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.body.Write(p)
}

func (w *stalledWriter) String() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.body.String()
}

// A burst of refreshes for one table filled the stream's 20-message buffer,
// and the events after it (here a toast) were dropped. Refreshes now
// coalesce: the stream gets the table's refresh once and every other event.
func TestAStreamKeepsEveryEventThroughABurstOfRefreshes(t *testing.T) {
	previousConfig, previousStore := apptest.Config(), auth.Store
	t.Cleanup(func() { apptest.SetConfig(previousConfig); auth.Store = previousStore })
	apptest.SetConfig(config.New())
	auth.Store = sessions.NewCookieStore([]byte("0123456789abcdef0123456789abcdef"), []byte("fedcba9876543210fedcba9876543210"))
	testauth.UseProvider(t, testauth.Anyone(func(id string) user.IUser { return &streamTestUser{id: id} }))

	broker := NewBroker().NoAuth().Start()
	writer := newStalledWriter()
	ctx, cancel := stdcontext.WithCancel(stdcontext.Background())
	request := httptest.NewRequest(http.MethodGet, "/events", nil).WithContext(ctx)
	done := make(chan struct{})
	go func() {
		broker.ServeHTTP(writer, request)
		close(done)
	}()
	t.Cleanup(func() {
		cancel()
		<-done
	})

	// Wait until the stream is registered and stuck writing its first event.
	for stalled := false; !stalled; {
		broker.Broadcast("sync-first", nil)
		select {
		case <-writer.stalled:
			stalled = true
		case <-time.After(20 * time.Millisecond):
		}
	}
	// Paced so the broker keeps up and the burst lands in the stream's own
	// buffer rather than the broker's queue.
	for range 40 {
		broker.Broadcast("sync-cities", nil)
		time.Sleep(time.Millisecond)
	}
	broker.Broadcast("notify", map[string]string{"html": "Saved"})
	time.Sleep(100 * time.Millisecond) // let the broker loop deliver the burst
	close(writer.release)

	deadline := time.After(2 * time.Second)
	for !strings.Contains(writer.String(), `"type":"notify"`) {
		select {
		case <-deadline:
			t.Fatalf("the toast after the burst never reached the stream:\n%s", writer.String())
		case <-time.After(10 * time.Millisecond):
		}
	}
	if got := strings.Count(writer.String(), `"type":"sync-cities"`); got != 1 {
		t.Errorf("the table's refresh was sent %d times, want once", got)
	}
}
