package defaults

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/blocks"
	iridiumContext "github.com/iridiumgo/iridium/core/context/ctxAction"
)

func fields() {
	bootstrap.RegisterContextResolver[*blocks.ButtonResolvable[*iridiumContext.Action], *blocks.ButtonConcrete, *iridiumContext.Action](
		resolvers.ButtonResolver,
		func(ctx *iridiumContext.Action, v *blocks.ButtonResolvable[*iridiumContext.Action]) (*blocks.ButtonConcrete, error) {
			return v.ResolveToConcrete(ctx), nil
		},
	)
	bootstrap.RegisterContextFactory[*blocks.ButtonResolvable[*iridiumContext.Action], *iridiumContext.Action](
		resolvers.ButtonResolver,
		func(w http.ResponseWriter, r *http.Request, _ *blocks.ButtonResolvable[*iridiumContext.Action]) (*iridiumContext.Action, error) {
			return iridiumContext.NewActionContext(r, w), nil
		},
	)
}
