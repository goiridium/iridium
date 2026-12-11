// Package testauth signs users in for Iridium's own tests, through the guard
// apps use (sessionguard).
package testauth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/sessionguard"
	"github.com/goiridium/iridium/core/auth/user"
)

// Identified is a test user with an identifier to sign in with.
type Identified interface {
	user.IUser
	GetIdentifier() string
}

// Users is a user.Provider over a fixed set of users: by ID, and by
// identifier for those that have one (Identified).
type Users []user.IUser

func (us Users) FindByID(_ context.Context, id string) (user.IUser, error) {
	for _, u := range us {
		if u.GetID() == id {
			return u, nil
		}
	}
	return nil, nil
}

func (us Users) FindByIdentifier(_ context.Context, identifier string) (user.IUser, error) {
	for _, u := range us {
		if i, ok := u.(Identified); ok && i.GetIdentifier() == identifier {
			return u, nil
		}
	}
	return nil, nil
}

// Anyone is a user.Provider that finds a user, made by the function, for
// every ID; no one signs in with an identifier.
type Anyone func(id string) user.IUser

func (a Anyone) FindByID(_ context.Context, id string) (user.IUser, error) { return a(id), nil }

func (a Anyone) FindByIdentifier(context.Context, string) (user.IUser, error) { return nil, nil }

// Use makes users the app's, signing in through sessionguard, until the test
// ends. config.Config must be set.
func Use(t testing.TB, users ...user.IUser) *sessionguard.Guard {
	t.Helper()
	return UseProvider(t, Users(users))
}

// UseProvider makes the app's guard sessionguard's over users until the test
// ends. config.Config must be set.
func UseProvider(t testing.TB, users user.Provider) *sessionguard.Guard {
	t.Helper()
	cfg := config.Config
	if cfg == nil {
		t.Fatal("testauth: config.Config is not set")
	}
	previous := cfg.Guard
	g := sessionguard.New(users)
	cfg.Guard = g
	t.Cleanup(func() { cfg.Guard = previous })
	return g
}

// SessionCookie is the cookie that keeps u signed in, as the app's guard
// (sessionguard's) writes it. config.Config and auth.Store must be set.
func SessionCookie(t testing.TB, u user.IUser) *http.Cookie {
	t.Helper()
	g, ok := config.Config.Guard.(*sessionguard.Guard)
	if !ok {
		t.Fatalf("testauth: the app's guard is %T, not sessionguard's (call Use first)", config.Config.Guard)
	}
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()
	if err := g.SignIn(w, r, u); err != nil {
		t.Fatalf("testauth: signing in %q: %v", u.GetID(), err)
	}
	return cookieNamed(t, w, config.Config.SessionCookieName())
}

// Cookie is a session cookie holding values, as auth.Store writes it, for a
// session made by hand (one that has expired, or was written by an older
// version). config.Config and auth.Store must be set.
func Cookie(t testing.TB, values map[any]any) *http.Cookie {
	t.Helper()
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()
	session, err := auth.Store.New(r, config.Config.SessionCookieName())
	if session == nil {
		t.Fatalf("testauth: new session: %v", err)
	}
	for k, v := range values {
		session.Values[k] = v
	}
	if err := session.Save(r, w); err != nil {
		t.Fatalf("testauth: saving the session: %v", err)
	}
	return cookieNamed(t, w, config.Config.SessionCookieName())
}

func cookieNamed(t testing.TB, w *httptest.ResponseRecorder, name string) *http.Cookie {
	t.Helper()
	for _, c := range w.Result().Cookies() {
		if c.Name == name {
			return c
		}
	}
	t.Fatalf("testauth: no %s cookie in %q", name, w.Header().Values("Set-Cookie"))
	return nil
}
