package panel

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/context/ctxaction"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/layout/menu"
	"github.com/goiridium/iridium/network/routes"
)

func NewUserMenu() *menu.MenuResolvable[*ctxpanel.PanelMenu, any] {
	return menu.New[*ctxpanel.PanelMenu, any]()
}

// MenuAction is an entry of the panel's user menu or top bar menu.
type MenuAction = actions.MenuActionResolvable[*ctxpanel.PanelMenu, any]

// HeaderAction is an action in the panel's header (HeaderActions).
type HeaderAction = actions.ActionResolvable[*ctxaction.Action, *ctxaction.Action, any]

// NewMenuAction returns an entry for the panel's user menu or top bar menu.
func NewMenuAction(name string) *MenuAction {
	return actions.NewMenuAction[*ctxpanel.PanelMenu, any](name)
}

// NewHeaderAction builds an action for the panel's header (HeaderActions). It
// resolves with resolvers.ActionResolver, as a page's header actions do. The
// name, slugified, is also the action's route slug (/header-actions/<slug>:
// lower case, spaces and underscores as dashes, other punctuation dropped);
// give the button its text with Label.
func NewHeaderAction(name string) *HeaderAction {
	return actions.NewActionResolvableDisparate[*ctxaction.Action, *ctxaction.Action, any](name, resolvers.ActionResolver, routes.DefaultHeaderActionsPrefix)
}
