package page

import (
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/network/routes"
)

func NewHeaderActionResolvable[T core.Model](name string) *actions.ActionResolvable[*context.PanelPage, *context.PanelPage, T] {
	return actions.NewActionResolvable[*context.PanelPage, T](name, resolvers.ActionResolver, routes.DefaultHeaderActionsPrefix)
}

func NewHeaderRecordActionResolvable[T core.Model](name string, d driver.IDriver[T]) *actions.ActionResolvable[*context.PanelPageRecordContext[T], *context.PanelPageRecordContext[T], T] {
	return actions.NewRecordActionResolvableDisparate[*context.PanelPageRecordContext[T], *context.PanelPageRecordContext[T], T](name, resolvers.ActionResolverRecordAction, routes.DefaultHeaderActionsPrefix, d)
}
