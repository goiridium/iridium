package notification_test

import (
	"bufio"
	stdcontext "context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/notification/slicestore"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/network/sse"
)

// userStream opens an SSE stream as the given signed-in user and returns its
// data lines once it is registered.
func userStream(t *testing.T, serverURL string, userID string) <-chan string {
	t.Helper()
	ctx, cancel := stdcontext.WithCancel(stdcontext.Background())
	request, _ := http.NewRequestWithContext(ctx, http.MethodGet, serverURL+"?user="+url.QueryEscape(userID), nil)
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
func TestPersistPingsOnlyItsRecipients(t *testing.T) {
	previousConfig, previousBroker := apptest.Config(), sse.GlobalBroker
	t.Cleanup(func() { apptest.SetConfig(previousConfig); sse.GlobalBroker = previousBroker })
	apptest.SetConfig(config.New())
	broker := sse.NewBroker().Start()
	streams := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Query().Get("user")
		ctx := stdcontext.WithValue(r.Context(), ctxkeys.User, user.IUser(persistedTestUser{id: id}))
		broker.ServeHTTP(w, sse.WithAuthorized(r.WithContext(ctx)))
	}))
	t.Cleanup(streams.Close)
	alice, bob, carol := userStream(t, streams.URL, "1"), userStream(t, streams.URL, "2"), userStream(t, streams.URL, "3")

	records := make([]*notification.Record, 0)
	notification.SetPersistedCentre(notification.NewPersistedCentre(slicestore.New(&records, nil), func() *notification.Record {
		return &notification.Record{}
	}))
	t.Cleanup(func() { notification.SetPersistedCentre(nil) })
	if err := notification.New("Shift swapped").Persist(t.Context(), persistedTestUser{id: "1"}, persistedTestUser{id: "2"}); err != nil {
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

type persistContextKey struct{}

// persistContextStore is the slice store, noting the value the context of
// each write carries.
type persistContextStore struct {
	*slicestore.Store[*notification.Record]
	seen []any
}

func (s *persistContextStore) CreateMany(ctx stdcontext.Context, records []*notification.Record) error {
	s.seen = append(s.seen, ctx.Value(persistContextKey{}))
	return s.Store.CreateMany(ctx, records)
}

// Persist writes through the store in the context it is given, so a job or a
// request that persists a notification keeps its own database and deadline.
func TestPersistWritesInTheCallersContext(t *testing.T) {
	var records []*notification.Record
	store := &persistContextStore{Store: slicestore.New(&records, nil)}
	notification.SetPersistedCentre(notification.NewPersistedCentre[*notification.Record](store, func() *notification.Record {
		return &notification.Record{}
	}))
	t.Cleanup(func() { notification.SetPersistedCentre(nil) })

	ctx := stdcontext.WithValue(t.Context(), persistContextKey{}, "the caller's")
	if err := notification.New("Shift swapped").Persist(ctx, persistedTestUser{id: "1"}); err != nil {
		t.Fatal(err)
	}
	if len(store.seen) != 1 || store.seen[0] != "the caller's" || len(records) != 1 {
		t.Fatalf("store saw %v and holds %d records, want the caller's context and one record", store.seen, len(records))
	}
}
