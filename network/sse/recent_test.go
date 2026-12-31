package sse

import (
	"bufio"
	stdcontext "context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/internal/apptest"
)

// pageRequested is when a page asked for now was requested, as its first
// stream says it. The pauses keep it apart from what happens before and after,
// since a page gives the time in milliseconds.
func pageRequested() string {
	time.Sleep(3 * time.Millisecond)
	requested := PageRequested(WithRequested(stdcontext.Background(), time.Now()))
	time.Sleep(3 * time.Millisecond)
	return requested
}

// firstStream registers client as the first stream of a page requested at
// since, and returns what the broker starts it with.
func firstStream(b *Broker, since string, client clientConnection) []string {
	client.Channel = make(chan string)
	client.queue = newClientQueue()
	client.since = sinceTime(since)
	b.NewClients <- client
	b.ClosingClients <- client.Channel
	// The loop takes this once it is done with the stream.
	b.ClosingClients <- nil
	return client.queue.take()
}

// waitUntilHandled returns once the broker's loop has taken every message
// sent so far.
func waitUntilHandled(t *testing.T, b *Broker) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for len(b.Notifier) > 0 {
		if time.Now().After(deadline) {
			t.Fatal("the broker's loop took no messages")
		}
		time.Sleep(time.Millisecond)
	}
	b.ClosingClients <- nil
}

// A page's stream opens once the page has loaded, so a change saved after the
// page was read and before that found no stream to tell: the page showed the
// old row until the next change.
func TestAPagesFirstStreamStartsWithTheRefreshesItMissed(t *testing.T) {
	previous := apptest.Config()
	t.Cleanup(func() { apptest.SetConfig(previous) })
	apptest.SetConfig(config.New())
	apptest.Keyed(apptest.Config())
	broker := NewBroker().NoAuth().Start()
	t.Cleanup(broker.Close)
	server := httptest.NewServer(broker)
	t.Cleanup(server.Close)

	time.Sleep(3 * time.Millisecond)
	broker.UpdateByFEID("saved-before")
	waitUntilHandled(t, broker)
	since := pageRequested()
	broker.UpdateByFEID("cities")
	broker.RecordChanged("city-form", "7")
	broker.Broadcast("notify", "a toast")

	for name, tc := range map[string]struct {
		query string
		want  []string
	}{
		"the page's first stream": {"?" + SinceParam + "=" + since, []string{"sync-cities", "record-changed-city-form", "last"}},
		"a later stream":          {"", []string{"last"}},
		"not a time":              {"?" + SinceParam + "=yesterday", []string{"last"}},
	} {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := stdcontext.WithTimeout(stdcontext.Background(), 2*time.Second)
			defer cancel()
			request, _ := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+tc.query, nil)
			response, err := http.DefaultClient.Do(request)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = response.Body.Close() }()
			// Sent until the stream, which registers after its first flush, has
			// it: what the stream began with is what came before.
			go func() {
				for ctx.Err() == nil {
					broker.Broadcast("last", nil)
					time.Sleep(10 * time.Millisecond)
				}
			}()

			var got []string
			scanner := bufio.NewScanner(response.Body)
			for scanner.Scan() {
				data, isData := strings.CutPrefix(scanner.Text(), `data: {"type":"`)
				if !isData {
					continue
				}
				event, _, _ := strings.Cut(data, `"`)
				got = append(got, event)
				if event == "last" {
					break
				}
			}
			if strings.Join(got, ",") != strings.Join(tc.want, ",") {
				t.Errorf("the stream began with %v, want %v", got, tc.want)
			}
			cancel()
			waitForOpenStreams(t, broker, 0)
		})
	}
}

// What a stream starts with goes to the streams it would have gone to live.
func TestAFirstStreamGetsOnlyWhatIsMeantForIt(t *testing.T) {
	b := NewBroker().Start()
	t.Cleanup(b.Close)
	since := pageRequested()
	b.UpdateByFEID("everyone")
	b.ForPanel("/admin").UpdateByFEID("admin")
	b.SendToUser("7", "sync-user", nil)
	b.SendToSession("anon-1", "sync-session", nil)
	waitUntilHandled(t, b)

	for name, tc := range map[string]struct {
		client clientConnection
		want   []string
	}{
		"user 7 in the admin panel": {
			clientConnection{UserID: "7", Authorized: true, PanelPath: "/admin"}, []string{"everyone", "admin", "user"},
		},
		"user 8 in another panel": {clientConnection{UserID: "8", Authorized: true, PanelPath: "/portal"}, []string{"everyone"}},
		"a visitor":               {clientConnection{SessionID: "anon-1", PanelPath: "/admin"}, []string{"session"}},
		"another visitor":         {clientConnection{SessionID: "anon-2", PanelPath: "/admin"}, nil},
	} {
		var got []string
		for _, message := range firstStream(b, since, tc.client) {
			name, _, _ := strings.Cut(strings.TrimPrefix(message, `{"type":"sync-`), `"`)
			got = append(got, name)
		}
		if strings.Join(got, ",") != strings.Join(tc.want, ",") {
			t.Errorf("%s: the stream started with %v, want %v", name, got, tc.want)
		}
	}
}

// A page may have missed a refresh the broker no longer knows of. It then
// refreshes all it shows.
func TestAPageOlderThanTheKnownRefreshesRefreshesEverything(t *testing.T) {
	everyone := clientConnection{Authorized: true}
	resyncs := func(t *testing.T, b *Broker, since string, want bool) {
		t.Helper()
		got := firstStream(b, since, everyone)
		if resynced := len(got) == 1 && got[0] == resyncMessage; resynced != want {
			t.Errorf("asked to refresh everything: %t, want %t (the stream started with %d messages)", resynced, want, len(got))
		}
	}

	t.Run("a page of the server before this one", func(t *testing.T) {
		before := pageRequested()
		b := NewBroker().Start()
		t.Cleanup(b.Close)
		resyncs(t, b, before, true)
		resyncs(t, b, pageRequested(), false)
	})

	t.Run("more refreshes than it keeps", func(t *testing.T) {
		b := NewBroker().Start()
		t.Cleanup(b.Close)
		first := pageRequested()
		b.UpdateByFEID("first")
		waitUntilHandled(t, b)
		second := pageRequested()
		// Half to each panel, so that a stream's queue has room for its own.
		for i := range RecentSignalLimit {
			b.ForPanel([]string{"/admin", "/portal"}[i%2]).UpdateByFEID(fmt.Sprint("table-", i))
			waitUntilHandled(t, b)
		}
		resyncs(t, b, first, true)
		got := firstStream(b, second, clientConnection{Authorized: true, PanelPath: "/admin"})
		if len(got) != RecentSignalLimit/2 {
			t.Errorf("a page requested after the refresh left out got %d messages, want %d", len(got), RecentSignalLimit/2)
		}
	})

	t.Run("one refresh sent many times counts once", func(t *testing.T) {
		b := NewBroker().Start()
		t.Cleanup(b.Close)
		since := pageRequested()
		b.UpdateByFEID("cities")
		for range RecentSignalLimit * 2 {
			b.UpdateByFEID("orders")
			waitUntilHandled(t, b)
		}
		if got := firstStream(b, since, clientConnection{Authorized: true}); len(got) != 2 {
			t.Errorf("the stream started with %d messages, want the two tables' refreshes", len(got))
		}
	})

	t.Run("a refresh lost on its way", func(t *testing.T) {
		b := NewBroker().Start()
		t.Cleanup(b.Close)
		since := pageRequested()
		b.Resync()
		waitUntilHandled(t, b)
		resyncs(t, b, since, true)
		resyncs(t, b, pageRequested(), false)
	})
}

// Of an app's servers, the one that rendered a page may not be the one its
// stream is on, and their clocks differ a little.
func TestAFirstStreamAllowsForTheClocksOfTheAppsServers(t *testing.T) {
	for _, relaying := range []bool{false, true} {
		b := NewBroker().Start()
		t.Cleanup(b.Close)
		// Longer than the allowance, so the page isn't older than the broker.
		b.recent.gap = time.Now().Add(-time.Minute)
		if relaying {
			b.Relay(func(Envelope) {})
		}
		b.UpdateByFEID("cities")
		waitUntilHandled(t, b)
		ahead := strconv.FormatInt(time.Now().Add(time.Second).UnixMilli(), 10)
		if got := firstStream(b, ahead, clientConnection{Authorized: true}); (len(got) == 1) != relaying {
			t.Errorf("relaying %t: a page of a server a second ahead started with %v", relaying, got)
		}
	}
}
