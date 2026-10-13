package table_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/table"
	tableComponents "github.com/iridiumgo/iridium/core/table/column/components"
)

// Two columns of the same name in one Columns call collapsed silently: the
// table kept the first's position with the last's definition, and the first
// column was gone. It asserts; a later Columns call still replaces a column.
func TestTwoColumnsOfTheSameNameAssert(t *testing.T) {
	previous := config.Config.EnableInternalAsserts
	config.Config.EnableInternalAsserts = true
	t.Cleanup(func() { config.Config.EnableInternalAsserts = previous })
	rows := []renderedTableModel{{ID: 1, Status: "shipped"}}

	recovered := func() (recovered any) {
		defer func() { recovered = recover() }()
		table.NewTable[renderedTableModel](slicedriver.NewSliceDriver(&rows, nil)).Columns(
			tableComponents.NewTextColumnResolvable[renderedTableModel]("Status"),
			tableComponents.NewTextColumnResolvable[renderedTableModel]("Status").Label("State"),
		)
		return nil
	}()
	if recovered == nil || !strings.Contains(fmt.Sprint(recovered), `two columns are named "Status"`) {
		t.Fatalf("two Status columns in one call: %v; want an assert", recovered)
	}

	replaced := table.NewTable[renderedTableModel](slicedriver.NewSliceDriver(&rows, nil)).
		Columns(tableComponents.NewTextColumnResolvable[renderedTableModel]("Status")).
		Columns(tableComponents.NewTextColumnResolvable[renderedTableModel]("Status").Label("State"))
	if replaced.ColumnsMap.Len() != 1 {
		t.Fatalf("a later Columns call should replace the column, got %d columns", replaced.ColumnsMap.Len())
	}
}
