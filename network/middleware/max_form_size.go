package middleware

import (
	"net/http"

	"github.com/iridiumgo/iridium/config"
)

// MaxRequestBodySize We replace the body with a limited version with a cap of MaxMultiPartFormSizeBytes
// This applies to every request to be strict. You can remove or adjust this middleware as required.
func MaxRequestBodySize(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, config.Config.MaxMultiPartFormSizeBytes)
		next.ServeHTTP(w, r)
	})
}
