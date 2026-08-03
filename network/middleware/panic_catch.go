package middleware

import (
	"net/http"
	"runtime/debug"

	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/i18n"
)

func RecoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				logger.Error("CRITICAL PANIC RECOVERED - %v\n%s", err, debug.Stack())
				i18n.Error(r.Context(), w, "errors.internal", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
