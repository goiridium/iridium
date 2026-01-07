package menu

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context"
)

func RegisterMenuResolvers() {
	actions.RegisterActionResolver[*context.PanelMenu]()
	// Register default context creation method for panel menu
	bootstrap.RegisterActionContextFactoryAllRoutes[*MenuActionResolvable[*context.PanelMenu], *context.PanelMenu](
		func(w http.ResponseWriter, r *http.Request, v *MenuActionResolvable[*context.PanelMenu]) (*context.PanelMenu, error) {
			return &context.PanelMenu{
				Context: context.NewContext(r, w),
			}, nil
		},
	)

}
