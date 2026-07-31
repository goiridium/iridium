package middleware

import (
	"context"
	"crypto/subtle"
	"net/http"

	"github.com/google/uuid"
	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/core/logger"
)

func CSRFMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := string(ctxkeys.CSRF)

		session, err := auth.Store.Get(r, key)
		if err != nil {
			logger.Warn("CSRF: session decode error: %v", err)
		}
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

		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions, http.MethodTrace:
			// skip CSRF check
		default:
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
