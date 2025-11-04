package middleware

import (
	httpContext "context"
	"net/http"
	"strings"

	"github.com/gorilla/sessions"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/core/driver/database"
	"github.com/iridiumgo/iridium/core/logger"
)

// var store = sessions.NewCookieStore([]byte(os.Getenv("SESSION_KEY")))
var store = sessions.NewCookieStore([]byte("LMAOO"))

func RequireAuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		logger.Error("request path %s", r.URL.Path)
		panelPath := r.Context().Value(ctxkeys.PanelPath)
		if panelPath == nil {
			next.ServeHTTP(w, r)
			return
		}
		panelPathStr := panelPath.(string)
		if strings.HasPrefix("login", r.URL.Path) || strings.HasPrefix("/login", r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}

		// Get the session
		session, err := store.Get(r, "iridium-session")
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		// Check if user_id exists in session
		userID, ok := session.Values["user_id"].(string)
		if !ok || userID == "" {
			// Not authenticated → redirect to login
			http.Redirect(w, r, panelPathStr+"/login", http.StatusSeeOther)
			return
		}

		// Load user from DB (adjust type as needed)
		var user context.DefaultUser
		err = database.DB.First(&user, "id = ?", userID).Error
		if err != nil {
			// Session exists but user not found → redirect to login
			http.Redirect(w, r, panelPathStr+"/login", http.StatusSeeOther)
			return
		}

		// Create Iridium context for this request
		ctx := context.NewContext(r, w)
		ctx.Authorization.CurrentUser = &user

		// Store the context in the request
		r = r.WithContext(httpContext.WithValue(r.Context(), "iridium_ctx", ctx))

		// Call next handler
		next.ServeHTTP(w, r)
	})
}
