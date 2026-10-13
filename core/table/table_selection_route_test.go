package table_test

import (
	"encoding/json"
	"net/http"
	"reflect"
	"testing"

	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/table"
	tableComponents "github.com/iridiumgo/iridium/core/table/column/components"
	"github.com/iridiumgo/iridium/core/table/filter"
)

func selectableTable(selectable bool) *table.TableDefinition[renderedTableModel] {
	rows := []renderedTableModel{
		{ID: 1, Status: "shipped"},
		{ID: 2, Status: "pending"},
		{ID: 3, Status: "shipped"},
		{ID: 4, Status: "shipped"},
	}
	return table.NewTable[renderedTableModel](slicedriver.NewSliceDriver(&rows, nil)).
		FEID("events").
		ClickToSelect(selectable).
		Columns(tableComponents.NewTextColumnResolvable[renderedTableModel]("Status")).
		Filters(filter.NewSelectFilterResolvable[renderedTableModel]("Status").Options([]collections.Pair[string, string]{
			{Key: "shipped", Value: "Shipped"},
			{Key: "pending", Value: "Pending"},
		}))
}

// "Select all" in the selection bar selects every record the filters match,
// not only the page on screen.
func TestSelectionRouteReturnsEveryMatchingRecord(t *testing.T) {
	recorder := serveTable(t, selectableTable(true), "/events/table/selection?filter[Status]=shipped&per_page=1&page=2")
	var response struct{ IDs []string }
	if err := json.Unmarshal([]byte(responseBody(t, recorder)), &response); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if want := []string{"1", "3", "4"}; !reflect.DeepEqual(response.IDs, want) {
		t.Fatalf("ids %v, want %v: the selection must cover every matching record across pages", response.IDs, want)
	}
}

func TestSelectionRouteRefusesTablesWithoutSelection(t *testing.T) {
	if code := serveTable(t, selectableTable(false), "/events/table/selection").Code; code != http.StatusNotFound {
		t.Fatalf("status %d, want 404 for a table whose rows can't be selected", code)
	}
}

// A match no bulk action would take is refused rather than selected.
func TestSelectionRouteRefusesMoreThanTheBulkActionLimit(t *testing.T) {
	previous := config.Config.BulkActionMaxSelection
	t.Cleanup(func() { config.Config.BulkActionMaxSelection = previous })
	config.Config.BulkActionMaxSelection = 2

	if code := serveTable(t, selectableTable(true), "/events/table/selection?filter[Status]=shipped").Code; code != http.StatusBadRequest {
		t.Fatalf("status %d, want 400 for 3 matches over a limit of 2", code)
	}
	if code := serveTable(t, selectableTable(true), "/events/table/selection?filter[Status]=pending").Code; code != http.StatusOK {
		t.Fatalf("status %d, want 200 for 1 match under a limit of 2", code)
	}
}
