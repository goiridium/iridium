package table

import (
	"testing"

	"github.com/iridiumgo/iridium/core/table/column"
	columnComponents "github.com/iridiumgo/iridium/core/table/column/components"
)

func TestTableColumnSizingHelpers(t *testing.T) {
	resizableBase := column.NewColumn[groupedActionTestModel]("name")
	resizableBase.ResizeableBool = true
	resizable := &columnComponents.TextColumnConcrete[groupedActionTestModel]{ColumConcrete: *resizableBase}
	fixed := &columnComponents.TextColumnConcrete[groupedActionTestModel]{
		ColumConcrete: *column.NewColumn[groupedActionTestModel]("status"),
	}

	table := &TableInstance[groupedActionTestModel]{
		Columns: []column.IColumnConcrete[groupedActionTestModel]{resizable, fixed},
	}
	if !table.HasResizeableColumns() {
		t.Fatal("expected the table to report its resizeable column")
	}
	if got := table.ColSpan(); got != 3 {
		t.Fatalf("expected two data columns and one spacer column, got %d", got)
	}
}
