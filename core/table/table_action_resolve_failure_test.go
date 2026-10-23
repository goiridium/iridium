package table_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxTable"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/routes"
	"github.com/iridiumgo/iridium/core/table"
	tableAction "github.com/iridiumgo/iridium/core/table/action"
	tableComponents "github.com/iridiumgo/iridium/core/table/column/components"
	"github.com/iridiumgo/iridium/network/wrapper"
)

// failingSlug is a route that can't be built for the request, as a slug
// naming a route value the page doesn't have.
func failingSlug(string) routes.SlugResolver {
	return func(context.CustomContext) (string, error) { return "", errors.New("no such route value") }
}

// An action whose route can't be resolved came back as a nil *ActionConcrete
// inside a non-nil interface: the bulk action check `resolved == nil` let it
// through, and the header and row actions were appended unchecked, so the
// table panicked rendering it. The action is now left out (the failure is
// logged) and the table renders.
func TestTableLeavesOutActionsThatCannotResolve(t *testing.T) {
	rows := []renderedTableModel{{ID: 1, Status: "shipped"}}
	d := slicedriver.NewSliceDriver(&rows, nil)
	header := tableAction.NewHeaderActionResolvable[renderedTableModel]("export").
		Callback(func(*ctxTable.Table[renderedTableModel]) error { return nil })
	header.SetSlugResolver(failingSlug)
	bulk := tableAction.NewBulkActionResolvable[renderedTableModel]("archive", d).
		Callback(func(*ctxTable.TableBulkAction[renderedTableModel]) error { return nil })
	bulk.SetSlugResolver(failingSlug)
	row := tableAction.NewRowActionResolvable[renderedTableModel]("open", d).
		Callback(func(*ctxTable.TableRowAction[renderedTableModel]) error { return nil })
	row.SetSlugResolver(failingSlug)

	for name, definition := range map[string]*table.TableDefinition[renderedTableModel]{
		"header action": table.NewTable[renderedTableModel](d).FEID("events").HeaderActions(header),
		"bulk action":   table.NewTable[renderedTableModel](d).FEID("events").BulkActions(bulk),
		"row action":    table.NewTable[renderedTableModel](d).FEID("events").RowActions(row),
	} {
		t.Run(name, func(t *testing.T) {
			definition.Columns(tableComponents.NewTextColumnResolvable[renderedTableModel]("Status"))
			defaults.RegisterDefaultViews()
			batch.RegisterTableViews[renderedTableModel]()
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
