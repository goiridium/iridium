package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gorilla/sessions"
	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/auth/user"
	corecontext "github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
)

// accountLookup is a user type whose GetByID answers like an app's lookup
// for an account that was deleted, without an error.
type accountLookup struct {
	id     uint
	lookup func(id uint) (user.IUser, error)
}

func (u *accountLookup) GetID() uint                                { return u.id }
func (u *accountLookup) GetIdentifier() string                      { return "someone" }
func (u *accountLookup) GetPasswordHash() string                    { return "" }
func (u *accountLookup) GetByIdentifier(string) (user.IUser, error) { return u, nil }
func (u *accountLookup) GetByID(id uint) (user.IUser, error)        { return u.lookup(id) }

// valueAccount is a user type used by value, so a lookup can return its zero
// value (what GORM's Find leaves when no row matches).
type valueAccount struct{ ID uint }

func (u valueAccount) GetID() uint                                { return u.ID }
func (u valueAccount) GetIdentifier() string                      { return "someone" }
func (u valueAccount) GetPasswordHash() string                    { return "" }
func (u valueAccount) GetByIdentifier(string) (user.IUser, error) { return u, nil }
func (u valueAccount) GetByID(uint) (user.IUser, error)           { return valueAccount{}, nil }

func TestRequireUserAccountRefusesASessionWhoseUserIsGone(t *testing.T) {
	previousConfig, previousStore, previousFactory := config.Config, auth.Store, user.UserFactory
	t.Cleanup(func() { config.Config, auth.Store, user.UserFactory = previousConfig, previousStore, previousFactory })
	config.Config = config.NewIridiumConfig()
	auth.Store = sessions.NewCookieStore([]byte("0123456789abcdef0123456789abcdef"), []byte("fedcba9876543210fedcba9876543210"))

	cases := map[string]func() user.IUser{
		"nil, nil": func() user.IUser {
			return &accountLookup{lookup: func(uint) (user.IUser, error) { return nil, nil }}
		},
		"typed nil pointer": func() user.IUser {
			return &accountLookup{lookup: func(uint) (user.IUser, error) { return (*accountLookup)(nil), nil }}
		},
		"zero value": func() user.IUser { return valueAccount{} },
		"another user": func() user.IUser {
			return &accountLookup{lookup: func(uint) (user.IUser, error) { return &accountLookup{id: 8}, nil }}
		},
	}
	for name, factory := range cases {
		t.Run(name, func(t *testing.T) {
			user.UserFactory = factory

			seal := httptest.NewRequest(http.MethodGet, "/admin", nil)
			sealed := httptest.NewRecorder()
			session, err := auth.Store.New(seal, ctxkeys.AuthSessionID)
			if err != nil {
				t.Fatal(err)
			}
			session.Values["user_id"] = uint(7)
			session.Values["expires_at"] = time.Now().Add(time.Hour).Unix()
			if err := session.Save(seal, sealed); err != nil {
				t.Fatal(err)
			}

			reached := false
			handler := RequireUserAccount(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				reached = true
			}))
			request := withPanelPath(httptest.NewRequest(http.MethodGet, "/admin/users", nil), "/admin")
			request.AddCookie(sealed.Result().Cookies()[0])
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if reached || response.Code != http.StatusSeeOther || response.Header().Get("Location") != "/admin/login" {
				t.Fatalf("protected route reached: %v, status %d, Location %q; want a redirect to /admin/login",
					reached, response.Code, response.Header().Get("Location"))
			}

			ctx := corecontext.NewContext(request, httptest.NewRecorder())
			if u, ok := ctx.User(); ok || u != nil {
				t.Fatalf("ctx.User() = (%v, %v) for a session whose user is gone", u, ok)
			}
		})
	}
}
