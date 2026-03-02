package secure

import "net/http"

func All(next http.Handler) http.Handler {
	handler := RecoveryMiddleware(next)

	handler = SecurityHeadersMiddleware(handler)

	handler = CORSMiddleware(handler)

	handler = CSRFMiddleware(handler)
	
	handler = MaxRequestBodySize(handler)

	handler = RequireUserAccount(handler)

	handler = CSP(handler)

	return handler
}
