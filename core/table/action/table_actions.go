package action

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/context/ctxTable"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/network/routes"
)

func NewBulkActionResolvable[T core.Model](name string, d driver.IDriver[T]) *actions.ActionResolvable[*ctxTable.TableBulkAction[T], *ctxTable.Table[T], T] {
	actions.RegisterTableBulkAction[T]()
	return actions.NewRecordActionResolvableDisparate[*ctxTable.TableBulkAction[T], *ctxTable.Table[T], T](name, resolvers.BulkActionResolver, routes.DefaultTableBulkActionPrefix, d)
}

func NewRowActionResolvable[T core.Model](name string, d driver.IDriver[T]) *actions.ActionResolvable[*ctxTable.TableRowAction[T], *ctxTable.TableRowAction[T], T] {
	actions.RegisterTableRowAction[T]()
	return actions.NewRecordActionResolvableDisparate[*ctxTable.TableRowAction[T], *ctxTable.TableRowAction[T], T](name, resolvers.TableRowAction, routes.DefaultTableRowActionsPrefix, d)
}

func NewHeaderActionResolvable[T core.Model](name string) *actions.ActionResolvable[*ctxTable.Table[T], *ctxTable.Table[T], T] {
	actions.RegisterTableHeaderAction[T]()
	return actions.NewActionResolvableDisparate[*ctxTable.Table[T], *ctxTable.Table[T], T](name, resolvers.TableHeaderAction, routes.DefaultTableHeaderActionsPrefix)
}
