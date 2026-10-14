package middleware

import (
	"net/http"
	"time"

	"github.com/gorilla/sessions"
	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/core/logger"
)

const (
	// DefaultAbsoluteMax is how long a refreshed session may last in total,
	// counted from sign-in, when RefreshOptions.AbsoluteMax is zero.
	DefaultAbsoluteMax = 24 * time.Hour
	// NoAbsoluteMax as RefreshOptions.AbsoluteMax lets a session refresh for
	// as long as the user keeps making requests.
	NoAbsoluteMax = time.Duration(-1)
)

// RefreshOptions configures RefreshSession.
type RefreshOptions struct {
	// Window is how long a session lasts without activity once refreshed.
	// Zero uses config SessionMaxAge.
	Window time.Duration
	// AbsoluteMax is the longest a session may last in total, counted from
	// sign-in, however active the user is. Zero uses DefaultAbsoluteMax
	// (24 hours). NoAbsoluteMax removes the limit, so a session used at least
	// once per Window never expires; a copied cookie then lasts as long as it
	// keeps being used.
	AbsoluteMax time.Duration
}

// RefreshSession rolls a signed-in user's session so that someone who keeps
// working is not signed out. Place it after RequireUserAccount, which decides
// whether the session is valid; RefreshSession only extends a session that
// is, and never revives an expired one:
//
//	p.AuthMiddleware(middleware.RequireUserAccount, middleware.RefreshSession(middleware.RefreshOptions{}))
//
// A request that arrives with half or less of Window left renews the cookie
// for another Window, but never past AbsoluteMax after sign-in. Renewing only
// past the halfway point keeps most responses free of a Set-Cookie.
//
// Without it, sessions keep the fixed lifetime they were issued with
// (config SessionMaxAge). Requests that don't pass through it, such as an
// open SSE stream, don't refresh the session. See docs/sessions.md.
func RefreshSession(opts RefreshOptions) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if auth.Store != nil && config.Config != nil {
				if session, err := auth.Store.Get(r, ctxkeys.AuthSessionID); err == nil {
					refreshSession(w, r, session, opts, time.Now())
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

func refreshSession(w http.ResponseWriter, r *http.Request, session *sessions.Session, opts RefreshOptions, now time.Time) {
	expiresAt, ok := session.Values["expires_at"].(int64)
	if !ok || expiresAt <= now.Unix() {
		return
	}
	window := opts.Window
	if window <= 0 {
		window = time.Duration(config.Config.GetSessionMaxAge()) * time.Second
	}
	if time.Duration(expiresAt-now.Unix())*time.Second > window/2 {
		return
	}
	renewed := now.Add(window).Unix()
	if opts.AbsoluteMax >= 0 {
		limit := opts.AbsoluteMax
		if limit == 0 {
			limit = DefaultAbsoluteMax
		}
		createdAt, ok := session.Values["created_at"].(int64)
		if !ok {
			return
		}
		if ceiling := createdAt + int64(limit.Seconds()); renewed > ceiling {
			renewed = ceiling
		}
	}
	if renewed <= expiresAt {
		return
	}
	session.Values["expires_at"] = renewed
	session.Options = config.Config.CookieOptions(r, int(renewed-now.Unix()))
	if err := session.Save(r, w); err != nil {
		logger.Warn("[All] Failed to refresh session: %v", err)
	}
}
