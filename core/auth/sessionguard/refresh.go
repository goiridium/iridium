package sessionguard

import (
	"net/http"
	"time"

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/logger"
	"github.com/gorilla/sessions"
)

// Refresh rolls r's session forward so that a user who keeps working is not
// signed out (middleware.RefreshSession calls it). A session with half or
// less of window left is renewed for another window, but never past
// absoluteMax after sign-in (negative: no limit). Renewing only past the
// halfway point keeps most responses free of a Set-Cookie. A session that
// has ended is never revived.
func (g *Guard) Refresh(w http.ResponseWriter, r *http.Request, window, absoluteMax time.Duration) {
	if auth.Store == nil || config.Config == nil {
		return
	}
	session, err := auth.Store.Get(r, config.Config.SessionCookieName())
	if err != nil {
		return
	}
	refresh(w, r, session, window, absoluteMax, time.Now())
}

func refresh(w http.ResponseWriter, r *http.Request, session *sessions.Session, window, absoluteMax time.Duration, now time.Time) {
	expiresAt, ok := session.Values[expiresAtKey].(int64)
	if !ok || expiresAt <= now.Unix() {
		return
	}
	if time.Duration(expiresAt-now.Unix())*time.Second > window/2 {
		return
	}
	renewed := now.Add(window).Unix()
	if absoluteMax >= 0 {
		createdAt, ok := session.Values[createdAtKey].(int64)
		if !ok {
			return
		}
		if ceiling := createdAt + int64(absoluteMax.Seconds()); renewed > ceiling {
			renewed = ceiling
		}
	}
	if renewed <= expiresAt {
		return
	}
	session.Values[expiresAtKey] = renewed
	session.Options = config.Config.CookieOptions(r, int(renewed-now.Unix()))
	if err := session.Save(r, w); err != nil {
		logger.Warn("[All] Failed to refresh session: %v", err)
	}
}
