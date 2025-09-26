package defaults

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	iridiumContext "github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/layout/menu"
)

func fields() {
	bootstrap.RegisterContextResolver[*components.ButtonResolvable[*iridiumContext.ActionContext], *components.ButtonConcrete, *iridiumContext.ActionContext](
		resolvers.ButtonResolver,
		func(ctx *iridiumContext.ActionContext, v *components.ButtonResolvable[*iridiumContext.ActionContext]) (*components.ButtonConcrete, error) {
			return v.ResolveToConcrete(ctx), nil
		},
	)
	bootstrap.RegisterContextFactory[*components.ButtonResolvable[*iridiumContext.ActionContext], *iridiumContext.ActionContext](
		resolvers.ButtonResolver,
		func(w http.ResponseWriter, r *http.Request, _ *components.ButtonResolvable[*iridiumContext.ActionContext]) (*iridiumContext.ActionContext, error) {
			return iridiumContext.NewActionContext(r, w), nil
		},
	)

	bootstrap.RegisterContextResolver[*menu.MenuResolvable[*iridiumContext.ActionContext], *menu.MenuConcrete, *iridiumContext.ActionContext](
		resolvers.MenuResolver,
		func(ctx *iridiumContext.ActionContext, v *menu.MenuResolvable[*iridiumContext.ActionContext]) (*menu.MenuConcrete, error) {
			return v.ResolveToConcrete(ctx), nil
		},
	)
	bootstrap.RegisterContextFactory[*menu.MenuResolvable[*iridiumContext.ActionContext], *iridiumContext.ActionContext](
		resolvers.MenuResolver,
		func(w http.ResponseWriter, r *http.Request, _ *menu.MenuResolvable[*iridiumContext.ActionContext]) (*iridiumContext.ActionContext, error) {
			return iridiumContext.NewActionContext(r, w), nil
		},
	)

}
