package table

import (
	"testing"

	"github.com/iridiumgo/iridium/core/table/column"
	columnComponents "github.com/iridiumgo/iridium/core/table/column/components"
)

func TestTableColumnSizingHelpers(t *testing.T) {
	resizableBase := column.NewColumn[groupedActionTestModel]("name")
	resizableBase.ResizableBool = true
	resizable := &columnComponents.TextColumnConcrete[groupedActionTestModel]{ColumnConcrete: *resizableBase}
	fixed := &columnComponents.TextColumnConcrete[groupedActionTestModel]{
		ColumnConcrete: *column.NewColumn[groupedActionTestModel]("status"),
	}

	table := &TableInstance[groupedActionTestModel]{
		Columns: []column.IColumnConcrete[groupedActionTestModel]{resizable, fixed},
	}
	if !table.HasResizableColumns() {
		t.Fatal("expected the table to report its resizeable column")
	}
	if got := table.ColSpan(); got != 3 {
		t.Fatalf("expected two data columns and one spacer column, got %d", got)
	}
}
