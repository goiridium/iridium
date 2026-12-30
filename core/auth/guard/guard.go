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
	"github.com/goiridium/iridium/core/context/ctxkeys"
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

// Refresher is a guard that extends a signed-in user's session while they
// keep working. middleware.RequireUserAccount calls Refresh for every
// request it lets through with a user, after the guard has named them, except
// those a page makes by itself (a poll, a live refresh).
type Refresher interface {
	Refresh(w http.ResponseWriter, r *http.Request)
}

type memoKey struct{}

// memo holds a request's answer from the guard, filled the first time
// something asks. It keeps the guard and the request it was made for, so
// code holding only the request's context can ask (FromContext).
type memo struct {
	once    sync.Once
	guard   Guard
	request *http.Request
	user    user.IUser
	err     error
}

// WithMemo returns r with a place in its context for r's user, so that g is
// asked at most once for the request, and only if something asks: Resolve,
// given the request, or FromContext, given only its context (a template
// rendering the request's page). A request whose context has one keeps it.
func WithMemo(g Guard, r *http.Request) *http.Request {
	if _, ok := r.Context().Value(memoKey{}).(*memo); ok {
		return r
	}
	return r.WithContext(context.WithValue(r.Context(), memoKey{}, &memo{guard: g, request: r}))
}

// Forget returns ctx with an empty memo, for the same guard and request, in
// place of any it had, so the guard is asked again: for a request that lasts
// (an SSE stream) checking that its user hasn't changed.
func Forget(ctx context.Context) context.Context {
	fresh := &memo{}
	if m, ok := ctx.Value(memoKey{}).(*memo); ok {
		fresh.guard, fresh.request = m.guard, m.request
	}
	return context.WithValue(ctx, memoKey{}, fresh)
}

// FromContext returns the user of the request ctx belongs to: the one the
// auth middleware kept under ctxkeys.User, or else the answer of the guard
// the request's memo was made for (WithMemo), asked once. Code that holds
// only the context, such as a template or middleware that runs before the
// auth middleware, finds the user with it. A guest, or a context with
// neither, gets nil and no error.
func FromContext(ctx context.Context) (user.IUser, error) {
	if ctx == nil {
		return nil, nil
	}
	if u, ok := ctx.Value(ctxkeys.User).(user.IUser); ok && !user.IsNil(u) {
		return u, nil
	}
	m, ok := ctx.Value(memoKey{}).(*memo)
	if !ok || m.guard == nil || m.request == nil {
		return nil, nil
	}
	m.once.Do(func() { m.user, m.err = ask(m.guard, m.request) })
	return m.user, m.err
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
