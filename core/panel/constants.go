package panel

import (
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/layout/menu"
)

func NewUserMenu() *menu.MenuResolvable[*context.PanelMenuContext] {
	return menu.NewMenuResolvable[*context.PanelMenuContext]()
}

func NewMenuAction(name string) *menu.MenuActionResolvable[*context.PanelMenuContext] {
	return menu.NewResolvableMenuAction[*context.PanelMenuContext](name)
}
