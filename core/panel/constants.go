package panel

import (
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/layout/menu"
	"github.com/iridiumgo/iridium/network/routes"
)

func NewUserMenu() *menu.MenuResolvable[*context.PanelMenuContext] {
	return menu.NewMenuResolvable[*context.PanelMenuContext]()
}

func NewMenuAction(name string) *menu.MenuActionResolvable[*context.PanelMenuContext] {
	return menu.NewResolvableMenuAction[*context.PanelMenuContext](name)
}

func NewHeaderAction(name string) *actions.ActionResolvable[*context.ActionContext, *context.ActionContext] {
	a := actions.NewActionResolvableDisparate[*context.ActionContext, *context.ActionContext](name)
	return a.SetRoutePrefix(routes.DefaultHeaderActionsPrefix)
}
