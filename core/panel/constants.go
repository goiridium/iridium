package panel

import (
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context/ctxAction"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/layout/menu"
	"github.com/iridiumgo/iridium/network/routes"
)

func NewUserMenu() *menu.MenuResolvable[*ctxPanel.PanelMenu, any] {
	return menu.NewMenuResolvable[*ctxPanel.PanelMenu, any]()
}

func NewMenuAction(name string) *actions.MenuActionResolvable[*ctxPanel.PanelMenu, any] {
	return actions.NewResolvableMenuAction[*ctxPanel.PanelMenu, any](name)
}

func NewHeaderAction(name string) *actions.ActionResolvable[*ctxAction.Action, *ctxAction.Action, any] {
	return actions.NewActionResolvableDisparate[*ctxAction.Action, *ctxAction.Action, any](name, resolvers.ActionResolver, routes.DefaultHeaderActionsPrefix) // TODO - double check that resolver!
}
