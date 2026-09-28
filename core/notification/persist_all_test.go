package notification_test

import (
	"bufio"
	stdcontext "context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/auth/user"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/core/notification"
	"github.com/iridiumgo/iridium/core/notification/slicestore"
	"github.com/iridiumgo/iridium/network/sse"
)

// userStream opens an SSE stream as the given signed-in user and returns its
// data lines once it is registered.
func userStream(t *testing.T, serverURL string, userID uint) <-chan string {
	t.Helper()
	ctx, cancel := stdcontext.WithCancel(stdcontext.Background())
	request, _ := http.NewRequestWithContext(ctx, http.MethodGet, serverURL+"?user="+strconv.Itoa(int(userID)), nil)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cancel()
		_ = response.Body.Close()
	})
	reader := bufio.NewReader(response.Body)
	if _, err := reader.ReadString('\n'); err != nil {
		t.Fatal(err)
	}
	lines := make(chan string, 8)
	go func() {
		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				return
			}
			if strings.HasPrefix(line, "data: ") {
				lines <- line
			}
		}
	}()
	time.Sleep(30 * time.Millisecond)
	return lines
}

// PersistAll changes the inboxes of its recipients only. It used to broadcast
// the change, so every connected client of every panel refetched its unread
// count.
func TestPersistAllPingsOnlyItsRecipients(t *testing.T) {
	previousConfig, previousBroker := config.Config, sse.GlobalBroker
	t.Cleanup(func() { config.Config, sse.GlobalBroker = previousConfig, previousBroker })
	config.Config = config.NewIridiumConfig()
	broker := sse.NewBroker().Start()
	streams := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.Atoi(r.URL.Query().Get("user"))
		ctx := stdcontext.WithValue(r.Context(), ctxkeys.User, user.IUser(persistedTestUser{id: uint(id)}))
		broker.ServeHTTP(w, sse.WithAuthorized(r.WithContext(ctx)))
	}))
	t.Cleanup(streams.Close)
	alice, bob, carol := userStream(t, streams.URL, 1), userStream(t, streams.URL, 2), userStream(t, streams.URL, 3)

	records := make([]*notification.Record, 0)
	notification.SetPersistedCentre(notification.NewPersistedCentre(slicestore.New(&records, nil), func() *notification.Record {
		return &notification.Record{}
	}))
	t.Cleanup(func() { notification.SetPersistedCentre(nil) })
	if err := notification.New("Shift swapped").PersistAll(persistedTestUser{id: 1}, persistedTestUser{id: 2}); err != nil {
		t.Fatal(err)
	}

	for name, lines := range map[string]<-chan string{"alice": alice, "bob": bob} {
		select {
		case line := <-lines:
			if !strings.Contains(line, "persisted-notifications-changed") {
				t.Errorf("%s received %s", name, line)
			}
		case <-time.After(time.Second):
			t.Errorf("recipient %s was not told about the new notification", name)
		}
	}
	select {
	case line := <-carol:
		t.Fatalf("a user who received nothing was pinged: %s", line)
	case <-time.After(300 * time.Millisecond):
	}
}
