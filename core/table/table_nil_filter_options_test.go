package table_test

import (
	"testing"

	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/table"
	tableComponents "github.com/goiridium/iridium/core/table/column/components"
	"github.com/goiridium/iridium/core/table/filter"
	"github.com/goiridium/iridium/core/tools"
)

// A select filter whose options resolve to a nil *OrderedMap passed the
// filter's nil check inside the interface and panicked rendering the table.
func TestSelectFilterWithNilOptionsRenders(t *testing.T) {
	status := filter.NewSelectFilterResolvable[renderedTableModel]("Status")
	tools.SetFieldValue(&status.OptionsMap, collections.IOrderedMap[string, string]((*collections.OrderedMap[string, string])(nil)))
	rows := []renderedTableModel{{ID: 1, Status: "shipped"}}
	definition := table.NewTable[renderedTableModel](slicedriver.NewSliceDriver(&rows, nil)).
		FEID("events").
		Columns(tableComponents.NewTextColumnResolvable[renderedTableModel]("Status")).
		Filters(status)

	defer func() {
		if recovered := recover(); recovered != nil {
			t.Fatalf("rendering the table panicked: %v", recovered)
		}
	}()
	if got := renderedRowIDs(responseBody(t, serveTable(t, definition, "/events/table"))); got != "1" {
		t.Fatalf("rows %q, want 1", got)
	}
}
