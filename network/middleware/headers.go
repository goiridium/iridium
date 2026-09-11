package middleware

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net/http"

	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/i18n"
)

const cspNonceHeader = "X-Iridium-CSP-Nonce"

func SecurityHeadersMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nonce, err := newNonce()
		if err != nil {
			i18n.Error(r.Context(), w, "errors.internal", http.StatusInternalServerError)
			return
		}
		ctx := context.WithValue(r.Context(), ctxkeys.NonceKey, nonce)

		w.Header().Set("Content-Security-Policy", fmt.Sprintf(
			"default-src 'self'; script-src 'nonce-%s' 'strict-dynamic'; connect-src 'self'; style-src 'self'; style-src-attr 'unsafe-inline'; img-src 'self' data:; font-src 'self'; base-uri 'self'; form-action 'self'; frame-ancestors 'self'; object-src 'none';",
			nonce,
		))
		// HTMX fragment responses do not expose Content-Security-Policy through
		// Fetch. Give the CSP client enough trusted, same-origin information to
		// replace the fragment nonce with the nonce of the current document.
		w.Header().Set(cspNonceHeader, nonce)
		w.Header().Add("Vary", "HX-Request-Type")

		w.Header().Set("X-Frame-Options", "SAMEORIGIN")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-XSS-Protection", "0")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Cross-Origin-Opener-Policy", "same-origin")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")

		if config.Config.IsProduction() {
			w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains; preload")
		}

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func newNonce() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("could not generate random nonce: %v", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
