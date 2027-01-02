// Package sessionguard is Iridium's own sign-in: users sign in with a
// password on the panel's login page (core/page/example), and stay signed in
// with a session cookie, signed and encrypted, that holds their ID and when
// the session ends (config SessionMaxAge). Nothing is kept on the server.
//
//	cfg.Guard = sessionguard.New(models.Users{DB: db})
//
// The app's user.Provider finds its users. A user who keeps working stays
// signed in: each request through middleware.RequireUserAccount rolls the
// session forward (Refresh), up to a day after sign-in (MaxLifetime).
// Signing out clears the cookie in that browser; a copy taken earlier works
// until it expires, so a shorter SessionMaxAge limits that, and rotating
// AppKey signs every user out.
package sessionguard

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/guard"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/network/routes"
	"github.com/gorilla/sessions"
)

// The values the session cookie holds.
const (
	userIDKey    = "user_id"
	createdAtKey = "created_at"
	expiresAtKey = "expires_at"
)

// Guard signs users in with a password and keeps them signed in with
// Iridium's session cookie.
type Guard struct {
	users user.Provider
	// limits counts the failed sign-ins through this guard, so each app
	// (each guard) keeps its own.
	limits loginLimits
	// refreshWindow, maxLifetime and noRefresh say how Refresh rolls
	// sessions forward (RefreshWindow, MaxLifetime, NoRefresh).
	refreshWindow time.Duration
	maxLifetime   time.Duration
	noRefresh     bool
	// now is the clock Refresh reads; nil is time.Now. Tests set it.
	now func() time.Time
}

var (
	_ guard.PasswordGuard = (*Guard)(nil)
	_ guard.Refresher     = (*Guard)(nil)
)

// New returns the guard that finds its users with users.
func New(users user.Provider) *Guard {
	if users == nil {
		panic("sessionguard: New needs the app's user.Provider")
	}
	return &Guard{users: users}
}

// requestConfig is the config of the app r belongs to.
func requestConfig(r *http.Request) *config.IridiumConfig {
	if r == nil {
		return config.From(nil)
	}
	return config.From(r.Context())
}

// User returns the user r's session cookie names, while the session lasts
// and the user still exists. A cookie this app can't read (signed with
// another AppKey, or damaged) is a guest's. An error from the provider is
// returned.
func (g *Guard) User(r *http.Request) (user.IUser, error) {
	cfg := requestConfig(r)
	session, err := cfg.CookieStore().Get(r, cfg.SessionCookieName())
	if err != nil {
		return nil, nil
	}
	return g.sessionUser(r.Context(), session.Values, time.Now())
}

// sessionUser returns the user a session's values name, if the session has
// not ended and the provider finds them.
func (g *Guard) sessionUser(ctx context.Context, values map[any]any, now time.Time) (user.IUser, error) {
	expiresAt, ok := values[expiresAtKey].(int64)
	if !ok || expiresAt <= now.Unix() {
		return nil, nil
	}
	id, ok := sessionUserID(values[userIDKey])
	if !ok {
		return nil, nil
	}
	u, err := g.users.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	// A lookup that finds nothing without saying so (GORM's Find, a zero
	// value) must not count as a signed-in user.
	if user.IsNil(u) || u.GetID() != id {
		return nil, nil
	}
	return u, nil
}

// sessionUserID is the user ID a session holds, and whether it holds one.
// Sessions keep the ID as text; one written while IDs were numbers holds a
// uint, int or int64 (gob and json decode it differently), read as its
// digits. Zero or a negative number is no ID.
func sessionUserID(v any) (string, bool) {
	switch id := v.(type) {
	case string:
		return id, id != ""
	case uint:
		if id > 0 {
			return user.FormatID(id), true
		}
	case int:
		if id > 0 {
			return user.FormatID(id), true
		}
	case int64:
		if id > 0 {
			return user.FormatID(id), true
		}
	}
	return "", false
}

// LoginURL is the panel's login page, asked to return to returnTo once the
// user signs in (ctxbase.Context.ReturnPage), unless it is the panel's home.
func (g *Guard) LoginURL(_ *http.Request, panelPath, returnTo string) string {
	return loginPage(panelPath, returnTo)
}

func loginPage(panelPath, returnTo string) string {
	panelPath = strings.TrimRight(panelPath, "/")
	login := panelPath + routes.LoginRoute
	if returnTo == "" || returnTo == panelPath || returnTo == panelPath+"/" {
		return login
	}
	return login + "?" + url.Values{"return": {returnTo}}.Encode()
}

// Logout clears the session cookie in this browser and sends it to the
// panel's login page.
func (g *Guard) Logout(w http.ResponseWriter, r *http.Request, panelPath string) (string, error) {
	// A cookie this app can't read is replaced all the same.
	cfg := requestConfig(r)
	session, _ := cfg.CookieStore().Get(r, cfg.SessionCookieName())
	if session == nil {
		session = sessions.NewSession(cfg.CookieStore(), cfg.SessionCookieName())
	}
	session.Values = make(map[any]any)
	session.Options = cfg.CookieOptions(r, -1)
	if err := session.Save(r, w); err != nil {
		return "", err
	}
	return loginPage(panelPath, ""), nil
}

// SignIn starts a session for u without checking a password, for a user the
// app has identified itself: one who just signed up, or came back from an
// identity provider. Login starts the same session once a password matches.
// The CSRF middleware starts the browser's Iridium state over for u on its
// next request.
func (g *Guard) SignIn(w http.ResponseWriter, r *http.Request, u user.IUser) error {
	if user.IsNil(u) {
		return errors.New("sessionguard: SignIn needs a user")
	}
	if u.GetID() == "" {
		return guard.ErrNoID
	}
	return startSession(w, r, u, time.Now())
}

// startSession writes a new session cookie for u, lasting config
// SessionMaxAge. It replaces whatever session the browser had: expiring and
// then replacing the same cookie in one response is ambiguous across
// browsers.
func startSession(w http.ResponseWriter, r *http.Request, u user.IUser, now time.Time) error {
	cfg := requestConfig(r)
	maxAge := cfg.GetSessionMaxAge()
	session := sessions.NewSession(cfg.CookieStore(), cfg.SessionCookieName())
	session.Values[userIDKey] = u.GetID()
	session.Values[createdAtKey] = now.Unix()
	session.Values[expiresAtKey] = now.Add(time.Duration(maxAge) * time.Second).Unix()
	session.Options = cfg.CookieOptions(r, maxAge)
	return session.Save(r, w)
}
