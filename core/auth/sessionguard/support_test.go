package sessionguard

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/gorilla/sessions"
)

// loginTestUser is an account the tests sign in as.
type loginTestUser struct {
	id           string
	identifier   string
	passwordHash string
}

func (u *loginTestUser) GetID() string           { return u.id }
func (u *loginTestUser) GetPasswordHash() string { return u.passwordHash }

// lookup finds users with its functions; a nil one finds no one.
type lookup struct {
	byID         func(id string) (user.IUser, error)
	byIdentifier func(identifier string) (user.IUser, error)
}

func (l lookup) FindByID(_ context.Context, id string) (user.IUser, error) {
	if l.byID == nil {
		return nil, nil
	}
	return l.byID(id)
}

func (l lookup) FindByIdentifier(_ context.Context, identifier string) (user.IUser, error) {
	if l.byIdentifier == nil {
		return nil, nil
	}
	return l.byIdentifier(identifier)
}

// accounts finds the given users by ID and identifier.
func accounts(users ...*loginTestUser) lookup {
	return lookup{
		byID: func(id string) (user.IUser, error) {
			for _, u := range users {
				if u.id == id {
					return u, nil
				}
			}
			return nil, nil
		},
		byIdentifier: func(identifier string) (user.IUser, error) {
			for _, u := range users {
				if u.identifier == identifier {
					return u, nil
				}
			}
			return nil, nil
		},
	}
}

// useApp sets up a config in appEnv and a cookie store, with the app's guard
// finding its users through users, for the rest of the test.
func useApp(t *testing.T, users user.Provider, appEnv string) *Guard {
	t.Helper()
	previousConfig, previousStore := apptest.Config(), auth.Store
	t.Cleanup(func() { apptest.SetConfig(previousConfig); auth.Store = previousStore })
	apptest.SetConfig(config.New())
	apptest.Config().AppEnv, _ = config.ParseEnv(appEnv)
	auth.Store = sessions.NewCookieStore(
		[]byte("0123456789abcdef0123456789abcdef"),
		[]byte("fedcba9876543210fedcba9876543210"),
	)
	g := New(users)
	apptest.Config().Guard = g
	return g
}

// useLoginUser makes u the only account the app's guard finds, with a config
// in appEnv, for the rest of the test.
func useLoginUser(t *testing.T, u *loginTestUser, appEnv string) *Guard {
	t.Helper()
	return useApp(t, accounts(u), appEnv)
}

// appGuard is the guard the test set up.
func appGuard() *Guard {
	return apptest.Config().Guard.(*Guard)
}

// signInFrom signs in from remoteAddr and returns Login's error.
func signInFrom(remoteAddr, identifier, password string) error {
	request := httptest.NewRequest("POST", "http://localhost/admin/login", nil)
	request.RemoteAddr = remoteAddr
	_, err := appGuard().Login(httptest.NewRecorder(), request, identifier, password)
	return err
}

// sealedSessionRequest returns a request carrying a session cookie with the
// given values, sealed by the current store.
func sealedSessionRequest(t *testing.T, values map[any]any) *http.Request {
	t.Helper()
	seal := httptest.NewRequest(http.MethodGet, "/", nil)
	recorder := httptest.NewRecorder()
	session, err := auth.Store.New(seal, apptest.Config().SessionCookieName())
	if err != nil {
		t.Fatal(err)
	}
	for key, value := range values {
		session.Values[key] = value
	}
	if err := session.Save(seal, recorder); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodGet, "/public", nil)
	for _, cookie := range recorder.Result().Cookies() {
		request.AddCookie(cookie)
	}
	return request
}
