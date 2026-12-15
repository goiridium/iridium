package form

import (
	"context"

	"github.com/goiridium/iridium/core/context/ctxbase"
)

// requestContext is the context of the request base serves, which a file
// driver or store is given, or context.Background() outside a request.
func requestContext(base *ctxbase.Context) context.Context {
	if base != nil && base.Request != nil {
		return base.Request.Context()
	}
	return context.Background()
}
