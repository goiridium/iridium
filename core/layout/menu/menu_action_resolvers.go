package menu

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
)

func RegisterMenuResolvers() {
	actions.RegisterActionResolvers[any]()
	// Register default context creation method for panel menu
	bootstrap.RegisterActionContextFactoryAllRoutes[*MenuActionResolvable[*ctxPanel.PanelMenu], *ctxPanel.PanelMenu](
		func(w http.ResponseWriter, r *http.Request, v *MenuActionResolvable[*ctxPanel.PanelMenu]) (*ctxPanel.PanelMenu, error) {
			return &ctxPanel.PanelMenu{
				Context: context.NewContext(r, w),
			}, nil
		},
	)

}
