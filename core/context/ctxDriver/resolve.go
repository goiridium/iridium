package ctxDriver

import (
	"net/http"

	"github.com/iridiumgo/iridium/core/context"
)

// Resolve is basic context wrapped only designed to allow an end
// user to resolve the driver they want to use during an active
// request. Essentinally it allows you to swap your driver live
// request.
type Resolve struct {
	context.Context
}

func NewResolveContext(w http.ResponseWriter, r *http.Request) *Resolve {
	return &Resolve{
		Context: context.NewContext(r, w),
	}
}
