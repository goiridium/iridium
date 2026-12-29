package iridium

import (
	"net"
	"net/http"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/goiridium/iridium/config"
)

// busyPort holds a free port on 127.0.0.1 for the rest of the test and
// returns it, with the next port free too.
func busyPort(t *testing.T) int {
	t.Helper()
	for range 20 {
		held, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		port := held.Addr().(*net.TCPAddr).Port
		next, err := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(port+1))
		if err != nil {
			held.Close()
			continue
		}
		next.Close()
		t.Cleanup(func() { held.Close() })
		return port
	}
	t.Fatal("no free pair of ports")
	return 0
}

// freePort returns a port on 127.0.0.1 that the kernel picked as free a
// moment ago. A test that only needs a free port uses it rather than
// busyPort's neighbour, which other test processes in a full run took often
// enough to fail the SIGTERM test.
func freePort(t *testing.T) int {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	return port
}

func serveConfig(appEnv string, port int) *config.IridiumConfig {
	cfg := config.New()
	cfg.AppEnv, _ = config.ParseEnv(appEnv)
	cfg.AppHost = "127.0.0.1"
	cfg.AppPort = strconv.Itoa(port)
	cfg.ShowStartupBanner = false
	cfg.EnableInternalLogging = false
	return cfg
}

// serveInBackground runs Serve and reports its result, or stops it with a
// SIGTERM once it is found listening on port.
func serveInBackground(t *testing.T, cfg *config.IridiumConfig, port int) (err error, listened bool) {
	t.Helper()
	served := make(chan error, 1)
	go func() { served <- Serve(http.NewServeMux(), &IridiumApp{Config: cfg}) }()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case err := <-served:
			return err, false
		default:
		}
		if conn, dialErr := net.Dial("tcp", "127.0.0.1:"+strconv.Itoa(port)); dialErr == nil {
			conn.Close()
			if killErr := syscall.Kill(syscall.Getpid(), syscall.SIGTERM); killErr != nil {
				t.Fatal(killErr)
			}
			return <-served, true
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("Serve neither failed nor listened")
	return nil, false
}

// With the configured port taken, Serve used to move to the next free port
// (up to +9) in every environment. Behind a firewall or proxy that only lets
// the configured port through, the app was then unreachable with no error. In
// production a port in use is now an error naming it.
func TestServeRefusesATakenPortInProduction(t *testing.T) {
	port := busyPort(t)
	err, listened := serveInBackground(t, serveConfig("production", port), port+1)
	if listened {
		t.Fatalf("Serve moved to port %d instead of failing on the taken port %d", port+1, port)
	}
	if err == nil || !strings.Contains(err.Error(), "127.0.0.1:"+strconv.Itoa(port)) || !strings.Contains(err.Error(), "in use") {
		t.Fatalf("Serve returned %v, want an error naming 127.0.0.1:%d as in use", err, port)
	}
}

// In development a taken port still moves Serve to the next one, and the
// config says which port it took; a failure other than a port in use is
// returned as it is.
func TestServeMovesToTheNextPortOnlyInDevelopment(t *testing.T) {
	port := busyPort(t)
	cfg := serveConfig("development", port)
	if err, listened := serveInBackground(t, cfg, port+1); !listened || err != nil {
		t.Fatalf("development Serve with port %d taken: listened on the next port %v, returned %v", port, listened, err)
	}
	if cfg.AppPort != strconv.Itoa(port+1) {
		t.Fatalf("AppPort = %s after moving, want %d", cfg.AppPort, port+1)
	}

	unassignable := serveConfig("development", 3333)
	unassignable.AppHost = "192.0.2.1" // TEST-NET-1, never on a local interface
	err := Serve(http.NewServeMux(), &IridiumApp{Config: unassignable})
	if err == nil || !strings.Contains(err.Error(), "cannot listen on 192.0.2.1:3333") {
		t.Fatalf("Serve on an address not on this machine returned %v, want the listen error for 192.0.2.1:3333", err)
	}
}
