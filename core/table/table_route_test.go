package table_test

import (
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/table"
	tableComponents "github.com/iridiumgo/iridium/core/table/column/components"
)

// The full-table route asked the resolver for a templ.Component while it
// produces a table instance, so every request to it answered 500.
func TestFullTableRouteRendersTheTable(t *testing.T) {
	rows := []renderedTableModel{{ID: 1, Status: "shipped"}}
	definition := table.NewTable[renderedTableModel](slicedriver.NewSliceDriver(&rows, nil)).
		FEID("events").
		Columns(tableComponents.NewTextColumnResolvable[renderedTableModel]("Status"))

	body := responseBody(t, serveTable(t, definition, "/events/table"))
	if !strings.Contains(body, "shipped") {
		t.Fatalf("the full table does not show its row: %s", body)
	}
}
