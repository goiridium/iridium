package middleware

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/sessions"
	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/core/auth/user"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/i18n"
)

func redirectToLogin(w http.ResponseWriter, r *http.Request, loginPath string) {
	if r.Header.Get("HX-Request") == "true" {
		w.Header().Set("HX-Redirect", loginPath)
		w.WriteHeader(http.StatusOK)
		return
	}

	http.Redirect(w, r, loginPath, http.StatusSeeOther)
}

func RequireUserAccount(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
		w.Header().Set("Pragma", "no-cache")
		w.Header().Set("Expires", "0")

		panelPathVal := r.Context().Value(ctxkeys.PanelPath)
		panelPath, ok := panelPathVal.(string)
		if !ok || panelPath == "" {
			logger.Error("[All] panel path missing or invalid")
			i18n.Error(r.Context(), w, "errors.internal", http.StatusInternalServerError)
			return
		}

		loginPath := panelPath + "/login"
		if r.URL.Path == loginPath || strings.HasPrefix(r.URL.Path, loginPath+"/") {
			next.ServeHTTP(w, r)
			return
		}

		// Load session
		session, err := auth.Store.Get(r, ctxkeys.AuthSessionID)
		if err != nil {
			// A decode error here almost always means the cookie was signed by a
			// different Iridium instance (different secret key) or is otherwise
			// corrupt. Returning a 500 leaves the browser holding an undecodable
			// cookie, so the page never renders and the only escape is manually
			// clearing local storage. Instead, expire the bad cookie and redirect
			// to login so the user can establish a fresh, valid session.
			logger.Warn("[All] Failed to load session, clearing stale cookie: %v", err)
			if session != nil {
				if session.Options == nil {
					session.Options = &sessions.Options{Path: "/"}
				}
				session.Options.MaxAge = -1
				if saveErr := session.Save(r, w); saveErr != nil {
					logger.Error("[All] Failed to clear stale session cookie: %v", saveErr)
				}
			}
			redirectToLogin(w, r, loginPath)
			return
		}

		// Check session not expired
		expires_at, ok := session.Values["expires_at"]
		if !ok {
			redirectToLogin(w, r, loginPath)
			return
		}
		expiresAtUnix, ok := expires_at.(int64)
		if !ok {
			redirectToLogin(w, r, loginPath)
			return
		}
		if expiresAtUnix <= time.Now().Unix() {
			redirectToLogin(w, r, loginPath)
			return
		}

		// Extract user ID from session.
		// Multiple integer types are accepted because gob and json session
		// codecs decode numeric values differently; logging non-standard types
		// surfaces inconsistencies in session write paths. Negative values are
		// treated as an explicit auth failure, not a silent no-op.
		rawUserID := session.Values["user_id"]
		var userID uint
		switch v := rawUserID.(type) {
		case uint:
			userID = v
		case int:
			if v < 0 {
				logger.Warn("[All] negative user_id in session: %d", v)
				redirectToLogin(w, r, loginPath)
				return
			}
			logger.Warn("[All] session user_id stored as int (expected uint): %d", v)
			userID = uint(v)
		case int64:
			if v < 0 {
				logger.Warn("[All] negative user_id in session: %d", v)
				redirectToLogin(w, r, loginPath)
				return
			}
			logger.Warn("[All] session user_id stored as int64 (expected uint): %d", v)
			userID = uint(v)
		default:
			if rawUserID != nil {
				logger.Warn("[All] unexpected user_id type in session: %T", rawUserID)
			}
			redirectToLogin(w, r, loginPath)
			return
		}

		// Load users from factory.
		if user.UserFactory == nil {
			logger.Error("[All] user.UserFactory is not configured")
			i18n.Error(r.Context(), w, "errors.internal", http.StatusInternalServerError)
			return
		}
		userType := user.UserFactory()
		user, err := userType.GetByID(userID)
		if err != nil {
			logger.Warn("[All] User not found (id=%d)", userID)
			redirectToLogin(w, r, loginPath)
			return
		}

		// ---- Attach user to request context ----
		ctx := context.WithValue(r.Context(), ctxkeys.User, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
