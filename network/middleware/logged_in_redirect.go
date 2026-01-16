package middleware

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/core/logger"
)

func LoginPageMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// get the session
		session, err := auth.Store.Get(r, "iridium-session")
		if err != nil {
			logger.Error("[LoginPage] Failed to get session: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		panelPath := r.Context().Value(ctxkeys.PanelPath)
		if panelPath == nil {
			next.ServeHTTP(w, r)
			return
		}
		panelPathStr := panelPath.(string)
		// If logged in, redirect to panel route
		if userID, ok := session.Values["user_id"].(uint); ok && userID != 0 {
			logger.Debug("[LoginPage] User %d already logged in. Redirecting to /"+panelPathStr, userID)
			http.Redirect(w, r, panelPathStr, http.StatusSeeOther)
			return
		}

		// Not logged in → continue to login page
		next.ServeHTTP(w, r)
	})
}
