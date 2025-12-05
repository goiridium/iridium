package util

import "net/http"

func ChainHandlers(baseHandler http.Handler, mws ...func(http.Handler) http.Handler) http.Handler {
	handler := baseHandler
	for i := len(mws) - 1; i >= 0; i-- {
		handler = mws[i](handler)
	}
	return handler
}
