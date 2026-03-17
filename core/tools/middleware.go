package tools

import "net/http"

// ChainHandlers will wrap http.handlers in the order provided by the variadic mws.
func ChainHandlers(baseHandler http.Handler, mws ...func(http.Handler) http.Handler) http.Handler {
	handler := baseHandler
	for i := len(mws) - 1; i >= 0; i-- {
		handler = mws[i](handler)
	}
	return handler
}
