package secure

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
)

func CSRFMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session, _ := auth.Store.Get(r, string(ctxkeys.CSRF))

		// 1. Get or Generate Token
		token, ok := session.Values["token"].(string)
		if !ok || token == "" {
			token = uuid.New().String()
			session.Values["token"] = token
			session.Save(r, w)
		}

		// 2. Validate on state-changing requests
		if r.Method == "POST" || r.Method == "PUT" || r.Method == "DELETE" {
			requestToken := r.Header.Get("X-CSRF-Token")
			if requestToken == "" || requestToken != token {
				http.Error(w, "Invalid CSRF Token", http.StatusForbidden)
				return
			}
		}

		// 3. Set a cookie or header so HTMX can find it
		w.Header().Set("X-CSRF-Token", token)
		next.ServeHTTP(w, r)
	})
}
