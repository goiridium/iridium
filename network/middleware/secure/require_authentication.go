package secure

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/core/logger"
)

func RequireUserAccount(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
		w.Header().Set("Pragma", "no-cache")
		w.Header().Set("Expires", "0")

		panelPathVal := r.Context().Value(ctxkeys.PanelPath)
		panelPath, ok := panelPathVal.(string)
		if !ok || panelPath == "" {
			logger.Error("[All] panel path missing or invalid")
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		loginPath := panelPath + "/login"
		if r.URL.Path == loginPath || strings.HasPrefix(r.URL.Path, loginPath+"/") {
			next.ServeHTTP(w, r)
			return
		}

		// Load session
		session, err := auth.Store.Get(r, ctxkeys.AuthSessionId)
		if err != nil {
			logger.Error("[All] Failed to load session: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		// Check session not expired
		expires_at, ok := session.Values["expires_at"]
		if !ok {
			http.Error(w, "Session expired. Please refresh the page.", http.StatusUnauthorized)
			return
		}
		expiresAtUnix, ok := expires_at.(int64)
		if !ok {
			http.Error(w, "Session expired. Please refresh the page.", http.StatusUnauthorized)
			return
		}
		if expiresAtUnix <= time.Now().Unix() {
			http.Error(w, "Session expired. Please refresh the page.", http.StatusUnauthorized)
			return
		}

		// Extract user ID from session
		var userID uint
		switch v := session.Values["user_id"].(type) {
		case uint:
			userID = v
		case int:
			if v > 0 {
				userID = uint(v)
			}
		case int64:
			if v > 0 {
				userID = uint(v)
			}
		default:
			http.Redirect(w, r, loginPath, http.StatusSeeOther)
			return
		}

		if userID == 0 {
			http.Redirect(w, r, loginPath, http.StatusSeeOther)
			return
		}

		// ---- Load user from DB ----
		userType := auth.UserFactory()
		user, err := userType.GetById(userID)
		if err != nil {
			logger.Warn("[All] User not found (id=%d)", userID)
			http.Redirect(w, r, loginPath, http.StatusSeeOther)
			return
		}

		// ---- Attach user to request context ----
		ctx := context.WithValue(r.Context(), ctxkeys.User, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
