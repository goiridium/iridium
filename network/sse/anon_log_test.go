package sse

import (
	"bufio"
	"bytes"
	stdcontext "context"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/gorilla/sessions"
)

// The anonymous ID is where a visitor's toasts (and their action buttons)
// go: whoever has it can open a stream with it and receive them. Debug is
// the default log level, so the stream must not write it to the log.
func TestStreamDoesNotLogItsAnonymousID(t *testing.T) {
	previousOutput, previousFlags := log.Writer(), log.Flags()
	previousLogger, previousEnabled, previousLevel := logger.Log, logger.Enabled(), logger.GetLevel()
	previousStore := auth.Store
	t.Cleanup(func() {
		log.SetOutput(previousOutput)
		log.SetFlags(previousFlags)
		logger.SetLogger(previousLogger)
		logger.SetEnabled(previousEnabled)
		logger.SetLevel(previousLevel)
		auth.Store = previousStore
	})
	var out lockedBuffer
	log.SetOutput(&out)
	log.SetFlags(0)
	logger.SetLogger(&logger.StdLogger{})
	logger.SetEnabled(true)
	logger.SetLevel(config.LogLevelDebug)
	auth.Store = sessions.NewCookieStore([]byte("0123456789abcdef0123456789abcdef"))
	// The broker's goroutine logs the stream's closing after server.Close has
	// returned. Cleanups run last first, so this one waits for that line,
	// written under out's lock, before the first cleanup puts the logger back.
	t.Cleanup(func() {
		deadline := time.Now().Add(5 * time.Second)
		for !strings.Contains(out.String(), "Closing client connection") {
			if time.Now().After(deadline) {
				t.Error("the broker did not log the stream's closing")
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
	})

	const anonymousID = "5f0b3c9e-anonymous-id-for-the-log-test"
	broker := NewBroker().Start()
	server := httptest.NewServer(broker)
	t.Cleanup(server.Close)

	ctx, cancel := stdcontext.WithCancel(stdcontext.Background())
	t.Cleanup(cancel)
	request, _ := http.NewRequestWithContext(ctx, http.MethodGet, server.URL, nil)
	request.AddCookie(&http.Cookie{Name: apptest.Config().AnonCookieName(), Value: anonymousID})
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = response.Body.Close() })
	lines := make(chan string, 16)
	go func() {
		scanner := bufio.NewScanner(response.Body)
		for scanner.Scan() {
			lines <- scanner.Text()
		}
	}()

	// Once a message for the session arrives, the stream is registered.
	deadline := time.After(2 * time.Second)
	for registered := false; !registered; {
		broker.SendToSession(anonymousID, "for-session", nil)
		select {
		case line := <-lines:
			registered = strings.Contains(line, "for-session")
		case <-time.After(20 * time.Millisecond):
		case <-deadline:
			t.Fatal("the stream did not receive its session's message")
		}
	}

	if logged := out.String(); strings.Contains(logged, anonymousID) {
		t.Fatalf("the anonymous ID was logged:\n%s", logged)
	}
}

// lockedBuffer is a bytes.Buffer the broker's goroutines can log to while
// the test reads it.
type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}
