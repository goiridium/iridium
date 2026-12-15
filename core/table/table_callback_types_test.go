package table_test

import (
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/core/table/config"
)

// PerPageFn and PaginationStyleFn took a row callback while the value they
// set is resolved per table, and CellAttributesFn a column callback for a
// per-cell value: the setter refused the callback (a panic in development)
// or dropped it (production). They now take the context the value is
// resolved with.
func TestTableCallbacksTakeTheContextTheyAreResolvedWith(t *testing.T) {
	models := make([]renderedTableModel, 0, 12)
	for i := 1; i <= 12; i++ {
		models = append(models, renderedTableModel{ID: uint(i), Status: "open"})
	}
	status := columns.NewText[renderedTableModel]("Status")
	status.ColumnResolvable.CellAttributesFn(func(ctx *ctxdriver.TableCell[renderedTableModel]) (templ.Attributes, error) {
		return templ.Attributes{"data-cell-row": ctx.Model.ID}, nil
	})
	definition := table.New[renderedTableModel](slicedriver.New(&models, nil)).
		ID("events").
		PerPageFn(func(*ctxdriver.Table) ([]uint, error) { return []uint{5, 50}, nil }).
		PaginationStyleFn(func(*ctxdriver.Table) (config.PaginationStyle, error) { return config.PaginationStyleNone, nil }).
		Columns(status)

	body := responseBody(t, serveTable(t, definition, "/events/table/data"))
	if got := strings.Count(body, "data-row-id="); got != 5 {
		t.Errorf("rows = %d, want PerPageFn's first page size, 5", got)
	}
	if !strings.Contains(body, `data-cell-row="3"`) {
		t.Errorf("CellAttributesFn's attribute is missing from the cells")
	}
	if strings.Contains(body, "ir-paginator-nav") {
		t.Errorf("PaginationStyleFn returned none, but pagination rendered")
	}
}
