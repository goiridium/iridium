package middleware

import (
	"context"
	"crypto/subtle"
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/sessions"
	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/i18n"
)

func configureCSRFCookie(sessionOptions *sessions.Options, request *http.Request) {
	if sessionOptions == nil || config.Config == nil {
		return
	}
	if config.Config.CookiePath != "" {
		sessionOptions.Path = config.Config.CookiePath
	}
	if config.Config.CookieDomain != "" {
		sessionOptions.Domain = config.Config.CookieDomain
	}
	sessionOptions.HttpOnly = config.Config.GetCookieHTTPOnly()
	sessionOptions.Secure = config.Config.GetCookieSecureForRequest(request)
	sessionOptions.SameSite = config.Config.GetCookieSameSite()
}

func CSRFMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := string(ctxkeys.CSRF)

		session, err := auth.Store.Get(r, key)
		if err != nil {
			logger.Warn("CSRF: session decode error: %v", err)
		}
		if session == nil {
			i18n.Error(r.Context(), w, "errors.internal", http.StatusInternalServerError)
			return
		}
		configureCSRFCookie(session.Options, r)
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
