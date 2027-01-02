package sse

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/internal/apptest"
)

// The heartbeat was a comment in the stream, which a browser keeps to itself:
// a page whose connection a proxy had forgotten took it for a quiet one, and
// waited on it for good.
func TestAQuietStreamSaysWhatItsPageCanHear(t *testing.T) {
	previous := heartbeatInterval
	t.Cleanup(func() { heartbeatInterval = previous })
	heartbeatInterval = 10 * time.Millisecond
	previousConfig := apptest.Config()
	t.Cleanup(func() { apptest.SetConfig(previousConfig) })
	apptest.SetConfig(apptest.Keyed(config.New()))

	broker := NewBroker().Start()
	server := httptest.NewServer(broker)
	t.Cleanup(server.Close)
	t.Cleanup(broker.Close)

	lines := openStream(t, server.URL, time.Now().Add(time.Hour))
	for range 2 {
		select {
		case line := <-lines:
			if want := `data: {"type":"iridium-heartbeat","payload":null}`; line != want {
				t.Fatalf("a quiet stream says %q, want %q", line, want)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("a quiet stream says nothing its page can hear")
		}
	}
}
