package secure

import (
	"context"
	"crypto/subtle"
	"net/http"

	"github.com/google/uuid"
	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
)

func CSRFMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session, _ := auth.Store.Get(r, string(ctxkeys.CSRF))

		token, ok := session.Values["token"].(string)
		if !ok || token == "" {
			token = uuid.New().String()
			session.Values["token"] = token
			session.Save(r, w)
		}

		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions && r.Method != http.MethodTrace {
			requestToken := r.Header.Get("X-CSRF-Token")
			if requestToken == "" {
				http.Error(w, "Invalid CSRF Token", http.StatusForbidden)
				return
			}
			if subtle.ConstantTimeCompare([]byte(requestToken), []byte(token)) != 1 {
				http.Error(w, "Invalid CSRF Token", http.StatusForbidden)
				return
			}
		}

		ctx := context.WithValue(r.Context(), ctxkeys.CSRF, token)
		w.Header().Set("X-CSRF-Token", token)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
