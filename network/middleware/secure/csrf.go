package secure

import (
	"context"
	"crypto/subtle"
	"net/http"

	"github.com/google/uuid"
	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
)

/*

HEADERS AREN'T BEING SET AT ALL!! LOOK AT THE RESPONSE IN CHROME! NON OF THE SECURE HEADERS

*/

func CSRFMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := string(ctxkeys.CSRF)

		session, _ := auth.Store.Get(r, key)
		rotate := func() string {
			t := uuid.New().String()
			session.Values[key] = t
			if err := session.Save(r, w); err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return ""
			}
			return t
		}

		token, ok := session.Values[key].(string)
		if !ok || token == "" {
			if token = rotate(); token == "" {
				return
			}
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
			if token = rotate(); token == "" {
				return
			}
		}

		ctx := context.WithValue(r.Context(), ctxkeys.CSRF, token)
		w.Header().Set("X-CSRF-Token", token)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
