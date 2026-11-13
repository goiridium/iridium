package tableactions

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/context/ctxTable"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/network/routes"
)

// HeaderAction is an action in a table's header. It runs on the table as the
// user sees it, not on a record.
type HeaderAction[T core.Model] = actions.ActionResolvable[*ctxTable.Table[T], *ctxTable.Table[T], T]

// MenuAction is an entry in a row's grouped-actions menu; its callback gets
// the row.
type MenuAction[T core.Model] = actions.MenuActionResolvable[*ctxTable.TableRowAction[T], T]

// NewMenuActionResolvable returns an entry for a row's grouped-actions menu.
func NewMenuActionResolvable[T core.Model](name string) *MenuAction[T] {
	return actions.NewMenuActionResolvable[*ctxTable.TableRowAction[T], T](name)
}

// RowAction is an action on one row of a table.
type RowAction[T core.Model] = actions.ActionResolvable[*ctxTable.TableRowAction[T], *ctxTable.TableRowAction[T], T]

// BulkAction is an action on the rows the user selected.
type BulkAction[T core.Model] = actions.ActionResolvable[*ctxTable.TableBulkAction[T], *ctxTable.Table[T], T]

// NewBulkActionResolvable returns an action on the rows the user selected.
// It loads them with the table's driver; Driver gives it another.
func NewBulkActionResolvable[T core.Model](name string) *BulkAction[T] {
	actions.RegisterTableBulkAction[T]()
	return actions.NewRecordActionResolvableDisparate[*ctxTable.TableBulkAction[T], *ctxTable.Table[T], T](name, resolvers.BulkActionResolver, routes.DefaultTableBulkActionPrefix, driver.IDriver[T](nil))
}

// NewRowActionResolvable returns an action on one row of a table. It loads
// the row's record with the table's driver; Driver gives it another.
func NewRowActionResolvable[T core.Model](name string) *RowAction[T] {
	actions.RegisterTableRowAction[T]()
	return actions.NewRecordActionResolvableDisparate[*ctxTable.TableRowAction[T], *ctxTable.TableRowAction[T], T](name, resolvers.TableRowAction, routes.DefaultTableRowActionsPrefix, driver.IDriver[T](nil))
}

// NewHeaderActionResolvable returns an action in a table's header.
func NewHeaderActionResolvable[T core.Model](name string) *HeaderAction[T] {
	actions.RegisterTableHeaderAction[T]()
	return actions.NewActionResolvableDisparate[*ctxTable.Table[T], *ctxTable.Table[T], T](name, resolvers.TableHeaderAction, routes.DefaultTableHeaderActionsPrefix)
}
