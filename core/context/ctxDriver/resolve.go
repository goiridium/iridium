package ctxDriver

import (
	"net/http"

	"github.com/goiridium/iridium/core/context/ctxBase"
)

// Resolve is basic context wrapped only designed to allow an end
// user to resolve the driver they want to use during an active
// request. Essentinally it allows you to swap your driver live
// request.
type Resolve struct {
	ctxBase.Context
}

func NewResolveContext(w http.ResponseWriter, r *http.Request) *Resolve {
	return &Resolve{
		Context: ctxBase.NewContext(r, w),
	}
}
