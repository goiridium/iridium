package factories

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context"
)

/*
	These contexts are always resolved the same way, so we register them for our actions on all routes.

You can still override these defaults contexts by registering again for a specific route as when resolving
and firing an action, we first check for a dedicated context factory by the route, and if none exists, we
fall back to a general (all paths) context factory.
*/
func registerDefaultActionCtxFactories() {
	bootstrap.RegisterActionContextFactoryAllRoutes[*actions.ActionResolvable[*context.ActionContext, *context.ActionContext], *context.ActionContext](
		func(w http.ResponseWriter, r *http.Request, v *actions.ActionResolvable[*context.ActionContext, *context.ActionContext]) (*context.ActionContext, error) {
			return &context.ActionContext{
				Context: context.NewContext(r, w),
			}, nil
		},
	)
}
