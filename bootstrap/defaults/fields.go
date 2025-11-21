package defaults

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/blocks"
	iridiumContext "github.com/iridiumgo/iridium/core/context"
)

func fields() {
	bootstrap.RegisterContextResolver[*blocks.ButtonResolvable[*iridiumContext.ActionContext], *blocks.ButtonConcrete, *iridiumContext.ActionContext](
		resolvers.ButtonResolver,
		func(ctx *iridiumContext.ActionContext, v *blocks.ButtonResolvable[*iridiumContext.ActionContext]) (*blocks.ButtonConcrete, error) {
			return v.ResolveToConcrete(ctx), nil
		},
	)
	bootstrap.RegisterContextFactory[*blocks.ButtonResolvable[*iridiumContext.ActionContext], *iridiumContext.ActionContext](
		resolvers.ButtonResolver,
		func(w http.ResponseWriter, r *http.Request, _ *blocks.ButtonResolvable[*iridiumContext.ActionContext]) (*iridiumContext.ActionContext, error) {
			return iridiumContext.NewActionContext(r, w), nil
		},
	)

	// bootstrap.RegisterContextResolver[*menu.MenuResolvable[*iridiumContext.ActionContext], *menu.MenuConcrete, *iridiumContext.ActionContext](
	// 	resolvers.MenuResolver,
	// 	func(ctx *iridiumContext.ActionContext, v *menu.MenuResolvable[*iridiumContext.ActionContext]) (*menu.MenuConcrete, error) {
	// 		return v.ResolveToConcrete(ctx), nil
	// 	},
	// )
	// bootstrap.RegisterContextFactory[*menu.MenuResolvable[*iridiumContext.ActionContext], *iridiumContext.ActionContext](
	// 	resolvers.MenuResolver,
	// 	func(w http.ResponseWriter, r *http.Request, _ *menu.MenuResolvable[*iridiumContext.ActionContext]) (*iridiumContext.ActionContext, error) {
	// 		return iridiumContext.NewActionContext(r, w), nil
	// 	},
	// )

}
