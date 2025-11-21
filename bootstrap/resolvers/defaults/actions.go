package defaults

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context"
)

func actionResolvers() {

	// Context factory for header actions callback on panels.
	bootstrap.RegisterActionContextFactoryAllRoutes[*actions.ActionResolvable[*context.PanelPageContext, *context.PanelPageContext], *context.PanelPageContext](
		func(w http.ResponseWriter, r *http.Request, v *actions.ActionResolvable[*context.PanelPageContext, *context.PanelPageContext]) (*context.PanelPageContext, error) {
			return &context.PanelPageContext{
				Context: context.NewContext(r, w),
			}, nil
		},
	)

	// Context factory for resolvable action -> concrete action
	bootstrap.RegisterContextFactory[*actions.ActionResolvable[*context.PanelPageContext, *context.PanelPageContext], *context.PanelPageContext](
		resolvers.BaseActionResolver, func(w http.ResponseWriter, r *http.Request, v *actions.ActionResolvable[*context.PanelPageContext, *context.PanelPageContext]) (*context.PanelPageContext, error) {
			return &context.PanelPageContext{
				Context: context.NewContext(r, w),
			}, nil
		},
	)

	// Register resolvable -> concrete for panel page context
	actions.RegisterActionResolver[*context.PanelPageContext]()
}
