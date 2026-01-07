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
	bootstrap.RegisterActionContextFactoryAllRoutes[*actions.ActionResolvable[*context.PanelPage, *context.PanelPage], *context.PanelPage](
		func(w http.ResponseWriter, r *http.Request, v *actions.ActionResolvable[*context.PanelPage, *context.PanelPage]) (*context.PanelPage, error) {
			return &context.PanelPage{
				Context: context.NewContext(r, w),
			}, nil
		},
	)

	// Context factory for resolvable action -> concrete action
	bootstrap.RegisterContextFactory[*actions.ActionResolvable[*context.PanelPage, *context.PanelPage], *context.PanelPage](
		resolvers.BaseActionResolver, func(w http.ResponseWriter, r *http.Request, v *actions.ActionResolvable[*context.PanelPage, *context.PanelPage]) (*context.PanelPage, error) {
			return &context.PanelPage{
				Context: context.NewContext(r, w),
			}, nil
		},
	)

	// Register resolvable -> concrete for panel page context
	actions.RegisterActionResolver[*context.PanelPage]()
}
