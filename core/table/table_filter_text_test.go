package table_test

import (
	"net/url"
	"testing"

	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/core/table/filters"
)

// Text pasted into a text filter often carries spaces around it. The table
// passed them to the driver, so " pending " matched nothing under a chip
// reading "Status: pending", and a value of only spaces emptied the table. A
// text filter's values now reach the driver without them.
func TestATextFilterMatchesWithoutTheSpacesAroundItsValue(t *testing.T) {
	for name, tc := range map[string]struct{ value, want string }{
		"spaces around it": {" pending ", "2"},
		"a tab after it":   {"pending\t", "2"},
		"only spaces":      {"   ", "1,2"},
		"as typed":         {"pending", "2"},
	} {
		t.Run(name, func(t *testing.T) {
			rows := []renderedTableModel{{ID: 1, Status: "shipped"}, {ID: 2, Status: "pending"}}
			definition := table.New[renderedTableModel](slicedriver.New(&rows, nil)).
				ID("events").
				Columns(columns.NewText[renderedTableModel]("Status")).
				Filters(filters.NewText[renderedTableModel]("Status"))
			body := responseBody(t, serveTable(t, definition, "/events/table/data?filter[Status]="+url.QueryEscape(tc.value)))
			if got := renderedRowIDs(body); got != tc.want {
				t.Fatalf("rows %q for filter[Status]=%q; want %q", got, tc.value, tc.want)
			}
		})
	}
}
