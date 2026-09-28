package session

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gorilla/sessions"
	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/auth/user"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
)

type sessionTestUser struct{ id uint }

func (u *sessionTestUser) GetID() uint                                { return u.id }
func (u *sessionTestUser) GetIdentifier() string                      { return "someone" }
func (u *sessionTestUser) GetPasswordHash() string                    { return "" }
func (u *sessionTestUser) GetByIdentifier(string) (user.IUser, error) { return u, nil }
func (u *sessionTestUser) GetByID(id uint) (user.IUser, error)        { return &sessionTestUser{id: id}, nil }

func TestSessionUserChecksTheSessionExpiry(t *testing.T) {
	previousConfig, previousStore, previousFactory := config.Config, auth.Store, user.UserFactory
	t.Cleanup(func() { config.Config, auth.Store, user.UserFactory = previousConfig, previousStore, previousFactory })
	config.Config = config.NewIridiumConfig()
	auth.Store = sessions.NewCookieStore([]byte("0123456789abcdef0123456789abcdef"), []byte("fedcba9876543210fedcba9876543210"))
	user.UserFactory = func() user.IUser { return &sessionTestUser{} }

	for name, expiresAt := range map[string]time.Time{"expired": time.Now().Add(-time.Hour), "unexpired": time.Now().Add(time.Hour)} {
		t.Run(name, func(t *testing.T) {
			seal := httptest.NewRequest(http.MethodGet, "/", nil)
			recorder := httptest.NewRecorder()
			s, err := auth.Store.New(seal, ctxkeys.AuthSessionID)
			if err != nil {
				t.Fatal(err)
			}
			s.Values["user_id"] = uint(7)
			s.Values["expires_at"] = expiresAt.Unix()
			if err := s.Save(seal, recorder); err != nil {
				t.Fatal(err)
			}
			request := httptest.NewRequest(http.MethodGet, "/public", nil)
			for _, cookie := range recorder.Result().Cookies() {
				request.AddCookie(cookie)
			}
			ctx := context.NewContext(request, httptest.NewRecorder())
			u, ok := FromCtx(&ctx).User()
			if want := name == "unexpired"; ok != want || (u != nil) != want {
				t.Fatalf("User() = (%v, %v), want signed in: %v", u, ok, want)
			}
		})
	}
}
