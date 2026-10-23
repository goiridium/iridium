package table_test

import (
	"bytes"
	"html"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/table"
	tableComponents "github.com/iridiumgo/iridium/core/table/column/components"
	"github.com/iridiumgo/iridium/network/request"
)

func perPageTable(rows int) *table.TableDefinition[renderedTableModel] {
	models := make([]renderedTableModel, 0, rows)
	for i := 1; i <= rows; i++ {
		models = append(models, renderedTableModel{ID: uint(i), Status: "open"})
	}
	return table.NewTable[renderedTableModel](slicedriver.NewSliceDriver(&models, nil)).
		FEID("events").
		PerPage([]uint{25, 10, 50}).
		Columns(tableComponents.NewTextColumnResolvable[renderedTableModel]("Status"))
}

// PerPage documents its first option as the default page size. Requests
// without a page size used 10 instead: 10 rows under a page-size select whose
// value (10) was not the default, and not an option at all when the options
// left 10 out.
func TestTableUsesFirstPerPageOptionByDefault(t *testing.T) {
	t.Run("data route", func(t *testing.T) {
		body := responseBody(t, serveTable(t, perPageTable(40), "/events/table/data"))
		if got := strings.Count(body, "data-row-id="); got != 25 {
			t.Fatalf("rows = %d, want the default page size of 25", got)
		}
	})

	t.Run("explicit page size", func(t *testing.T) {
		body := responseBody(t, serveTable(t, perPageTable(40), "/events/table/data?per_page=10"))
		if got := strings.Count(body, "data-row-id="); got != 10 {
			t.Fatalf("rows = %d, want the requested 10", got)
		}
	})

	t.Run("stored page size", func(t *testing.T) {
		definition := perPageTable(80).
			Persist().
			LoadTableStateUsing(func(*ctxDriver.Column, string) (*request.TableRequest, error) {
				return &request.TableRequest{Page: 1, PerPage: 50}, nil
			}).
			SaveTableStateUsing(func(*ctxDriver.Column, string, request.TableRequest) error { return nil })
		body := responseBody(t, serveTable(t, definition, "/events/table/data"))
		if got := strings.Count(body, "data-row-id="); got != 50 {
			t.Fatalf("rows = %d, want the stored 50", got)
		}
	})

	t.Run("page render", func(t *testing.T) {
		defaults.RegisterDefaultViews()
		batch.RegisterTableViews[renderedTableModel]()
		request := httptest.NewRequest(http.MethodGet, "/events", nil)
		component := table.NewTableResolvable("/events", perPageTable(40)).ResolveRaw(httptest.NewRecorder(), request)
		var out bytes.Buffer
		if err := component.Render(request.Context(), &out); err != nil {
			t.Fatalf("render: %v", err)
		}
		markup := html.UnescapeString(out.String())
		if got := strings.Count(markup, "data-row-id="); got != 25 {
			t.Fatalf("rows = %d, want the default page size of 25", got)
		}
		for _, want := range []string{`"defaultPerPage":25`, `"perPage":25`} {
			if !strings.Contains(markup, want) {
				t.Fatalf("table config is missing %s", want)
			}
		}
	})
}
