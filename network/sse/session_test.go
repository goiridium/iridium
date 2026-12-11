package sse

import (
	"bufio"
	stdcontext "context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/internal/testauth"

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/gorilla/sessions"
)

type streamTestUser struct{ id string }

func (u *streamTestUser) GetID() string { return u.id }

// openStream connects to the broker with an auth session sealed with the
// given expiry and returns the stream's data lines.
func openStream(t *testing.T, serverURL string, expiresAt time.Time) <-chan string {
	t.Helper()
	ctx, cancel := stdcontext.WithCancel(stdcontext.Background())
	request, _ := http.NewRequestWithContext(ctx, http.MethodGet, serverURL, nil)
	request.AddCookie(testauth.Cookie(t, map[any]any{"user_id": "7", "expires_at": expiresAt.Unix()}))
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cancel()
		response.Body.Close()
	})
	lines := make(chan string, 16)
	go func() {
		scanner := bufio.NewScanner(response.Body)
		for scanner.Scan() {
			if line := scanner.Text(); strings.HasPrefix(line, "data: ") {
				lines <- line
			}
		}
	}()
	return lines
}

// A session past its expiry is refused by every protected page; its SSE
// stream must not keep receiving the user's events (toasts with actions,
// notification pings) either.
func TestStreamOfAnExpiredSessionGetsNoUserEvents(t *testing.T) {
	previousConfig, previousStore := apptest.Config(), auth.Store
	t.Cleanup(func() { apptest.SetConfig(previousConfig); auth.Store = previousStore })
	apptest.SetConfig(config.New())
	auth.Store = sessions.NewCookieStore([]byte("0123456789abcdef0123456789abcdef"), []byte("fedcba9876543210fedcba9876543210"))
	testauth.UseProvider(t, testauth.Anyone(func(id string) user.IUser { return &streamTestUser{id: id} }))

	broker := NewBroker().Start()
	server := httptest.NewServer(broker)
	t.Cleanup(server.Close)

	live := openStream(t, server.URL, time.Now().Add(time.Hour))
	expired := openStream(t, server.URL, time.Now().Add(-time.Hour))

	// The streams register with the broker after their first flush, so keep
	// sending until the live stream has one.
	deadline := time.After(2 * time.Second)
	for received := false; !received; {
		broker.SendToUser("7", "notify", "for user 7")
		select {
		case <-live:
			received = true
		case <-time.After(20 * time.Millisecond):
		case <-deadline:
			t.Fatal("the unexpired session's stream received none of its user's events")
		}
	}
	broker.SendToUser("7", "notify", "for user 7")
	select {
	case line := <-expired:
		t.Fatalf("the expired session's stream received its user's event: %s", line)
	case <-time.After(200 * time.Millisecond):
	}
}
