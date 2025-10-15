package table

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/table/column"
	"github.com/iridiumgo/iridium/core/table/filter"
)

type TableInstance[T any] struct {
	Columns               []column.IColumnConcrete[T]
	BulkActions           []actions.IActionConcrete
	Filters               []filter.ITableFilter[T] // todo -update this to be a concrete variant
	IsInfinitelyScrolling bool
	TableRowInstances     []TableRowInstance[T]
	TableFooter           TableFooterConcrete
	Searchable            bool
}

func (tc *TableInstance[T]) HasBulkActions() bool {
	return len(tc.BulkActions) > 0
}

func (tc *TableInstance[T]) HasFilters() bool {
	return len(tc.Filters) > 0
}

func (tc *TableInstance[T]) HasColumns() bool {
	return len(tc.Columns) > 0
}

func (tc *TableInstance[T]) HasRowActions() bool {
	for _, row := range tc.TableRowInstances {
		if len(row.Actions) > 0 {
			return true
		}
	}
	return false
}

func (it *TableInstance[T]) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.TableViewBase, it)
}
