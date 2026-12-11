package middleware

import (
	"net/http"
	"time"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/sessionguard"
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
// working is not signed out, when the app's guard is Iridium's own
// (sessionguard). Place it after RequireUserAccount, which decides whether
// the session is valid; RefreshSession only extends a session that is, and
// never revives an expired one:
//
//	p.AuthMiddleware(middleware.RequireUserAccount, middleware.RefreshSession(middleware.RefreshOptions{}))
//
// A request that arrives with half or less of Window left renews the cookie
// for another Window, but never past AbsoluteMax after sign-in.
//
// Without it, sessions keep the fixed lifetime they were issued with
// (config SessionMaxAge). Requests that don't pass through it, such as an
// open SSE stream, don't refresh the session.
func RefreshSession(opts RefreshOptions) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if config.Config != nil {
				if g, ok := config.Config.Guard.(*sessionguard.Guard); ok {
					window := opts.Window
					if window <= 0 {
						window = time.Duration(config.Config.GetSessionMaxAge()) * time.Second
					}
					absoluteMax := opts.AbsoluteMax
					if absoluteMax == 0 {
						absoluteMax = DefaultAbsoluteMax
					}
					g.Refresh(w, r, window, absoluteMax)
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}
