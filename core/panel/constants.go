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
	return actions.NewMenuActionResolvable[*ctxPanel.PanelMenu, any](name)
}

// NewHeaderAction builds an action for the panel's header (HeaderActions). It
// resolves with resolvers.ActionResolver, as a page's header actions do. The
// name is also the action's route slug (/header-actions/<slug>, any letters
// kept); give the button its text with Label.
func NewHeaderAction(name string) *actions.ActionResolvable[*ctxAction.Action, *ctxAction.Action, any] {
	return actions.NewActionResolvableDisparate[*ctxAction.Action, *ctxAction.Action, any](name, resolvers.ActionResolver, routes.DefaultHeaderActionsPrefix)
}
