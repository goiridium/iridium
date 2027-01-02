package sessionguard

import (
	"net/http"
	"time"

	"github.com/goiridium/iridium/core/logger"
	"github.com/gorilla/sessions"
)

// DefaultMaxLifetime is how long a session may last in total, counted from
// sign-in, however active its user is, unless MaxLifetime says otherwise.
const DefaultMaxLifetime = 24 * time.Hour

// NoLifetimeLimit as MaxLifetime lets a session refresh for as long as its
// user keeps making requests: a copied cookie then lasts as long as it keeps
// being used.
const NoLifetimeLimit = time.Duration(-1)

// RefreshWindow sets how long a refreshed session lasts while its user does
// nothing. Zero, the default, uses config SessionMaxAge. It lasts no longer
// than config CookieStore keeps a cookie: 30 days, or SessionMaxAge where that
// is longer.
func (g *Guard) RefreshWindow(window time.Duration) *Guard {
	g.refreshWindow = window
	return g
}

// MaxLifetime sets the longest a session may last in total, counted from
// sign-in: DefaultMaxLifetime (24 hours) unless set, or NoLifetimeLimit.
func (g *Guard) MaxLifetime(lifetime time.Duration) *Guard {
	g.maxLifetime = lifetime
	return g
}

// NoRefresh keeps each session to the lifetime it was issued with (config
// SessionMaxAge), however active its user is.
func (g *Guard) NoRefresh() *Guard {
	g.noRefresh = true
	return g
}

// Refresh rolls r's session forward so that a user who keeps working is not
// signed out; middleware.RequireUserAccount calls it for every request it
// lets through (guard.Refresher), except those a page makes by itself, such
// as a table's poll or its event stream. A session with half or less of the
// refresh window left is renewed for another window, but never past
// MaxLifetime after sign-in. Renewing only past the halfway point keeps most
// responses free of a Set-Cookie. A session that has ended is never revived.
// Requests that don't pass through RequireUserAccount don't refresh the
// session.
func (g *Guard) Refresh(w http.ResponseWriter, r *http.Request) {
	if g.noRefresh {
		return
	}
	cfg := requestConfig(r)
	window := g.refreshWindow
	if window <= 0 {
		window = time.Duration(cfg.GetSessionMaxAge()) * time.Second
	}
	lifetime := g.maxLifetime
	if lifetime == 0 {
		lifetime = DefaultMaxLifetime
	}
	store := cfg.CookieStore()
	session, err := store.Get(r, cfg.SessionCookieName())
	if err != nil {
		return
	}
	window = min(window, time.Duration(store.Options.MaxAge)*time.Second)
	now := time.Now
	if g.now != nil {
		now = g.now
	}
	refresh(w, r, session, window, lifetime, now())
}

// refresh renews session for window from now, up to lifetime after sign-in
// (negative: no limit).
func refresh(w http.ResponseWriter, r *http.Request, session *sessions.Session, window, lifetime time.Duration, now time.Time) {
	expiresAt, ok := session.Values[expiresAtKey].(int64)
	if !ok || expiresAt <= now.Unix() {
		return
	}
	if time.Duration(expiresAt-now.Unix())*time.Second > window/2 {
		return
	}
	renewed := now.Add(window).Unix()
	if lifetime >= 0 {
		createdAt, ok := session.Values[createdAtKey].(int64)
		if !ok {
			return
		}
		if ceiling := createdAt + int64(lifetime.Seconds()); renewed > ceiling {
			renewed = ceiling
		}
	}
	if renewed <= expiresAt {
		return
	}
	session.Values[expiresAtKey] = renewed
	session.Options = requestConfig(r).CookieOptions(r, int(renewed-now.Unix()))
	if err := session.Save(r, w); err != nil {
		logger.Warn("[All] Failed to refresh session: %v", err)
	}
}
