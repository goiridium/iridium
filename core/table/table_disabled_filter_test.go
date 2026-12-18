package table_test

import (
	"encoding/json"
	"html"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/core/table/filters"
	"github.com/goiridium/iridium/network/request"
)

func disabledFilterTable(status *filters.SelectFilterResolvable[renderedTableModel]) *table.TableDefinition[renderedTableModel] {
	rows := []renderedTableModel{{ID: 1, Status: "shipped"}, {ID: 2, Status: "pending"}}
	return table.New[renderedTableModel](slicedriver.New(&rows, nil)).
		ID("events").
		Columns(columns.NewText[renderedTableModel]("Status")).
		Filters(status.Options([]collections.Pair[string, string]{
			{Key: "shipped", Value: "Shipped"},
			{Key: "pending", Value: "Pending"},
		}))
}

// A disabled filter locks the table to its default, for instance to keep a
// user on their own records. The table used to apply whatever value the
// request carried for it, so editing the URL (or the data route's query)
// showed rows the filter was meant to keep out.
func TestDisabledFilterIgnoresRequestValues(t *testing.T) {
	for _, url := range []string{
		"/events/table?events_filter[Status]=pending",
		"/events/table/data?filter[Status]=pending",
		"/events/table/row?filter[Status]=pending",
	} {
		t.Run(url, func(t *testing.T) {
			definition := disabledFilterTable(filters.NewSelect[renderedTableModel]("Status").
				Disabled().
				DefaultValue("shipped"))
			if got := renderedRowIDs(responseBody(t, serveTable(t, definition, url))); got != "1" {
				t.Fatalf("rows %q, want 1: the disabled filter took the request's value instead of its default", got)
			}
		})
	}
}

// A filter disabled only for some requests (DisabledFn) is locked for those,
// and one without a default applies no filter at all when locked.
func TestDisabledFnFilterWithoutDefaultAppliesNoFilter(t *testing.T) {
	definition := disabledFilterTable(filters.NewSelect[renderedTableModel]("Status").
		DisabledFn(func(ctx *ctxdriver.Column) (bool, error) {
			return ctx.Request.URL.Query().Get("locked") == "1", nil
		}))

	if got := renderedRowIDs(responseBody(t, serveTable(t, definition, "/events/table/data?locked=1&filter[Status]=pending"))); got != "1,2" {
		t.Fatalf("rows %q, want 1,2: a locked filter without a default still filtered by the request", got)
	}
	if got := renderedRowIDs(responseBody(t, serveTable(t, definition, "/events/table/data?filter[Status]=pending"))); got != "2" {
		t.Fatalf("rows %q, want 2: an enabled filter must still take the request's value", got)
	}
}

// A stored table state (LoadTableStateUsing) is locked the same way: it was
// saved from what a request sent, and the filter may have been disabled for
// this user since.
func TestDisabledFilterIgnoresStoredState(t *testing.T) {
	definition := disabledFilterTable(filters.NewSelect[renderedTableModel]("Status").
		Disabled().
		DefaultValue("shipped")).
		Persist().
		LoadTableStateUsing(func(*ctxdriver.Table, string) (*request.TableRequest, error) {
			return &request.TableRequest{Filters: []request.TableFilter{{Name: "Status", Values: []string{"pending"}}}}, nil
		})

	if got := renderedRowIDs(responseBody(t, serveTable(t, definition, "/events/table"))); got != "1" {
		t.Fatalf("rows %q, want 1: the stored state reinstated a disabled filter's value", got)
	}
}

// The client learns that a disabled filter's default can't be removed (its
// chip has no dismiss button and "Clear all" keeps it), and a Multiple filter
// is seeded with a list, as the client expects of it.
func TestDisabledFilterIsSeededAsRequired(t *testing.T) {
	definition := disabledFilterTable(filters.NewSelect[renderedTableModel]("Status").
		Multiple().
		Disabled().
		DefaultValue("shipped"))
	body := responseBody(t, serveTable(t, definition, "/events/table"))
	match := regexp.MustCompile(`data-table-config="([^"]*)"`).FindStringSubmatch(body)
	if match == nil {
		t.Fatal("the table rendered no config")
	}
	var config struct {
		RequiredFilters map[string]string `json:"requiredFilters"`
		InitialState    struct {
			Filters map[string]any `json:"filters"`
		} `json:"initialState"`
	}
	if err := json.Unmarshal([]byte(html.UnescapeString(match[1])), &config); err != nil {
		t.Fatal(err)
	}
	if config.RequiredFilters["Status"] != "shipped" {
		t.Errorf("requiredFilters = %v, want Status: shipped", config.RequiredFilters)
	}
	if got, ok := config.InitialState.Filters["Status"].([]any); !ok || len(got) != 1 || got[0] != "shipped" {
		t.Errorf("initial Status filter = %#v, want [shipped]", config.InitialState.Filters["Status"])
	}
}

// A field that broadcasts, or an app's script, set a disabled filter in the
// browser, whose chip then named a value the server never applied. The
// browser is told which filters are disabled, with a default or without.
func TestDisabledFiltersAreListedForTheBrowser(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status *filters.SelectFilterResolvable[renderedTableModel]
		want   []string
	}{
		{"with a default", filters.NewSelect[renderedTableModel]("Status").Disabled().DefaultValue("shipped"), []string{"Status"}},
		{"without a default", filters.NewSelect[renderedTableModel]("Status").Disabled(), []string{"Status"}},
		{"enabled", filters.NewSelect[renderedTableModel]("Status"), []string{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := responseBody(t, serveTable(t, disabledFilterTable(tc.status), "/events/table"))
			match := regexp.MustCompile(`data-table-config="([^"]*)"`).FindStringSubmatch(body)
			if match == nil {
				t.Fatal("the table rendered no config")
			}
			var config struct {
				DisabledFilters []string `json:"disabledFilters"`
			}
			if err := json.Unmarshal([]byte(html.UnescapeString(match[1])), &config); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(config.DisabledFilters, tc.want) {
				t.Errorf("disabledFilters = %#v, want %#v", config.DisabledFilters, tc.want)
			}
		})
	}
}

// renderedRowIDs lists the data-row-id of every rendered row, comma-joined.
func renderedRowIDs(body string) string {
	var ids []string
	for _, match := range regexp.MustCompile(`data-row-id="([^"]*)"`).FindAllStringSubmatch(body, -1) {
		ids = append(ids, match[1])
	}
	return strings.Join(ids, ",")
}
