package panel

import (
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/layout/menu"
	"github.com/iridiumgo/iridium/network/routes"
)

func NewUserMenu() *menu.MenuResolvable[*context.PanelMenu] {
	return menu.NewMenuResolvable[*context.PanelMenu]()
}

func NewMenuAction(name string) *menu.MenuActionResolvable[*context.PanelMenu] {
	return menu.NewResolvableMenuAction[*context.PanelMenu](name)
}

func NewHeaderAction(name string) *actions.ActionResolvable[*context.Action, *context.Action] {
	a := actions.NewActionResolvableDisparate[*context.Action, *context.Action](name)
	return a.SetRoutePrefix(routes.DefaultHeaderActionsPrefix)
}
