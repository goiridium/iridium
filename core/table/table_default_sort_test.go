package table

import (
	"context"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/internal/registry"
)

type sortRecordingDriver struct {
	tableDriverContextTestDriver
	sorts *[]driver.Sort
}

func (d sortRecordingDriver) Query(ctx context.Context, q driver.Query) (*driver.Page[tableDriverContextModel], error) {
	*d.sorts = q.Sorts
	return d.tableDriverContextTestDriver.Query(ctx, q)
}

func resolveSortedTable(t *testing.T, url string) []driver.Sort {
	t.Helper()
	var sorts []driver.Sort
	definition := New[tableDriverContextModel](sortRecordingDriver{sorts: &sorts}).
		ID("events").
		Columns(columns.NewText[tableDriverContextModel]("Name").Sortable()).
		DefaultSort("ID", driver.Descending)
	if _, err := registry.ResolveConcreteWithRequest[*TableResolvable[tableDriverContextModel], *TableInstance, *ctxdriver.Column](
		httptest.NewRecorder(), httptest.NewRequest("GET", url, nil),
		resolvers.TableResolverList, NewTableResolvable("/events", definition),
	); err != nil {
		t.Fatalf("resolve table: %v", err)
	}
	return sorts
}

// A table had no way to order its rows until the user sorted, so a list of
// recent records could not open newest first.
func TestDefaultSortOrdersRowsUntilTheUserSorts(t *testing.T) {
	want := []driver.Sort{{Field: "ID", Direction: driver.Descending}}
	if got := resolveSortedTable(t, "/events"); !reflect.DeepEqual(got, want) {
		t.Fatalf("with no sort requested the driver got %v; want %v", got, want)
	}

	want = []driver.Sort{{Field: "Name", Direction: driver.Ascending}}
	if got := resolveSortedTable(t, "/events?events_sort%5BName%5D=asc"); !reflect.DeepEqual(got, want) {
		t.Fatalf("with the user's sort the driver got %v; want %v", got, want)
	}
}
