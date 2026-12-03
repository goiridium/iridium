package page

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/network/routes"
)

// HeaderAction is an action in a page's header.
type HeaderAction[T core.Model] = actions.ActionResolvable[*ctxpanel.PanelPage, *ctxpanel.PanelPage, T]

// HeaderRecordAction is an action in a record page's header: its callback gets
// the page's record.
type HeaderRecordAction[T core.Model] = actions.ActionResolvable[*ctxpanel.PanelPageRecord[T], *ctxpanel.PanelPageRecord[T], T]

// NewHeaderAction returns an action for a page's header.
func NewHeaderAction[T core.Model](name string) *HeaderAction[T] {
	actions.RegisterPageHeaderAction[T]()
	return actions.NewAction[*ctxpanel.PanelPage, T](name, resolvers.ActionResolver, routes.DefaultHeaderActionsPrefix)
}

// NewHeaderRecordAction returns an action for a record page's header.
func NewHeaderRecordAction[T core.Model](name string, d ...driver.IDriver[T]) *HeaderRecordAction[T] {
	actions.RegisterPageHeaderRecordAction[T]()
	return actions.NewRecordActionResolvableDisparate[*ctxpanel.PanelPageRecord[T], *ctxpanel.PanelPageRecord[T], T](name, resolvers.ActionResolverRecordAction, routes.DefaultHeaderActionsPrefix, d...)
}
