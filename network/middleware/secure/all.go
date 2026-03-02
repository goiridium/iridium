package secure

import "net/http"

func Auth(next http.Handler) http.Handler {
	// 1. Recovery (Outermost: Catch panics from ANY other middleware)
	handler := RecoveryMiddleware(next)

	// 2. Request ID & Logging (So every log line has a trace ID)
	handler = RequestIDMiddleware(handler)

	// 3. Rate Limiting (Reject bad traffic before doing expensive work)
	handler = RateLimitMiddleware(handler)

	// 4. Security Headers (Set X-Frame, CSP, etc.)
	handler = SecurityHeadersMiddleware(handler)

	// 5. Cookie Encryption (Decrypt incoming / Encrypt outgoing)
	handler = EncryptCookieMiddleware(handler)

	// 6. CSRF (Innermost: Only runs if the request survived the above)
	handler = CSRFMiddleware(handler)

	return handler
}
