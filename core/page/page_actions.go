package page

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/context/ctxPanel"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/network/routes"
)

// HeaderAction is an action in a page's header.
type HeaderAction[T core.Model] = actions.ActionResolvable[*ctxPanel.PanelPage, *ctxPanel.PanelPage, T]

// HeaderRecordAction is an action in a record page's header: its callback gets
// the page's record.
type HeaderRecordAction[T core.Model] = actions.ActionResolvable[*ctxPanel.PanelPageRecord[T], *ctxPanel.PanelPageRecord[T], T]

// NewHeaderActionResolvable returns an action for a page's header.
func NewHeaderActionResolvable[T core.Model](name string) *HeaderAction[T] {
	actions.RegisterPageHeaderAction[T]()
	return actions.NewActionResolvable[*ctxPanel.PanelPage, T](name, resolvers.ActionResolver, routes.DefaultHeaderActionsPrefix)
}

// NewHeaderRecordActionResolvable returns an action for a record page's header.
func NewHeaderRecordActionResolvable[T core.Model](name string, d ...driver.IDriver[T]) *HeaderRecordAction[T] {
	actions.RegisterPageHeaderRecordAction[T]()
	return actions.NewRecordActionResolvableDisparate[*ctxPanel.PanelPageRecord[T], *ctxPanel.PanelPageRecord[T], T](name, resolvers.ActionResolverRecordAction, routes.DefaultHeaderActionsPrefix, d...)
}
