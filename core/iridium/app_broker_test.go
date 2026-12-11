package iridium

import (
	"bufio"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/network/routes"
	"github.com/goiridium/iridium/network/sse"
)

// The broker was one package-level variable, which a second app's panels
// joined, so what one app sent reached the other's pages. Each app has its
// own broker, which its panels and its requests share.
func TestEachAppSendsOnlyToItsOwnPages(t *testing.T) {
	previousApp := App
	t.Cleanup(func() { App = previousApp })
	north, northMux := namedApp("North office", config.EnvTest)
	south, _ := namedApp("South office", config.EnvTest)
	for _, app := range []*IridiumApp{north, south} {
		t.Cleanup(app.Broker().Close)
		if got := sse.From(app.Context(context.Background())); got == nil || got != app.Broker() {
			t.Errorf("%s's Context carries the broker %p, want its own %p", app.Config.AppName, got, app.Broker())
		}
	}
	if north.Broker() == south.Broker() {
		t.Fatal("the two apps share a broker")
	}

	server := httptest.NewServer(northMux)
	t.Cleanup(server.Close)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	request, _ := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/admin"+routes.SSERoute, nil)
	response, err := server.Client().Do(request)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = response.Body.Close() })
	frames := make(chan string, 16)
	go func() {
		scanner := bufio.NewScanner(response.Body)
		for scanner.Scan() {
			if line := scanner.Text(); strings.HasPrefix(line, "data: ") {
				frames <- line
			}
		}
	}()

	// Both apps broadcast until North's page hears from its own; nothing
	// South sends ever reaches it.
	tick := time.NewTicker(20 * time.Millisecond)
	defer tick.Stop()
	deadline := time.After(5 * time.Second)
	for {
		select {
		case frame := <-frames:
			if !strings.Contains(frame, "from-north") {
				t.Fatalf("North's page received %s", frame)
			}
			return
		case <-tick.C:
			south.Broker().Broadcast("from-south", nil)
			north.Broker().Broadcast("from-north", nil)
		case <-deadline:
			t.Fatal("North's page heard nothing from North's broker")
		}
	}
}
