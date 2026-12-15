package table_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/core/table/tableactions"
	"github.com/goiridium/iridium/network/wrapper"
)

// A row action whose Authorize check fails as the table renders hides its
// button, and fails the table's request, as a HiddenFn's error does: the
// table answers with the error and none of its rows.
func TestAFailingActionCheckFailsTheTableThatRendersIt(t *testing.T) {
	rows := []renderedTableModel{{ID: 1, Status: "shipped"}, {ID: 2, Status: "pending"}}
	d := slicedriver.New(&rows, nil)
	definition := table.New[renderedTableModel](d).ID("events").RowActions(
		tableactions.NewRowAction[renderedTableModel]("archive").Driver(d).
			Callback(func(*ctxtable.TableRowAction[renderedTableModel]) error { return nil }).
			Authorize(func(*ctxtable.TableRowAction[renderedTableModel]) (auth.Response, error) {
				return auth.Allow(), errors.New("archive rules offline")
			}))
	definition.Columns(columns.NewText[renderedTableModel]("Status"))
	defaults.RegisterDefaultViews()
	mux := http.NewServeMux()
	definition.Actionable.Execute(wrapper.NewGeneralMux(mux))
	table.NewTableResolvable("/events", definition).RegisterRoutes(wrapper.NewGeneralMux(mux))

	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/events/table", nil))
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status %d, want 500 for the check's error", recorder.Code)
	}
	if body := recorder.Body.String(); strings.Contains(body, `data-row-id="1"`) {
		t.Error("the table sent its rows after an action's check failed")
	}
}
