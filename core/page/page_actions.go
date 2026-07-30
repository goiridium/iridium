package page

import (
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/network/routes"
)

func NewHeaderActionResolvable[T core.Model](name string) *actions.ActionResolvable[*ctxPanel.PanelPage, *ctxPanel.PanelPage, T] {
	actions.RegisterPageHeaderAction[T]()
	return actions.NewActionResolvable[*ctxPanel.PanelPage, T](name, resolvers.ActionResolver, routes.DefaultHeaderActionsPrefix)
}

func NewHeaderRecordActionResolvable[T core.Model](name string, d ...driver.IDriver[T]) *actions.ActionResolvable[*ctxPanel.PanelPageRecord[T], *ctxPanel.PanelPageRecord[T], T] {
	actions.RegisterPageHeaderRecordAction[T]()
	return actions.NewRecordActionResolvableDisparate[*ctxPanel.PanelPageRecord[T], *ctxPanel.PanelPageRecord[T], T](name, resolvers.ActionResolverRecordAction, routes.DefaultHeaderActionsPrefix, d...)
}
