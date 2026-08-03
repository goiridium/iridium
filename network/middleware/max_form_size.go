package middleware

import (
	"net/http"

	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/i18n"
)

// MaxRequestBodySize We replace the body with a limited version with a cap of MaxMultiPartFormSizeBytes
// This applies to every request to be strict. You can remove or adjust this middleware as required.
func MaxRequestBodySize(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// This check is only for honest users (or non-chunked requests)
		if r.ContentLength > config.Config.MaxMultiPartFormSizeBytes {
			i18n.Error(r.Context(), w, "errors.request_too_large", http.StatusRequestEntityTooLarge)
			return
		}

		// Hard limit the body. When parsing a form, if it's too large, you'll get an error.
		// Naughty users are prevented from lying to you.
		r.Body = http.MaxBytesReader(w, r.Body, config.Config.MaxMultiPartFormSizeBytes)
		next.ServeHTTP(w, r)
	})
}
