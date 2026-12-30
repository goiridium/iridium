package tableactions

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/network/routes"
)

// HeaderAction is an action in a table's header. It runs on the table as the
// user sees it, not on a record.
type HeaderAction[T core.Model] = actions.ActionResolvable[*ctxtable.Table[T], *ctxtable.Table[T], T]

// MenuAction is an entry in a row's grouped-actions menu; its callback gets
// the row.
type MenuAction[T core.Model] = actions.MenuActionResolvable[*ctxtable.TableRowAction[T], T]

// NewMenuAction returns an entry for a row's grouped-actions menu.
func NewMenuAction[T core.Model](name string) *MenuAction[T] {
	return ofTable(actions.NewMenuAction[*ctxtable.TableRowAction[T], T](name))
}

// RowAction is an action on one row of a table.
type RowAction[T core.Model] = actions.ActionResolvable[*ctxtable.TableRowAction[T], *ctxtable.TableRowAction[T], T]

// BulkAction is an action on the rows the user selected.
type BulkAction[T core.Model] = actions.ActionResolvable[*ctxtable.TableBulkAction[T], *ctxtable.Table[T], T]

// NewBulkAction returns an action on the rows the user selected.
// It loads them with the table's driver; Driver gives it another.
func NewBulkAction[T core.Model](name string) *BulkAction[T] {
	actions.RegisterTableBulkAction[T]()
	return ofTable(actions.NewRecordActionResolvableDisparate[*ctxtable.TableBulkAction[T], *ctxtable.Table[T], T](name, resolvers.BulkActionResolver, routes.DefaultTableBulkActionPrefix, driver.IDriver[T](nil)))
}

// NewRowAction returns an action on one row of a table. It loads
// the row's record with the table's driver; Driver gives it another.
func NewRowAction[T core.Model](name string) *RowAction[T] {
	actions.RegisterTableRowAction[T]()
	return ofTable(actions.NewRecordActionResolvableDisparate[*ctxtable.TableRowAction[T], *ctxtable.TableRowAction[T], T](name, resolvers.TableRowAction, routes.DefaultTableRowActionsPrefix, driver.IDriver[T](nil)))
}

// NewHeaderAction returns an action in a table's header.
func NewHeaderAction[T core.Model](name string) *HeaderAction[T] {
	actions.RegisterTableHeaderAction[T]()
	return ofTable(actions.NewActionResolvableDisparate[*ctxtable.Table[T], *ctxtable.Table[T], T](name, resolvers.TableHeaderAction, routes.DefaultTableHeaderActionsPrefix))
}

// ofTable has the action's modal form load the row its route names. A header
// or bulk action's route names none, so its form starts empty, also on a page
// with an {id} of its own.
func ofTable[A interface{ SetRecordParam(name string) }](action A) A {
	action.SetRecordParam(routes.TableRowParam)
	return action
}
