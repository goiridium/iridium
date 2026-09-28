package sse

import (
	"bufio"
	stdcontext "context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/sessions"
	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/auth/user"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
)

type streamTestUser struct{ id uint }

func (u *streamTestUser) GetID() uint                                { return u.id }
func (u *streamTestUser) GetIdentifier() string                      { return "someone" }
func (u *streamTestUser) GetPasswordHash() string                    { return "" }
func (u *streamTestUser) GetByIdentifier(string) (user.IUser, error) { return u, nil }
func (u *streamTestUser) GetByID(id uint) (user.IUser, error)        { return &streamTestUser{id: id}, nil }

// openStream connects to the broker with an auth session sealed with the
// given expiry and returns the stream's data lines.
func openStream(t *testing.T, serverURL string, expiresAt time.Time) <-chan string {
	t.Helper()
	seal := httptest.NewRequest(http.MethodGet, "/", nil)
	recorder := httptest.NewRecorder()
	session, err := auth.Store.New(seal, ctxkeys.AuthSessionID)
	if err != nil {
		t.Fatal(err)
	}
	session.Values["user_id"] = uint(7)
	session.Values["expires_at"] = expiresAt.Unix()
	if err := session.Save(seal, recorder); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := stdcontext.WithCancel(stdcontext.Background())
	request, _ := http.NewRequestWithContext(ctx, http.MethodGet, serverURL, nil)
	for _, cookie := range recorder.Result().Cookies() {
		request.AddCookie(cookie)
	}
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
	previousConfig, previousStore, previousFactory := config.Config, auth.Store, user.UserFactory
	t.Cleanup(func() { config.Config, auth.Store, user.UserFactory = previousConfig, previousStore, previousFactory })
	config.Config = config.NewIridiumConfig()
	auth.Store = sessions.NewCookieStore([]byte("0123456789abcdef0123456789abcdef"), []byte("fedcba9876543210fedcba9876543210"))
	user.UserFactory = func() user.IUser { return &streamTestUser{} }

	broker := NewBroker().Start()
	server := httptest.NewServer(broker)
	t.Cleanup(server.Close)

	live := openStream(t, server.URL, time.Now().Add(time.Hour))
	expired := openStream(t, server.URL, time.Now().Add(-time.Hour))

	// The streams register with the broker after their first flush, so keep
	// sending until the live stream has one.
	deadline := time.After(2 * time.Second)
	for received := false; !received; {
		broker.SendToUser(7, "notify", "for user 7")
		select {
		case <-live:
			received = true
		case <-time.After(20 * time.Millisecond):
		case <-deadline:
			t.Fatal("the unexpired session's stream received none of its user's events")
		}
	}
	broker.SendToUser(7, "notify", "for user 7")
	select {
	case line := <-expired:
		t.Fatalf("the expired session's stream received its user's event: %s", line)
	case <-time.After(200 * time.Millisecond):
	}
}
