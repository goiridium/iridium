package iridium

import (
	"io"
	"net"
	"net/http"
	"os"
	"strconv"
	"syscall"
	"testing"
	"time"
)

// Serve began handling SIGTERM only after it was listening and had printed
// its start-up banner. A SIGTERM in between (a supervisor stopping the server
// as soon as it answers, or the port tests here doing just that) took the
// default action and killed the process instead of shutting the server down;
// a full test run died once with "signal: terminated". The handler is in place
// before Serve listens now. The test holds the banner's write back, so the
// signal lands in that window every time.
func TestSigtermRightAfterListeningShutsDownGracefully(t *testing.T) {
	port := busyPort(t) + 1
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	// Fill the pipe, so the banner's write blocks until the test reads.
	if err := writer.SetWriteDeadline(time.Now().Add(200 * time.Millisecond)); err != nil {
		t.Skipf("the pipe takes no write deadline: %v", err)
	}
	_, _ = writer.Write(make([]byte, 1<<20))
	if err := writer.SetWriteDeadline(time.Time{}); err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = writer
	t.Cleanup(func() {
		os.Stdout = stdout
		writer.Close()
		reader.Close()
	})

	cfg := serveConfig("production", port)
	cfg.ShowStartupBanner = true
	served := make(chan error, 1)
	go func() { served <- Serve(http.NewServeMux(), &IridiumApp{Config: cfg}) }()

	deadline := time.Now().Add(3 * time.Second)
	for {
		if conn, err := net.Dial("tcp", "127.0.0.1:"+strconv.Itoa(port)); err == nil {
			conn.Close()
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("Serve never listened")
		}
		time.Sleep(10 * time.Millisecond)
	}
	// Serve is listening and stuck writing its banner.
	if err := syscall.Kill(syscall.Getpid(), syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	time.Sleep(200 * time.Millisecond)
	go func() { _, _ = io.Copy(io.Discard, reader) }()

	select {
	case err := <-served:
		if err != nil {
			t.Fatalf("Serve returned %v, want a graceful shutdown", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Serve kept running after SIGTERM")
	}
}
