package secure

import (
	"net/http"

	"github.com/iridiumgo/iridium/core/tools"
)

func All(next http.Handler) http.Handler {
	return tools.ChainHandlers(
		next,
		RecoveryMiddleware,
		SecurityHeadersMiddleware,
		CORSMiddleware,
		CSRFMiddleware,
		MaxRequestBodySize,
		RequireUserAccount,
		CSP,
	)
}
