package iridium

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/network/sse"
	"github.com/gorilla/sessions"
)

func useServeListenerConfig(t *testing.T) *config.IridiumConfig {
	t.Helper()
	previousConfig, previousStore, previousBroker := config.Config, auth.Store, sse.GlobalBroker
	t.Cleanup(func() { config.Config, auth.Store, sse.GlobalBroker = previousConfig, previousStore, previousBroker })
	auth.Store = sessions.NewCookieStore(bytes.Repeat([]byte{0x33}, 32), bytes.Repeat([]byte{0x44}, 32))

	cfg := config.NewIridiumConfig()
	cfg.ShowStartupBanner = false
	cfg.EnableInternalLogging = false
	config.Config = cfg
	return cfg
}

// A program that embeds Iridium (a desktop window on a loopback port, a test)
// binds the listener itself, so it knows the address before anything is
// served, and stops the server through a context rather than a signal.
func TestServeListenerServesOnTheCallersListenerUntilTheContextEnds(t *testing.T) {
	cfg := useServeListenerConfig(t)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port

	mux := http.NewServeMux()
	mux.HandleFunc("GET /ping", func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "pong") })

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	served := make(chan error, 1)
	go func() { served <- ServeListener(ctx, mux, &IridiumApp{Config: cfg}, ln) }()

	// The listener is bound before ServeListener runs, so the first request
	// needs no retry: the connection waits in the backlog.
	response, err := http.Get("http://127.0.0.1:" + strconv.Itoa(port) + "/ping")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(response.Body)
	response.Body.Close()
	if string(body) != "pong" {
		t.Fatalf("body %q, want pong", body)
	}
	if cfg.AppPort != strconv.Itoa(port) {
		t.Fatalf("AppPort %q, want the listener's port %d", cfg.AppPort, port)
	}

	cancel()
	select {
	case err := <-served:
		if err != nil {
			t.Fatalf("ServeListener returned %v after its context ended", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("ServeListener was still serving 5 s after its context ended")
	}
	if _, err := net.DialTimeout("tcp", ln.Addr().String(), time.Second); err == nil {
		t.Fatal("the listener still accepts connections after ServeListener returned")
	}
}

// An embedding program closes its window and cancels the context while a page
// still holds its SSE stream; the stream must not hold the shutdown.
func TestServeListenerShutsDownPromptlyWithAnOpenSSEStream(t *testing.T) {
	cfg := useServeListenerConfig(t)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	broker := sse.NewBroker().Start()
	mux := http.NewServeMux()
	mux.Handle("GET /sse", broker)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	served := make(chan error, 1)
	go func() { served <- ServeListener(ctx, mux, &IridiumApp{Config: cfg}, ln) }()

	response, err := http.Get("http://" + ln.Addr().String() + "/sse")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if line, err := bufio.NewReader(response.Body).ReadString('\n'); err != nil || line != ": connection established\n" {
		t.Fatalf("stream preamble %q (%v)", line, err)
	}

	cancel()
	select {
	case err := <-served:
		if err != nil {
			t.Fatalf("ServeListener returned %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("ServeListener was still draining 5 s after its context ended with an SSE stream open")
	}
}

// A listener that fails is reported, not mistaken for a requested shutdown.
func TestServeListenerReportsAListenerThatFails(t *testing.T) {
	cfg := useServeListenerConfig(t)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ln.Close()

	err = ServeListener(context.Background(), http.NewServeMux(), &IridiumApp{Config: cfg}, ln)
	if err == nil {
		t.Fatal("ServeListener returned nil for a closed listener")
	}
	if errors.Is(err, http.ErrServerClosed) {
		t.Fatalf("ServeListener reported %v, which reads as a requested shutdown", err)
	}
}

// A desktop shell puts its own access check in front of the app's mux, so the
// package-level form serves any handler, and the shell initializes the app
// once, checking Initialized first.
func TestServeListenerServesAHandlerWrappingTheInitializedMux(t *testing.T) {
	cfg := useServeListenerConfig(t)
	cfg.AppKey = "dGVzdC1hcHAta2V5LWZvci11bml0LXRlc3Rpbmctb25seS10ZXN0aW5n"
	cfg.AppEncryptionKey = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
	cfg.AppEnv = config.EnvTest

	mux := http.NewServeMux()
	mux.HandleFunc("GET /ping", func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "pong") })
	app := &IridiumApp{Config: cfg}
	if app.Initialized() {
		t.Fatal("a new app reports Initialized")
	}
	app.Initialize(mux)
	if !app.Initialized() {
		t.Fatal("Initialized is false after Initialize")
	}
	wrapped := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Wrapped", "yes")
		mux.ServeHTTP(w, r)
	})

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	served := make(chan error, 1)
	go func() { served <- ServeListener(ctx, wrapped, app, ln) }()
	defer func() {
		cancel()
		<-served
	}()

	response, err := http.Get("http://" + ln.Addr().String() + "/ping")
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.Header.Get("X-Wrapped") != "yes" {
		t.Fatal("the response did not go through the wrapping handler")
	}
}
