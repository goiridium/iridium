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

func resolveOutOfRangeTable(t *testing.T, rows int, url string, configure func(*TableDefinition[tableDriverContextModel])) *TableInstance {
	t.Helper()
	models := make([]tableDriverContextModel, 0, rows)
	for i := 1; i <= rows; i++ {
		models = append(models, tableDriverContextModel{ID: uint(i), Name: fmt.Sprintf("row %d", i)})
	}
	definition := New[tableDriverContextModel](slicedriver.New(&models, nil)).
		ID("events").
		Columns(columns.NewText[tableDriverContextModel]("Name"))
	if configure != nil {
		configure(definition)
	}
	instance, err := registry.ResolveConcreteWithRequest[*TableResolvable[tableDriverContextModel], *TableInstance, *ctxdriver.Column](
		httptest.NewRecorder(),
		httptest.NewRequest("GET", url, nil),
		resolvers.TableResolverList,
		NewTableResolvable("/events", definition),
	)
	if err != nil {
		t.Fatalf("resolve table: %v", err)
	}
	return instance
}

// A table left on a page that no longer exists (rows deleted by a bulk action
// or a live refresh, or a stale page restored from the URL / localStorage) used
// to render "no records" while the footer claimed the last page. The server now
// falls back to the last page that has rows.
func TestTableOutOfRangePageFallsBackToLastPage(t *testing.T) {
	for _, url := range []string{
		"/events/table/data?page=5&per_page=10",    // client refresh
		"/events?events_page=5&events_per_page=10", // initial render
	} {
		t.Run(url, func(t *testing.T) {
			instance := resolveOutOfRangeTable(t, 25, url, nil)

			if got := len(instance.TableRowInstances); got != 5 {
				t.Fatalf("rows = %d, want the 5 rows of the last page", got)
			}
			if first := instance.TableRowInstances[0].Model.(tableDriverContextModel).ID; first != 21 {
				t.Fatalf("first row ID = %d, want 21", first)
			}
			if instance.TableRequest.Page != 3 {
				t.Fatalf("TableRequest.Page = %d, want 3", instance.TableRequest.Page)
			}
			if p := instance.TableFooter.Paginator; p.CurrentPage != 3 || !p.HasPrevious || p.HasNext {
				t.Fatalf("paginator = page %d prev=%v next=%v, want page 3 with previous only", p.CurrentPage, p.HasPrevious, p.HasNext)
			}
		})
	}
}

func TestTableOutOfRangePageWithNoRowsStaysEmpty(t *testing.T) {
	instance := resolveOutOfRangeTable(t, 0, "/events/table/data?page=4", nil)
	if got := len(instance.TableRowInstances); got != 0 {
		t.Fatalf("rows = %d, want 0", got)
	}
	if instance.TableFooter.Paginator.CurrentPage != 1 {
		t.Fatalf("paginator page = %d, want 1", instance.TableFooter.Paginator.CurrentPage)
	}
}

// Infinite tables load pages as the reader scrolls; an empty response past
// the end tells the table where its rows end, so it must not be rewritten to
// the last page.
func TestInfiniteTableRowAppendPastEndStaysEmpty(t *testing.T) {
	for _, url := range []string{
		"/events/table/row?page=5&per_page=10",
		"/events/table/row?loaded_from_page=5&loaded_through_page=6&per_page=10",
	} {
		t.Run(url, func(t *testing.T) {
			instance := resolveOutOfRangeTable(t, 25, url, func(d *TableDefinition[tableDriverContextModel]) {
				d.InfiniteScroll()
			})
			if got := len(instance.TableRowInstances); got != 0 {
				t.Fatalf("rows = %d, want 0 for an append past the end", got)
			}
		})
	}
}

// An infinite table whose rows were removed while it showed the last of them
// refreshes, reloads or reopens past the end. It gets the last pages that
// exist, as many as it asked for, instead of an empty table.
func TestInfiniteTableRefreshPastEndFallsBackToTheLastPages(t *testing.T) {
	for _, tt := range []struct {
		url       string
		firstID   uint
		rows      int
		fromPage  int
		rowNumber int
	}{
		{url: "/events/table/row?live_refresh=true&loaded_from_page=5&loaded_through_page=6&per_page=10", firstID: 11, rows: 15, fromPage: 2, rowNumber: 11},
		{url: "/events/table/data?loaded_from_page=5&loaded_through_page=6&per_page=10", firstID: 11, rows: 15, fromPage: 2, rowNumber: 11},
		{url: "/events?events_page=5&events_per_page=10", firstID: 21, rows: 5, fromPage: 3, rowNumber: 21},
	} {
		t.Run(tt.url, func(t *testing.T) {
			instance := resolveOutOfRangeTable(t, 25, tt.url, func(d *TableDefinition[tableDriverContextModel]) {
				d.InfiniteScroll()
			})
			if got := len(instance.TableRowInstances); got != tt.rows {
				t.Fatalf("rows = %d, want %d", got, tt.rows)
			}
			first := instance.TableRowInstances[0]
			if id := first.Model.(tableDriverContextModel).ID; id != tt.firstID {
				t.Fatalf("first row ID = %d, want %d", id, tt.firstID)
			}
			if first.RowNumber != tt.rowNumber || first.InfinitePage != tt.fromPage {
				t.Fatalf("first row is number %d on page %d, want %d on page %d", first.RowNumber, first.InfinitePage, tt.rowNumber, tt.fromPage)
			}
			if instance.LoadedFromPage != tt.fromPage || instance.LoadedThroughPage != 3 {
				t.Fatalf("pages %d to %d, want %d to 3", instance.LoadedFromPage, instance.LoadedThroughPage, tt.fromPage)
			}
		})
	}
}
