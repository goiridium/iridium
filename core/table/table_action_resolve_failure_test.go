package table_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxBase"
	"github.com/goiridium/iridium/core/context/ctxTable"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/routes"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/core/table/tableactions"
	"github.com/goiridium/iridium/network/wrapper"
)

// failingSlug is a route that can't be built for the request, as a slug
// naming a route value the page doesn't have.
func failingSlug(string) routes.SlugResolver {
	return func(ctxBase.CustomContext) (string, error) { return "", errors.New("no such route value") }
}

// An action whose route can't be resolved came back as a nil *ActionConcrete
// inside a non-nil interface: the bulk action check `resolved == nil` let it
// through, and the header and row actions were appended unchecked, so the
// table panicked rendering it. The action is now left out (the failure is
// logged) and the table renders.
func TestTableLeavesOutActionsThatCannotResolve(t *testing.T) {
	rows := []renderedTableModel{{ID: 1, Status: "shipped"}}
	d := slicedriver.New(&rows, nil)
	header := tableactions.NewHeaderActionResolvable[renderedTableModel]("export").
		Callback(func(*ctxTable.Table[renderedTableModel]) error { return nil })
	header.SetSlugResolver(failingSlug)
	bulk := tableactions.NewBulkActionResolvable[renderedTableModel]("archive").Driver(d).
		Callback(func(*ctxTable.TableBulkAction[renderedTableModel]) error { return nil })
	bulk.SetSlugResolver(failingSlug)
	row := tableactions.NewRowActionResolvable[renderedTableModel]("open").Driver(d).
		Callback(func(*ctxTable.TableRowAction[renderedTableModel]) error { return nil })
	row.SetSlugResolver(failingSlug)

	for name, definition := range map[string]*table.TableDefinition[renderedTableModel]{
		"header action": table.New[renderedTableModel](d).ID("events").HeaderActions(header),
		"bulk action":   table.New[renderedTableModel](d).ID("events").BulkActions(bulk),
		"row action":    table.New[renderedTableModel](d).ID("events").RowActions(row),
	} {
		t.Run(name, func(t *testing.T) {
			definition.Columns(columns.NewTextColumnResolvable[renderedTableModel]("Status"))
			defaults.RegisterDefaultViews()
			mux := http.NewServeMux()
			table.NewTableResolvable("/events", definition).RegisterRoutes(wrapper.NewGeneralMux(mux))
			recorder := httptest.NewRecorder()
			func() {
				defer func() {
					if recovered := recover(); recovered != nil {
						t.Fatalf("rendering the table panicked: %v", recovered)
					}
				}()
				mux.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/events/table", nil))
			}()
			if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), "shipped") {
				t.Fatalf("status %d; want the table rendered without the action", recorder.Code)
			}
		})
	}
}
