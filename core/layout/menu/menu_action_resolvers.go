package menu

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context"
)

func RegisterMenuResolvers() {
	actions.RegisterActionResolver[*context.PanelMenuContext]()
	// Register default context creation method for panel menu
	bootstrap.RegisterActionContextFactoryAllRoutes[*MenuActionResolvable[*context.PanelMenuContext], *context.PanelMenuContext](
		func(w http.ResponseWriter, r *http.Request, v *MenuActionResolvable[*context.PanelMenuContext]) (*context.PanelMenuContext, error) {
			return &context.PanelMenuContext{
				Context: context.NewContext(r, w),
			}, nil
		},
	)

}
