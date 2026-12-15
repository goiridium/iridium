package middleware

import (
	"net/http"

	"github.com/goiridium/iridium/config"
)

// CORS answers cross-origin requests from the origins in config.AllowedOrigins
// (never "null"), with credentials and the CSRF token header allowed.
func CORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")

		// Check if origin is allowed. "null" is never allowed, even if listed:
		// sandboxed frames, file: pages and some redirects all send it, so it
		// would admit any of them with credentials and the CSRF token header.
		allowed := false
		if origin != "" && origin != "null" {
			for _, o := range config.From(r.Context()).AllowedOrigins {
				if o == origin {
					allowed = true
					break
				}
			}
		}

		w.Header().Add("Vary", "Origin")
		if allowed {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE, PATCH")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-CSRF-Token")
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Access-Control-Expose-Headers", "X-CSRF-Token") // Expose to HTMX
		}

		// Handle preflight
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
