package table

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/action"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/table/column"
)

type TableContainerInstance[T any] struct {
	// Bulk Actions
	Columns               []column.ColumConcrete[T]
	BulkActions           []action.IActionConcrete
	Filters               []driver.IDriverFilter[T] // todo -update this to be a concrete variant
	IsInfinitelyScrolling bool
	TableRowInstances     []TableRowInstance[T]
	TableFooter           TableFooterConcrete
	Searchable            bool
}

func (tc *TableContainerInstance[T]) HasBulkActions() bool {
	return len(tc.BulkActions) > 0
}

func (tc *TableContainerInstance[T]) HasFilters() bool {
	return len(tc.Filters) > 0
}

func (tc *TableContainerInstance[T]) HasColumns() bool {
	return len(tc.Columns) > 0
}

func (tc *TableContainerInstance[T]) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.TableContainerBase, tc)
}
