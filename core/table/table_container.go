package table

import (
	"github.com/iridiumgo/iridium/core/action"
	"github.com/iridiumgo/iridium/core/table/column"
)

type TableContainerInstance[T any] struct {
	// Bulk Actions
	Columns               []column.ColumConcrete[T]
	BulkActions           []action.IActionConcrete
	IsInfinitelyScrolling bool
	TableRowInstances     []TableRowInstance[T]
	TableFooter           TableFooterConcrete
}

func (tc *TableContainerInstance[T]) HasBulkActions() bool {
	return len(tc.BulkActions) > 0
}
