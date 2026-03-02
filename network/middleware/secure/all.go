package secure

import "net/http"

func Auth(next http.Handler) http.Handler {
	handler := RecoveryMiddleware(next)

	handler = SecurityHeadersMiddleware(handler)

	handler = CSRFMiddleware(handler)

	handler = CORSMiddleware(handler)

	handler = MaxRequestBodySize(handler)

	handler = RequireUserAccount(handler)

	handler = CSP(handler)

	return handler
}
