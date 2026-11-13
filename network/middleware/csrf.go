package middleware

import (
	"context"
	"crypto/subtle"
	"net/http"

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/i18n"
	"github.com/google/uuid"
	"github.com/gorilla/sessions"
)

// configureCSRFCookie gives the CSRF cookie the options every Iridium cookie
// uses (config.CookieOptions), keeping the store's lifetime, so that
// DestroyCSRFToken deletes the same cookie.
func configureCSRFCookie(session *sessions.Session, request *http.Request) {
	if config.Config == nil {
		return
	}
	maxAge := 0
	if session.Options != nil {
		maxAge = session.Options.MaxAge
	}
	session.Options = config.Config.CookieOptions(request, maxAge)
}

// CSRF issues each browser a CSRF token and refuses a state-changing request
// that doesn't send it back.
func CSRF(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := config.Config.CSRFCookieName()

		session, err := auth.Store.Get(r, key)
		if err != nil {
			logger.Warn("CSRF: session decode error: %v", err)
		}
		if session == nil {
			i18n.Error(r.Context(), w, "errors.internal", http.StatusInternalServerError)
			return
		}
		configureCSRFCookie(session, r)
		issue := func() string {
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
			if token = issue(); token == "" {
				return
			}
		}

		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions, http.MethodTrace:
			// skip CSRF check
		default:
			requestToken := r.Header.Get("X-CSRF-Token")
			if requestToken == "" {
				i18n.Error(r.Context(), w, "errors.csrf_invalid", http.StatusForbidden)
				return
			}
			if subtle.ConstantTimeCompare([]byte(requestToken), []byte(token)) != 1 {
				i18n.Error(r.Context(), w, "errors.csrf_invalid", http.StatusForbidden)
				return
			}
			// The token lives for the session and is replaced on login and
			// logout. Rotating it on every request would make concurrent
			// requests from one page reject each other, and an aborted request
			// would leave the browser holding a token the server discarded.
		}

		ctx := context.WithValue(r.Context(), ctxkeys.CSRF, token)
		w.Header().Set("X-CSRF-Token", token)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
