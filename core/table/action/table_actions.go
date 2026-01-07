package action

import (
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/network/routes"
)

func NewBulkActionResolvable[T core.Model](name string, d driver.IDriver[T]) *actions.ActionResolvable[*context.TableBulkAction[T], *context.Table[T], T] {
	return actions.NewRecordActionResolvableDisparate[*context.TableBulkAction[T], *context.Table[T], T](name, resolvers.BulkActionResolver, routes.DefaultTableBulkActionPrefix, d)
}

func NewRowActionResolvable[T core.Model](name string, d driver.IDriver[T]) *actions.ActionResolvable[*context.TableRowAction[T], *context.TableRowAction[T], T] {
	return actions.NewRecordActionResolvableDisparate[*context.TableRowAction[T], *context.TableRowAction[T], T](name, resolvers.TableRowAction, routes.DefaultTableRowActionsPrefix, d)
}

func NewHeaderActionResolvable[T core.Model](name string) *actions.ActionResolvable[*context.Table[T], *context.Table[T], T] {
	return actions.NewActionResolvableDisparate[*context.Table[T], *context.Table[T], T](name, resolvers.TableHeaderAction, routes.DefaultTableHeaderActionsPrefix)
}
