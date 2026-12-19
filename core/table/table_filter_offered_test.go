package table_test

import (
	"encoding/json"
	"html"
	"net/url"
	"reflect"
	"regexp"
	"testing"

	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/core/table/filters"
	"github.com/goiridium/iridium/network/request"
)

// A select or tab filter's options can differ per request (OptionsFn), so an
// app may offer a user only some values, but the table passed whatever value
// the request carried to the driver. A value the filter doesn't offer this
// request, or offers disabled, is now dropped, as if the filter weren't set.
func TestFilterValuesOutsideTheOfferedOptionsDoNotReachTheDriver(t *testing.T) {
	both := []collections.Pair[string, string]{{Key: "shipped", Value: "Shipped"}, {Key: "pending", Value: "Pending"}}
	shippedOnly := func(*ctxdriver.Column) ([]collections.Pair[string, string], error) {
		return []collections.Pair[string, string]{{Key: "shipped", Value: "Shipped"}}, nil
	}
	for name, tc := range map[string]struct {
		status filters.ITableFilterResolvable[renderedTableModel]
		want   string
	}{
		"a select value not among the options": {
			status: filters.NewSelect[renderedTableModel]("Status").OptionsFn(shippedOnly),
			want:   "1,2",
		},
		"a disabled select option": {
			status: filters.NewSelect[renderedTableModel]("Status").Options(both).DisabledOptions([]string{"pending"}),
			want:   "1,2",
		},
		"a tab the filter doesn't have": {
			status: filters.NewTab[renderedTableModel]("Status").Tabs(both[:1]),
			want:   "1,2",
		},
		"an offered select value": {
			status: filters.NewSelect[renderedTableModel]("Status").Options(both),
			want:   "2",
		},
		// A hidden filter without options, which a field broadcast or a link
		// sets, offers any value.
		"a hidden select filter without options": {
			status: filters.NewSelect[renderedTableModel]("Status").Hidden(),
			want:   "2",
		},
	} {
		t.Run(name, func(t *testing.T) {
			rows := []renderedTableModel{{ID: 1, Status: "shipped"}, {ID: 2, Status: "pending"}}
			definition := table.New[renderedTableModel](slicedriver.New(&rows, nil)).
				ID("events").
				Columns(columns.NewText[renderedTableModel]("Status")).
				Filters(tc.status)
			body := responseBody(t, serveTable(t, definition, "/events/table/data?filter[Status]=pending"))
			if got := renderedRowIDs(body); got != tc.want {
				t.Fatalf("rows %q for filter[Status]=pending; want %q", got, tc.want)
			}
		})
	}
}

// A link or a stored state naming a value the filter doesn't offer showed it
// chosen, in the filter and its chip, over rows it didn't filter, and a table
// that keeps its state on the server saved it. The table's state now leaves
// it out, as the query does.
func TestFilterValuesOutsideTheOfferedOptionsAreNotShownChosen(t *testing.T) {
	both := []collections.Pair[string, string]{{Key: "shipped", Value: "Shipped"}, {Key: "pending", Value: "Pending"}}
	for name, tc := range map[string]struct {
		status *filters.SelectFilterResolvable[renderedTableModel]
		link   string
		want   any // the Status filter the browser starts with; nil for none
	}{
		"a select value not among the options": {
			status: filters.NewSelect[renderedTableModel]("Status").Options(both),
			link:   "nope",
		},
		"a multiple select keeps the values it offers": {
			status: filters.NewSelect[renderedTableModel]("Status").Options(both).Multiple(),
			link:   `["pending","nope"]`,
			want:   []any{"pending"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			rows := []renderedTableModel{{ID: 1, Status: "shipped"}, {ID: 2, Status: "pending"}}
			var saved []request.TableRequest
			definition := table.New[renderedTableModel](slicedriver.New(&rows, nil)).
				ID("events").
				Columns(columns.NewText[renderedTableModel]("Status")).
				Filters(tc.status).
				Persist().
				SaveTableStateUsing(func(_ *ctxdriver.Table, _ string, state request.TableRequest) error {
					saved = append(saved, state)
					return nil
				})
			body := responseBody(t, serveTable(t, definition, "/events/table?filter[Status]="+url.QueryEscape(tc.link)))

			match := regexp.MustCompile(`data-table-config="([^"]*)"`).FindStringSubmatch(body)
			if match == nil {
				t.Fatal("the table rendered no config")
			}
			var config struct {
				InitialState struct {
					Filters map[string]any `json:"filters"`
				} `json:"initialState"`
			}
			if err := json.Unmarshal([]byte(html.UnescapeString(match[1])), &config); err != nil {
				t.Fatal(err)
			}
			if got := config.InitialState.Filters["Status"]; !reflect.DeepEqual(got, tc.want) {
				t.Errorf("the browser starts with Status %#v, want %#v", got, tc.want)
			}
			if len(saved) != 1 {
				t.Fatalf("saved %d states, want 1", len(saved))
			}
			status, ok := saved[0].Filter("Status")
			if tc.want == nil && ok {
				t.Errorf("saved Status %q, want none", status.Values)
			}
			if tc.want != nil && (!ok || !reflect.DeepEqual(status.Values, []string{"pending"})) {
				t.Errorf("saved Status %q, want [pending]", status.Values)
			}
		})
	}
}

// The browser restores a saved state only with the values the table's config
// labels, so the labels name just the values each filter offers: a disabled
// option, which a request can't apply, has none.
func TestTheTableConfigLabelsOnlyTheFilterValuesOffered(t *testing.T) {
	both := []collections.Pair[string, string]{{Key: "shipped", Value: "Shipped"}, {Key: "pending", Value: "Pending"}}
	for name, tc := range map[string]struct {
		status filters.ITableFilterResolvable[renderedTableModel]
		want   map[string]string // nil for no labels at all
	}{
		"a select's disabled option": {
			status: filters.NewSelect[renderedTableModel]("Status").Options(both).DisabledOptions([]string{"pending"}),
			want:   map[string]string{"shipped": "Shipped"},
		},
		"a select whose options are all disabled": {
			status: filters.NewSelect[renderedTableModel]("Status").Options(both).DisabledOptions([]string{"shipped", "pending"}),
			want:   map[string]string{},
		},
		"a tab filter's tabs": {
			status: filters.NewTab[renderedTableModel]("Status").Tabs(both),
			want:   map[string]string{"shipped": "Shipped", "pending": "Pending"},
		},
		// A select without options offers any value.
		"a hidden select filter without options": {
			status: filters.NewSelect[renderedTableModel]("Status").Hidden(),
		},
	} {
		t.Run(name, func(t *testing.T) {
			var rows []renderedTableModel
			definition := table.New[renderedTableModel](slicedriver.New(&rows, nil)).
				ID("events").
				Columns(columns.NewText[renderedTableModel]("Status")).
				Filters(tc.status)
			body := responseBody(t, serveTable(t, definition, "/events/table"))

			match := regexp.MustCompile(`data-table-config="([^"]*)"`).FindStringSubmatch(body)
			if match == nil {
				t.Fatal("the table rendered no config")
			}
			var config struct {
				FilterLabels map[string]map[string]string `json:"filterLabels"`
			}
			if err := json.Unmarshal([]byte(html.UnescapeString(match[1])), &config); err != nil {
				t.Fatal(err)
			}
			if got := config.FilterLabels["Status"]; !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Status labels %#v, want %#v", got, tc.want)
			}
		})
	}
}
