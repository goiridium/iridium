package iridium

import (
	"bufio"
	"bytes"
	"net"
	"net/http"
	"strconv"
	"syscall"
	"testing"
	"time"

	"github.com/gorilla/sessions"
	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/network/sse"
)

// A browser tab keeps its SSE stream open, so a SIGTERM used to wait out the
// whole 30 s drain (Docker's default stop timeout is 10 s, after which the
// process is killed). The streams must end so Serve can return promptly.
func TestServeShutsDownPromptlyWithAnOpenSSEStream(t *testing.T) {
	previousConfig, previousStore, previousBroker := config.Config, auth.Store, sse.GlobalBroker
	t.Cleanup(func() { config.Config, auth.Store, sse.GlobalBroker = previousConfig, previousStore, previousBroker })
	auth.Store = sessions.NewCookieStore(bytes.Repeat([]byte{0x33}, 32), bytes.Repeat([]byte{0x44}, 32))

	free, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := free.Addr().(*net.TCPAddr).Port
	free.Close()

	cfg := config.NewIridiumConfig()
	cfg.AppHost = "127.0.0.1"
	cfg.AppPort = strconv.Itoa(port)
	cfg.ShowStartupBanner = false
	cfg.EnableInternalLogging = false
	config.Config = cfg

	broker := sse.NewBroker().Start()
	mux := http.NewServeMux()
	mux.Handle("GET /sse", broker)

	served := make(chan error, 1)
	go func() { served <- Serve(mux, &IridiumApp{Config: cfg}) }()

	// Open a stream; once it is accepted, Serve is listening for signals.
	var response *http.Response
	deadline := time.Now().Add(5 * time.Second)
	for {
		response, err = http.Get("http://127.0.0.1:" + strconv.Itoa(port) + "/sse")
		if err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the server did not start: %v", err)
		}
		time.Sleep(20 * time.Millisecond)
	}
	defer response.Body.Close()
	if line, err := bufio.NewReader(response.Body).ReadString('\n'); err != nil || line != ": connection established\n" {
		t.Fatalf("stream preamble %q (%v)", line, err)
	}

	if err := syscall.Kill(syscall.Getpid(), syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-served:
		if err != nil {
			t.Fatalf("Serve returned %v after a SIGTERM", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Serve was still draining 5 s after SIGTERM with an SSE stream open")
	}
}
