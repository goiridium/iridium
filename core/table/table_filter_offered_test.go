package table_test

import (
	"testing"

	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxDriver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/table"
	tableComponents "github.com/goiridium/iridium/core/table/column/components"
	"github.com/goiridium/iridium/core/table/filter"
)

// A select or tab filter's options can differ per request (OptionsFn), so an
// app may offer a user only some values, but the table passed whatever value
// the request carried to the driver. A value the filter doesn't offer this
// request, or offers disabled, is now dropped, as if the filter weren't set.
func TestFilterValuesOutsideTheOfferedOptionsDoNotReachTheDriver(t *testing.T) {
	both := []collections.Pair[string, string]{{Key: "shipped", Value: "Shipped"}, {Key: "pending", Value: "Pending"}}
	shippedOnly := func(*ctxDriver.Column) []collections.Pair[string, string] {
		return []collections.Pair[string, string]{{Key: "shipped", Value: "Shipped"}}
	}
	for name, tc := range map[string]struct {
		status filter.ITableFilterResolvable[renderedTableModel]
		want   string
	}{
		"a select value not among the options": {
			status: filter.NewSelectFilterResolvable[renderedTableModel]("Status").OptionsFn(shippedOnly),
			want:   "1,2",
		},
		"a disabled select option": {
			status: filter.NewSelectFilterResolvable[renderedTableModel]("Status").Options(both).DisabledOptions([]string{"pending"}),
			want:   "1,2",
		},
		"a tab the filter doesn't have": {
			status: filter.NewTabFilterResolvable[renderedTableModel]("Status").Tabs(both[:1]),
			want:   "1,2",
		},
		"an offered select value": {
			status: filter.NewSelectFilterResolvable[renderedTableModel]("Status").Options(both),
			want:   "2",
		},
		// A hidden filter without options, which a field broadcast or a link
		// sets, offers any value.
		"a hidden select filter without options": {
			status: filter.NewSelectFilterResolvable[renderedTableModel]("Status").Hidden(),
			want:   "2",
		},
	} {
		t.Run(name, func(t *testing.T) {
			rows := []renderedTableModel{{ID: 1, Status: "shipped"}, {ID: 2, Status: "pending"}}
			definition := table.NewTable[renderedTableModel](slicedriver.NewSliceDriver(&rows, nil)).
				FEID("events").
				Columns(tableComponents.NewTextColumnResolvable[renderedTableModel]("Status")).
				Filters(tc.status)
			body := responseBody(t, serveTable(t, definition, "/events/table/data?filter[Status]=pending"))
			if got := renderedRowIDs(body); got != tc.want {
				t.Fatalf("rows %q for filter[Status]=pending; want %q", got, tc.want)
			}
		})
	}
}
