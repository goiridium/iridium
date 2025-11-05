package middleware

import (
	httpContext "context"
	"net/http"
	"strings"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/core/driver/database"
	"github.com/iridiumgo/iridium/core/logger"
)

// TODO - need to cache the local user object per request to prevent each request hitting the DB.
func RequireAuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		logger.Debug("[Auth] Incoming request: %s %s", r.Method, r.URL.Path)

		panelPath := r.Context().Value(ctxkeys.PanelPath)
		if panelPath == nil {
			logger.Debug("[Auth] No panel path found in context — skipping auth middleware.")
			next.ServeHTTP(w, r)
			return
		}

		panelPathStr := panelPath.(string)
		logger.Debug("[Auth] Panel path: %s", panelPathStr)

		if strings.HasPrefix(r.URL.Path, "login") || strings.HasPrefix(r.URL.Path, "/login") {
			logger.Debug("[Auth] Login route detected, skipping auth check.")
			next.ServeHTTP(w, r)
			return
		}

		// Get the session
		session, err := core.Store.Get(r, "iridium-session")
		if err != nil {
			logger.Error("[Auth] Failed to get session: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		logger.Debug("[Auth] Session retrieved successfully.")

		// Check if user_id exists in session
		userID, ok := session.Values["user_id"].(uint)
		if !ok || userID == 0 {
			logger.Debug("[Auth] No user_id in session or empty value. Redirecting to login.")
			http.Redirect(w, r, panelPathStr+"/login", http.StatusSeeOther)
			return
		}
		logger.Debug("[Auth] Found user_id in session: %s", userID)

		// Load user from DB
		var user context.DefaultUser
		err = database.DB.First(&user, "id = ?", userID).Error
		if err != nil {
			logger.Warn("[Auth] User not found in database for id=%s. Redirecting to login.", userID)
			http.Redirect(w, r, panelPathStr+"/login", http.StatusSeeOther)
			return
		}
		logger.Debug("[Auth] User loaded from database: ID=%d, Email=%s", user.Id, user.Email)

		// Create Iridium context for this request
		ctx := context.NewContext(r, w)
		ctx.Authorization.CurrentUser = &user
		logger.Debug("[Auth] Iridium context created with current user.")

		// Store the context in the request
		r = r.WithContext(httpContext.WithValue(r.Context(), "iridium_ctx", ctx))
		logger.Debug("[Auth] Iridium context stored in request context.")

		// Call next handler
		logger.Debug("[Auth] Passing control to next handler.")
		next.ServeHTTP(w, r)
		logger.Debug("[Auth] Request completed successfully.")
	})
}
