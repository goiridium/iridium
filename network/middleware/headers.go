package middleware

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net/http"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/report"
	"github.com/goiridium/iridium/i18n"
)

// SecurityHeaders sends the security headers every panel should have, apart
// from a Content-Security-Policy: framing only by the same origin
// (X-Frame-Options, against clickjacking), no MIME sniffing, a strict
// referrer policy, a same-origin opener, no camera, microphone or
// geolocation, and HSTS in production. It works with the regular Alpine
// build; SecurityHeadersCSP sends the same headers plus a CSP for
// CSPMode.
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		setSecurityHeaders(config.From(r.Context()), w.Header())
		next.ServeHTTP(w, r)
	})
}

// SecurityHeadersCSP sends the SecurityHeaders set and gives every
// request a nonce. With config.CSPMode on it also sends the
// Content-Security-Policy CSPMode needs: CSPMode doesn't work without this
// middleware (htmx refuses to run without the page's nonce). With CSPMode off
// no policy is sent, since the regular Alpine build evaluates expressions the
// policy forbids.
func SecurityHeadersCSP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nonce, err := newNonce()
		if err != nil {
			report.Errorf(r, "making the page's nonce failed: %w", err)
			i18n.Error(r.Context(), w, "errors.internal", http.StatusInternalServerError)
			return
		}
		ctx := context.WithValue(r.Context(), ctxkeys.NonceKey, nonce)

		cfg := config.From(r.Context())
		if cfg.CSPMode {
			w.Header().Set("Content-Security-Policy", ContentSecurityPolicy(nonce))
		}
		w.Header().Add("Vary", "HX-Request-Type")
		setSecurityHeaders(cfg, w.Header())

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// ContentSecurityPolicy is the policy SecurityHeadersCSP sends in
// CSPMode. Scripts must come from this site or carry the page's nonce, so a
// script in swapped HTML from another site doesn't run (without
// 'strict-dynamic', a script htmx re-creates isn't trusted for being created
// by a trusted script). Style elements need the nonce too; style attributes
// are allowed, since Iridium's views and its charts set them.
func ContentSecurityPolicy(nonce string) string {
	return fmt.Sprintf(
		"default-src 'self'; script-src 'self' 'nonce-%[1]s'; connect-src 'self'; style-src 'self' 'nonce-%[1]s'; style-src-attr 'unsafe-inline'; img-src 'self' data:; font-src 'self'; base-uri 'self'; form-action 'self'; frame-ancestors 'self'; object-src 'none';",
		nonce,
	)
}

func setSecurityHeaders(cfg *config.IridiumConfig, header http.Header) {
	header.Set("X-Frame-Options", "SAMEORIGIN")
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("X-XSS-Protection", "0")
	header.Set("Referrer-Policy", "strict-origin-when-cross-origin")
	header.Set("Cross-Origin-Opener-Policy", "same-origin")
	header.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")

	if cfg.IsProduction() {
		header.Set("Strict-Transport-Security", cfg.GetStrictTransportSecurity())
	}
}

func newNonce() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("could not generate random nonce: %v", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
