package session

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/internal/testauth"
)

type sessionTestUser struct{ id string }

func (u *sessionTestUser) GetID() string { return u.id }

// User answers as ctx.User() does, through the app's guard: a session past
// its expiry is nobody's.
func TestSessionUserChecksTheSessionExpiry(t *testing.T) {
	previousConfig := apptest.Config()
	t.Cleanup(func() { apptest.SetConfig(previousConfig) })
	apptest.SetConfig(config.New())
	apptest.Keyed(apptest.Config())
	testauth.Use(t, &sessionTestUser{id: "7"})

	for name, expiresAt := range map[string]time.Time{"expired": time.Now().Add(-time.Hour), "unexpired": time.Now().Add(time.Hour)} {
		t.Run(name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/public", nil)
			request.AddCookie(testauth.Cookie(t, map[any]any{"user_id": "7", "expires_at": expiresAt.Unix()}))
			ctx := ctxbase.NewContext(request, httptest.NewRecorder())
			u, ok := FromCtx(&ctx).User()
			if want := name == "unexpired"; ok != want || (u != nil) != want {
				t.Fatalf("User() = (%v, %v), want signed in: %v", u, ok, want)
			}
		})
	}
}
