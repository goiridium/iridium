package panel

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/context/ctxAction"
	"github.com/goiridium/iridium/core/context/ctxPanel"
	"github.com/goiridium/iridium/core/layout/menu"
	"github.com/goiridium/iridium/network/routes"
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
