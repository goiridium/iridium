package panel

import (
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/layout/menu"
)

func NewUserMenu() *menu.MenuResolvable[*context.PanelMenuContext] {
	return menu.NewMenuResolvable[*context.PanelMenuContext]()
}

func NewMenuAction(name string) *actions.ActionResolvable[*context.PanelMenuContext] {
	return actions.NewActionResolvable[*context.PanelMenuContext](name)
}
