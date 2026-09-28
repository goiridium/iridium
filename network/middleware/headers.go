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

// SecurityHeaders sends the security headers every panel should have, apart
// from a Content-Security-Policy: framing only by the same origin
// (X-Frame-Options, against clickjacking), no MIME sniffing, a strict
// referrer policy, a same-origin opener, no camera, microphone or
// geolocation, and HSTS in production. It works with the regular Alpine
// build; SecurityHeadersMiddleware sends the same headers plus a CSP for
// CSPMode.
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		setSecurityHeaders(w.Header())
		next.ServeHTTP(w, r)
	})
}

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
		w.Header().Add("Vary", "HX-Request-Type")
		setSecurityHeaders(w.Header())

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func setSecurityHeaders(header http.Header) {
	header.Set("X-Frame-Options", "SAMEORIGIN")
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("X-XSS-Protection", "0")
	header.Set("Referrer-Policy", "strict-origin-when-cross-origin")
	header.Set("Cross-Origin-Opener-Policy", "same-origin")
	header.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")

	if config.Config.IsProduction() {
		header.Set("Strict-Transport-Security", config.Config.GetStrictTransportSecurity())
	}
}

func newNonce() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("could not generate random nonce: %v", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
