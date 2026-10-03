package table_test

import (
	"testing"

	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/table"
	tableComponents "github.com/iridiumgo/iridium/core/table/column/components"
	"github.com/iridiumgo/iridium/core/table/filter"
)

// A tab filter given nil tabs panicked: TabsOrderedMap(nil) failed the
// setter's type check (an assert in development), and a nil *OrderedMap in
// the interface passed the filter's nil checks and was read at render. Both
// render as no tabs now.
func TestTabFilterWithNilTabsRenders(t *testing.T) {
	for name, tabs := range map[string]collections.IOrderedMap[string, string]{
		"nil":             nil,
		"nil *OrderedMap": (*collections.OrderedMap[string, string])(nil),
	} {
		t.Run(name, func(t *testing.T) {
			rows := []renderedTableModel{{ID: 1, Status: "shipped"}}
			var definition *table.TableDefinition[renderedTableModel]
			func() {
				defer func() {
					if recovered := recover(); recovered != nil {
						t.Fatalf("defining the filter panicked: %v", recovered)
					}
				}()
				definition = table.NewTable[renderedTableModel](slicedriver.NewSliceDriver(&rows, nil)).
					FEID("events").
					Columns(tableComponents.NewTextColumnResolvable[renderedTableModel]("Status")).
					Filters(filter.NewTabFilterResolvable[renderedTableModel]("Status").TabsOrderedMap(tabs))
			}()
			defer func() {
				if recovered := recover(); recovered != nil {
					t.Fatalf("rendering the table panicked: %v", recovered)
				}
			}()
			if got := renderedRowIDs(responseBody(t, serveTable(t, definition, "/events/table"))); got != "1" {
				t.Fatalf("rows %q, want 1", got)
			}
		})
	}
}
