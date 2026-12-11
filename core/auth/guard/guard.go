// Package guard says who a request's user is. The app's config names its
// guard (config.IridiumConfig.Guard): sessionguard's, for users who sign in
// on Iridium's login page and stay signed in with its session cookie, or the
// app's own, for users who sign in elsewhere (another framework's session,
// an SSO proxy, a certificate checked at a reverse proxy).
//
// Iridium asks the guard who the user is (Resolve), where a guest signs in
// and how a user signs out. Everything else Iridium keeps in a browser (its
// CSRF token, form drafts, the anonymous ID toasts go to) belongs to the user
// the guard named, and starts over when that user changes.
package guard

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"runtime/debug"
	"sync"

	"github.com/goiridium/iridium/core/auth/user"
)

var (
	// ErrInvalidCredentials means no account has the identifier and password
	// a sign-in gave. An unknown identifier and a wrong password are refused
	// alike.
	ErrInvalidCredentials = errors.New("invalid credentials")
	// ErrTooManyAttempts means a sign-in was refused, before its password was
	// checked, because too many have failed lately.
	ErrTooManyAttempts = errors.New("too many login attempts")
	// ErrNoPasswordSignIn means the app's guard doesn't sign users in with a
	// password: its users sign in elsewhere, or no guard is configured.
	ErrNoPasswordSignIn = errors.New("the app's guard does not sign users in with a password")
	// ErrNoID means a guard named a user whose ID is "", a user that isn't
	// saved, which is never a signed-in user.
	ErrNoID = errors.New("the guard returned a user without an ID")
)

// Guard says who a request's user is, where a guest signs in, and how a user
// signs out.
type Guard interface {
	// User returns r's signed-in user, or nil and no error for a guest. An
	// error answers the request with 500. Iridium asks once for a request
	// (see Resolve).
	User(r *http.Request) (user.IUser, error)
	// LoginURL is where a guest who asked for a page of the panel at
	// panelPath goes to sign in. returnTo is that page (a path on this site,
	// with its query), to come back to once signed in, or "" for the
	// panel's home.
	LoginURL(r *http.Request, panelPath, returnTo string) string
	// Logout signs r's user out and returns where to send the browser next.
	// panelPath is the panel the user signed out from.
	Logout(w http.ResponseWriter, r *http.Request, panelPath string) (string, error)
}

// PasswordGuard is a guard whose users sign in with an identifier (an email
// address, a username) and a password, on Iridium's login page.
type PasswordGuard interface {
	Guard
	// Login signs in the user identifier names when password is theirs,
	// writing what keeps them signed in on w. It returns
	// ErrInvalidCredentials when no account matches, and ErrTooManyAttempts
	// when sign-ins are being refused.
	Login(w http.ResponseWriter, r *http.Request, identifier, password string) (user.IUser, error)
}

type memoKey struct{}

// memo holds a request's answer from the guard, filled the first time
// something asks.
type memo struct {
	once sync.Once
	user user.IUser
	err  error
}

// WithMemo returns ctx with a place for its request's user, so the guard is
// asked at most once for the request, and only if something asks. A context
// that has one keeps it.
func WithMemo(ctx context.Context) context.Context {
	if _, ok := ctx.Value(memoKey{}).(*memo); ok {
		return ctx
	}
	return context.WithValue(ctx, memoKey{}, &memo{})
}

// Forget returns ctx with an empty memo in place of any it had, so the guard
// is asked again: for a request that lasts (an SSE stream) checking that its
// user hasn't changed.
func Forget(ctx context.Context) context.Context {
	return context.WithValue(ctx, memoKey{}, &memo{})
}

// Resolve returns r's user through g: the user, or nil and no error for a
// guest, as it is when g is nil. With a memo in r's context (WithMemo), g is
// asked once for the request and its answer kept. A typed nil user (a nil
// *User) is a guest; a user whose ID is "" is ErrNoID, and a panic in g an
// error whose text holds the stack.
func Resolve(g Guard, r *http.Request) (user.IUser, error) {
	if g == nil || r == nil {
		return nil, nil
	}
	if m, ok := r.Context().Value(memoKey{}).(*memo); ok {
		m.once.Do(func() { m.user, m.err = ask(g, r) })
		return m.user, m.err
	}
	return ask(g, r)
}

// ID is the text Iridium records for whom a browser's state belongs to: u's
// ID, or "" for a guest.
func ID(u user.IUser) string {
	if user.IsNil(u) {
		return ""
	}
	return u.GetID()
}

func ask(g Guard, r *http.Request) (u user.IUser, err error) {
	defer func() {
		if v := recover(); v != nil {
			u, err = nil, fmt.Errorf("guard: finding the request's user panicked: %v\n%s", v, debug.Stack())
		}
	}()
	u, err = g.User(r)
	switch {
	case err != nil:
		return nil, err
	case user.IsNil(u):
		return nil, nil
	case u.GetID() == "":
		return nil, ErrNoID
	}
	return u, nil
}
