package table

import (
	"testing"

	"github.com/goiridium/iridium/core/table/column"
	"github.com/goiridium/iridium/core/table/column/columns"
)

func TestTableColumnSizingHelpers(t *testing.T) {
	resizableBase := column.NewColumn[groupedActionTestModel]("name")
	resizableBase.ResizableBool = true
	resizable := &columns.TextColumnConcrete[groupedActionTestModel]{ColumnConcrete: *resizableBase}
	fixed := &columns.TextColumnConcrete[groupedActionTestModel]{
		ColumnConcrete: *column.NewColumn[groupedActionTestModel]("status"),
	}

	table := &TableInstance{
		Columns: []column.IColumnHeader{resizable, fixed},
	}
	if !table.HasResizableColumns() {
		t.Fatal("expected the table to report its resizeable column")
	}
	if got := table.ColSpan(); got != 3 {
		t.Fatalf("expected two data columns and one spacer column, got %d", got)
	}
}
