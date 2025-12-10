package middleware

import (
	"net/http"

	"github.com/iridiumgo/iridium/config"
)

func MaxRequestBodySize(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.MaxBytesReader(w, r.Body, config.Config.MaxMultiPartFormSizeBytes)
		next.ServeHTTP(w, r)
	})
}
