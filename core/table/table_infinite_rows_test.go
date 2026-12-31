package table

import (
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/internal/registry"
)

// resolveInfiniteTable resolves an infinite table of rows numbered from 1 for
// url, and returns it with the response its handler would send.
func resolveInfiniteTable(t *testing.T, rows int, url string) (*TableInstance, *httptest.ResponseRecorder) {
	t.Helper()
	models := make([]tableDriverContextModel, 0, rows)
	for i := 1; i <= rows; i++ {
		models = append(models, tableDriverContextModel{ID: uint(i), Name: fmt.Sprintf("row %d", i)})
	}
	definition := New[tableDriverContextModel](slicedriver.New(&models, nil)).
		ID("events").
		InfiniteScroll().
		Columns(columns.NewText[tableDriverContextModel]("Name"))
	recorder := httptest.NewRecorder()
	instance, err := registry.ResolveConcreteWithRequest[*TableResolvable[tableDriverContextModel], *TableInstance, *ctxdriver.Column](
		recorder,
		httptest.NewRequest("GET", url, nil),
		resolvers.TableResolverList,
		NewTableResolvable("/events", definition),
	)
	if err != nil {
		t.Fatalf("resolve table: %v", err)
	}
	return instance, recorder
}

// Each row of an infinite table knows its place in the whole result, which a
// screen reader announces, and the table knows how many rows there are.
func TestInfiniteRowsAreNumberedInTheWholeResult(t *testing.T) {
	for _, tt := range []struct {
		url       string
		firstID   uint
		rowNumber int
		page      int
	}{
		{url: "/events/table/row?loaded_from_page=3&loaded_through_page=4&per_page=10", firstID: 21, rowNumber: 21, page: 3},
		{url: "/events?events_page=2&events_per_page=10", firstID: 11, rowNumber: 11, page: 2},
		{url: "/events/table/data?per_page=10", firstID: 1, rowNumber: 1, page: 1},
	} {
		t.Run(tt.url, func(t *testing.T) {
			instance, _ := resolveInfiniteTable(t, 95, tt.url)
			if instance.TotalRecords != 95 {
				t.Fatalf("total = %d, want 95", instance.TotalRecords)
			}
			for index, row := range instance.TableRowInstances {
				id := row.Model.(tableDriverContextModel).ID
				if want := tt.rowNumber + index; row.RowNumber != want || id != tt.firstID+uint(index) {
					t.Fatalf("row %d is record %d numbered %d, want record %d numbered %d", index, id, row.RowNumber, tt.firstID+uint(index), want)
				}
				if want := tt.page + index/10; row.InfinitePage != want {
					t.Fatalf("row %d is on page %d, want %d", index, row.InfinitePage, want)
				}
			}
			if instance.LoadedFromPage != tt.page {
				t.Fatalf("first page = %d, want %d", instance.LoadedFromPage, tt.page)
			}
		})
	}
}

// The rows an infinite table loads come with the result's total, which can
// change between its requests: the table sizes the rows it hasn't loaded
// from it.
func TestInfiniteRowResponsesCarryTheTotal(t *testing.T) {
	_, recorder := resolveInfiniteTable(t, 95, "/events/table/row?loaded_from_page=3&loaded_through_page=4&per_page=10")
	if got := recorder.Header().Get(InfiniteTotalHeader); got != "95" {
		t.Fatalf("%s = %q, want 95", InfiniteTotalHeader, got)
	}

	_, recorder = resolveInfiniteTable(t, 95, "/events/table/row?live_refresh=true&loaded_from_page=1&loaded_through_page=2&per_page=10")
	if got := recorder.Header().Get(InfiniteTotalHeader); got != "95" {
		t.Fatalf("a live refresh's %s = %q, want 95", InfiniteTotalHeader, got)
	}

	// A whole page renders the total in the table itself.
	_, recorder = resolveInfiniteTable(t, 95, "/events")
	if got := recorder.Header().Get(InfiniteTotalHeader); got != "" {
		t.Fatalf("a page's %s = %q, want none", InfiniteTotalHeader, got)
	}
}

// A request for the rows next to an infinite table's loaded ones names the
// loaded row it has to join. Rows added or removed above since that row came
// move the rest along, so the rows at the place asked for would repeat some of
// the loaded ones, or leave some out: the answer brings none, and says so.
func TestInfiniteRowsHaveToJoinTheLoadedOnes(t *testing.T) {
	for _, tt := range []struct {
		name string
		// total is the number of rows now: the table's rows are numbered from
		// 1, so the row numbered 20 is the twentieth.
		total int
		query string
		// first and last are the rows the answer brings, 0 for none.
		first, last uint
		moved       bool
	}{
		{name: "rows below", total: 95, query: "loaded_from_page=3&loaded_through_page=4&row_before=20", first: 21, last: 40},
		{name: "rows below after one above was removed", total: 95, query: "loaded_from_page=3&loaded_through_page=4&row_before=19", moved: true},
		{name: "rows below after one above was added", total: 95, query: "loaded_from_page=3&loaded_through_page=4&row_before=21", moved: true},
		{name: "rows below whose loaded neighbour is gone", total: 15, query: "loaded_from_page=3&loaded_through_page=4&row_before=20", moved: true},
		{name: "the last rows", total: 25, query: "loaded_from_page=3&loaded_through_page=4&row_before=20", first: 21, last: 25},
		{name: "no rows below the last loaded one", total: 20, query: "loaded_from_page=3&loaded_through_page=3&row_before=20"},
		{name: "rows above", total: 95, query: "loaded_from_page=3&loaded_through_page=4&row_after=41", first: 21, last: 40},
		{name: "rows above from the first", total: 95, query: "loaded_from_page=1&loaded_through_page=2&row_after=21", first: 1, last: 20},
		{name: "rows above after one was removed", total: 95, query: "loaded_from_page=3&loaded_through_page=4&row_after=42", moved: true},
		{name: "rows above whose loaded neighbour is gone", total: 40, query: "loaded_from_page=3&loaded_through_page=4&row_after=41", moved: true},
		{name: "rows elsewhere, which join none", total: 95, query: "loaded_from_page=5&loaded_through_page=6", first: 41, last: 60},
	} {
		t.Run(tt.name, func(t *testing.T) {
			instance, recorder := resolveInfiniteTable(t, tt.total, "/events/table/row?per_page=10&"+tt.query)
			if got := recorder.Header().Get(InfiniteMovedHeader) == "true"; got != tt.moved {
				t.Fatalf("%s: %q, want %v", InfiniteMovedHeader, recorder.Header().Get(InfiniteMovedHeader), tt.moved)
			}
			rows := instance.TableRowInstances
			if tt.first == 0 {
				if len(rows) != 0 {
					t.Fatalf("the answer brings %d rows, want none", len(rows))
				}
				return
			}
			if want := int(tt.last - tt.first + 1); len(rows) != want {
				t.Fatalf("the answer brings %d rows, want %d", len(rows), want)
			}
			for index, row := range rows {
				want := tt.first + uint(index)
				if id := row.Model.(tableDriverContextModel).ID; id != want || row.RowNumber != int(want) || row.InfinitePage != int(want-1)/10+1 {
					t.Fatalf("row %d is record %d, numbered %d on page %d", index, id, row.RowNumber, row.InfinitePage)
				}
			}
		})
	}
}
