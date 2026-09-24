package table

import (
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	tableComponents "github.com/iridiumgo/iridium/core/table/column/components"
)

func resolveOutOfRangeTable(t *testing.T, rows int, url string, configure func(*TableDefinition[tableDriverContextModel])) *TableInstance[tableDriverContextModel] {
	t.Helper()
	models := make([]tableDriverContextModel, 0, rows)
	for i := 1; i <= rows; i++ {
		models = append(models, tableDriverContextModel{ID: uint(i), Name: fmt.Sprintf("row %d", i)})
	}
	definition := NewTable[tableDriverContextModel](slicedriver.NewSliceDriver(&models, nil)).
		FEID("events").
		Columns(tableComponents.NewTextColumnResolvable[tableDriverContextModel]("Name"))
	if configure != nil {
		configure(definition)
	}
	instance, err := bootstrap.ResolveConcreteWithRequest[*TableResolvable[tableDriverContextModel], *TableInstance[tableDriverContextModel], *ctxDriver.Column](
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
			if first := instance.TableRowInstances[0].Model.ID; first != 21 {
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

// Infinite tables append pages; an empty page past the end is the normal
// "no more rows" signal and must not be rewritten to the last page.
func TestInfiniteTableRowAppendPastEndStaysEmpty(t *testing.T) {
	instance := resolveOutOfRangeTable(t, 25, "/events/table/row?page=5&per_page=10", func(d *TableDefinition[tableDriverContextModel]) {
		d.InfiniteScroll()
	})
	if got := len(instance.TableRowInstances); got != 0 {
		t.Fatalf("rows = %d, want 0 for an append past the end", got)
	}
}
