package table_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"

	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/core/table/filters"
	"github.com/goiridium/iridium/core/table/tableactions"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/network/wrapper"
)

type selectableOrder struct {
	ID     string
	Name   string
	Status string
}

func selectableOrders() []selectableOrder {
	return []selectableOrder{
		{"1", "Ada", "shipped"},
		{"2", "Grace", "pending"},
		{"3", "Adaline", "shipped"},
		{"4", "Linus", "shipped"},
		{"5", "Still pending", "shipped"},
	}
}

// selectableOrdersTable is a table of rows, each of which can be selected.
func selectableOrdersTable(d driver.IDriver[selectableOrder]) *table.TableDefinition[selectableOrder] {
	return table.New[selectableOrder](d).
		ID("events").
		ClickToSelect().
		Columns(
			columns.NewText[selectableOrder]("Name").Searchable().Sortable().Toggleable(),
			columns.NewText[selectableOrder]("Status").Searchable().Sortable().Toggleable(),
		).
		Filters(
			filters.NewSelect[selectableOrder]("Status").Options([]collections.Pair[string, string]{
				collections.Option("shipped", "Shipped"), collections.Option("pending", "Pending"),
			}),
			filters.NewText[selectableOrder]("Name"),
		)
}

// selectedIDs asks the table's selection route for the IDs that match query,
// joined with commas.
func selectedIDs(t *testing.T, definition *table.TableDefinition[selectableOrder], query string) string {
	t.Helper()
	var answer struct{ IDs []string }
	body := responseBody(t, serveTableOf(t, definition, "/events/table/selection?"+query))
	if err := json.Unmarshal([]byte(body), &answer); err != nil {
		t.Fatalf("%q answered %q: %v", query, body, err)
	}
	return strings.Join(answer.IDs, ",")
}

// "Select all" selects the records the table shows on all of its pages, in
// their order: a search or a filter the two read differently would select
// records the reader never saw.
func TestTheSelectionRouteAnswersWithTheRecordsTheTableShows(t *testing.T) {
	for query, want := range map[string]string{
		"":                                       "1,2,3,4,5",
		"filter[Status]=shipped":                 "1,3,4,5",
		"filter[Status]=shipped&sort[Name]=desc": "5,4,3,1",
		"filter[Status]=lost":                    "1,2,3,4,5",
		"filter[Name]=%20Ada%09":                 "1",
		"filter[Name]=%20%20":                    "1,2,3,4,5",
		"search=%20pending%20":                   "2,5",
		"search=pending&hidden_cols=Name":        "2",
		"search=pending&hidden_cols=Status":      "5",
		"search=nobody":                          "",
	} {
		rows := selectableOrders()
		definition := selectableOrdersTable(slicedriver.New(&rows, nil))
		if got := selectedIDs(t, definition, query+"&feid=events&per_page=10&page=2"); got != want {
			t.Errorf("%q selects %q, want %q", query, got, want)
		}
		doc, err := goquery.NewDocumentFromReader(serveTableOf(t, definition, "/events/table/data?feid=events&per_page=50&"+query).Body)
		if err != nil {
			t.Fatal(err)
		}
		shown := doc.Find("tbody tr[data-row-id]").Map(func(_ int, row *goquery.Selection) string { return row.AttrOr("data-row-id", "") })
		if strings.Join(shown, ",") != want {
			t.Errorf("%q shows %q, want %q", query, shown, want)
		}
	}
}

// The state comes from the page alone, as the table's data does: a filter the
// reader cleared doesn't get its default back.
func TestTheSelectionRouteLeavesAClearedFilterCleared(t *testing.T) {
	rows := selectableOrders()
	definition := selectableOrdersTable(slicedriver.New(&rows, nil)).
		Filters(filters.NewSelect[selectableOrder]("Status").DefaultValue("pending").
			Options([]collections.Pair[string, string]{collections.Option("pending", "Pending")}))
	if got := selectedIDs(t, definition, "feid=events&per_page=10"); got != "1,2,3,4,5" {
		t.Errorf("selected %q with the filter cleared, want every record", got)
	}
}

// A record without a key has no checkbox to tick, so it isn't selected with
// the others either.
func TestTheSelectionRouteLeavesOutARecordWithoutAKey(t *testing.T) {
	rows := []selectableOrder{{"a", "Ada", "shipped"}, {"", "Nobody", "shipped"}, {"b", "Grace", "shipped"}}
	if got := selectedIDs(t, selectableOrdersTable(slicedriver.New(&rows, nil)), ""); got != "a,b" {
		t.Errorf("selected %q, want a,b", got)
	}
}

func TestTheSelectionRouteRefusesATableWhoseRowsCantBeSelected(t *testing.T) {
	bulk := func() *tableactions.BulkAction[selectableOrder] {
		rows := selectableOrders()
		return tableactions.NewBulkAction[selectableOrder]("archive").Driver(slicedriver.New(&rows, nil)).
			Callback(func(*ctxtable.TableBulkAction[selectableOrder]) error { return nil })
	}
	for name, c := range map[string]struct {
		change func(*table.TableDefinition[selectableOrder])
		want   int
	}{
		"nothing selects rows": {func(d *table.TableDefinition[selectableOrder]) { d.ClickToSelect(false) }, http.StatusNotFound},
		"a hidden bulk action": {func(d *table.TableDefinition[selectableOrder]) {
			d.ClickToSelect(false).BulkActions(bulk().HiddenFn(func(*ctxtable.Table[selectableOrder]) (bool, error) { return true, nil }))
		}, http.StatusNotFound},
		"a bulk action": {func(d *table.TableDefinition[selectableOrder]) { d.ClickToSelect(false).BulkActions(bulk()) }, http.StatusOK},
		"a click":       {func(d *table.TableDefinition[selectableOrder]) {}, http.StatusOK},
	} {
		rows := selectableOrders()
		definition := selectableOrdersTable(slicedriver.New(&rows, nil))
		c.change(definition)
		if got := serveTableOf(t, definition, "/events/table/selection"); got.Code != c.want {
			t.Errorf("%s: status %d, want %d", name, got.Code, c.want)
		} else if c.want != http.StatusOK && strings.Contains(got.Body.String(), "ids") {
			t.Errorf("%s: the refusal answers %q", name, got.Body)
		}
	}
}

// queriedDriver notes the queries its table makes.
type queriedDriver struct {
	driver.IDriver[selectableOrder]
	queries []driver.Query
	err     error
}

func (d *queriedDriver) Query(ctx context.Context, query driver.Query) (*driver.Page[selectableOrder], error) {
	d.queries = append(d.queries, query)
	if d.err != nil {
		return nil, d.err
	}
	return d.IDriver.Query(ctx, query)
}

// No bulk action takes more rows than the limit, so more matches than that are
// refused with the reason, rather than some of them selected. The query reads
// one record past the limit at most, and no column's relationships.
func TestTheSelectionRouteRefusesMoreRecordsThanABulkActionTakes(t *testing.T) {
	previous := apptest.Config().BulkActionMaxSelection
	t.Cleanup(func() { apptest.Config().BulkActionMaxSelection = previous })
	apptest.Config().BulkActionMaxSelection = 4

	rows := selectableOrders()
	counting := &queriedDriver{IDriver: slicedriver.New(&rows, nil)}
	definition := selectableOrdersTable(counting)
	if got := selectedIDs(t, definition, "filter[Status]=shipped"); got != "1,3,4,5" {
		t.Errorf("selected %q, want the 4 records the limit allows", got)
	}
	refused := serveTableOf(t, definition, "/events/table/selection")
	if body, want := strings.TrimSpace(refused.Body.String()), i18n.T("ui.table.select_all_limit", "4"); refused.Code != http.StatusBadRequest || body != want {
		t.Errorf("5 records over a limit of 4 answered %d %q, want 400 %q", refused.Code, body, want)
	}
	for _, query := range counting.queries {
		if query.Offset != 0 || query.Limit != 5 || len(query.Fields) != 0 {
			t.Errorf("queried rows %d to %d with the fields %v, want the first 5 without fields", query.Offset, query.Offset+query.Limit, query.Fields)
		}
	}
	if len(counting.queries) != 2 {
		t.Errorf("%d queries for two requests", len(counting.queries))
	}
}

// cappedDriver answers with two records at a time at most, as the driver of an
// API that caps its pages does.
type cappedDriver struct {
	driver.IDriver[selectableOrder]
}

func (d cappedDriver) Query(ctx context.Context, query driver.Query) (*driver.Page[selectableOrder], error) {
	query.Limit = min(query.Limit, 2)
	return d.IDriver.Query(ctx, query)
}

// Every match is selected or none is: the first records of a capped answer
// would look like all of them.
func TestTheSelectionRouteAsksForWhatACappedAnswerLeavesOut(t *testing.T) {
	rows := selectableOrders()
	if got := selectedIDs(t, selectableOrdersTable(cappedDriver{slicedriver.New(&rows, nil)}), ""); got != "1,2,3,4,5" {
		t.Errorf("selected %q, want all 5 records", got)
	}
}

// The answer needs a record's key alone: no cell's callback runs for it.
func TestTheSelectionRouteRunsNoCellCallback(t *testing.T) {
	rows := selectableOrders()
	ran := 0
	definition := selectableOrdersTable(slicedriver.New(&rows, nil)).
		Columns(columns.NewText[selectableOrder]("Total").StateFn(func(string, *ctxdriver.TableCell[selectableOrder]) (string, error) {
			ran++
			return "$1", nil
		}))
	if got := selectedIDs(t, definition, ""); got != "1,2,3,4,5" || ran != 0 {
		t.Errorf("selected %q and ran %d cell callbacks, want every record and none", got, ran)
	}
}

func TestTheSelectionRoutesAnswer(t *testing.T) {
	rows := selectableOrders()
	defaults.RegisterDefaultViews()
	mux := http.NewServeMux()
	table.NewTableResolvable("/events", selectableOrdersTable(slicedriver.New(&rows, nil))).RegisterRoutes(wrapper.NewGeneralMux(mux))
	serve := func(method, url string) *httptest.ResponseRecorder {
		recorder := httptest.NewRecorder()
		mux.ServeHTTP(recorder, httptest.NewRequest(method, url, nil))
		return recorder
	}

	// Nothing keeps the answer: the records and who may see them change.
	none := serve(http.MethodGet, "/events/table/selection?search=nobody")
	if got := strings.TrimSpace(none.Body.String()); none.Code != http.StatusOK || got != `{"ids":[]}` {
		t.Errorf("no matches answered %d %q, want an empty list", none.Code, got)
	}
	if cache, kind := none.Header().Get("Cache-Control"), none.Header().Get("Content-Type"); cache != "no-store" || kind != "application/json" {
		t.Errorf("answered with Cache-Control %q and Content-Type %q", cache, kind)
	}
	if got := serve(http.MethodPost, "/events/table/selection").Code; got != http.StatusMethodNotAllowed {
		t.Errorf("a POST answered %d, want 405", got)
	}
}

// A check or a query that fails is the answer: a selection missing records, or
// of rows the reader may not act on, would look like the whole.
func TestTheSelectionRouteFailsWithWhatFailsTheTable(t *testing.T) {
	rows := selectableOrders()
	for name, definition := range map[string]*table.TableDefinition[selectableOrder]{
		"the driver": selectableOrdersTable(&queriedDriver{err: errors.New("database offline")}),
		"a bulk action's check": selectableOrdersTable(slicedriver.New(&rows, nil)).BulkActions(
			tableactions.NewBulkAction[selectableOrder]("archive").Driver(slicedriver.New(&rows, nil)).
				Callback(func(*ctxtable.TableBulkAction[selectableOrder]) error { return nil }).
				HiddenFn(func(*ctxtable.Table[selectableOrder]) (bool, error) {
					return false, errors.New("archive rules offline")
				})),
	} {
		got := serveTableOf(t, definition, "/events/table/selection")
		if got.Code != http.StatusInternalServerError || strings.Contains(got.Body.String(), "ids") {
			t.Errorf("%s: answered %d %q, want 500 without IDs", name, got.Code, got.Body)
		}
	}
}
