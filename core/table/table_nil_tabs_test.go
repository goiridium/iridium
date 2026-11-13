package table_test

import (
	"testing"

	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/table"
	tableComponents "github.com/goiridium/iridium/core/table/column/components"
	"github.com/goiridium/iridium/core/table/filter"
)

// A tab filter given nil tabs panicked: an ordered map given as nil failed
// the setter's type check (an assert in development), or passed the filter's
// nil checks and was read at render. Nil tabs render as no tabs.
func TestTabFilterWithNilTabsRenders(t *testing.T) {
	for name, tabs := range map[string][]collections.Pair[string, string]{
		"nil": nil,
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
				definition = table.New[renderedTableModel](slicedriver.New(&rows, nil)).
					FEID("events").
					Columns(tableComponents.NewTextColumnResolvable[renderedTableModel]("Status")).
					Filters(filter.NewTabFilterResolvable[renderedTableModel]("Status").Tabs(tabs))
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
