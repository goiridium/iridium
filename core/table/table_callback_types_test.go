package table_test

import (
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/context/ctxDriver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/table"
	tableComponents "github.com/goiridium/iridium/core/table/column/components"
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
	status := tableComponents.NewTextColumnResolvable[renderedTableModel]("Status")
	status.ColumnResolvable.CellAttributesFn(func(ctx *ctxDriver.TableCell[renderedTableModel]) templ.Attributes {
		return templ.Attributes{"data-cell-row": ctx.Model.ID}
	})
	definition := table.NewTable[renderedTableModel](slicedriver.NewSliceDriver(&models, nil)).
		FEID("events").
		PerPageFn(func(*ctxDriver.Column) []uint { return []uint{5, 50} }).
		PaginationStyleFn(func(*ctxDriver.Column) config.PaginationStyle { return config.PaginationStyleNone }).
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
