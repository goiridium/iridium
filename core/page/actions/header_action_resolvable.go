package actions

import (
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/network/routes"
)

func NewHeaderActionResolvable(name string) *actions.ActionResolvable[*context.PanelPage, *context.PanelPage, any] {
	return actions.NewActionResolvable[*context.PanelPage, any](name, resolvers.ActionResolver, routes.DefaultHeaderActionsPrefix)
}

func NewHeaderRecordActionResolvable[T core.Model](name string, d driver.IDriver[T]) *actions.ActionResolvable[*context.PanelPageRecordContext[T], *context.PanelPage, T] {
	return actions.NewRecordActionResolvableDisparate[*context.PanelPageRecordContext[T], *context.PanelPage, T](name, resolvers.ActionResolverRecordAction, routes.DefaultHeaderActionsPrefix, d)
}
