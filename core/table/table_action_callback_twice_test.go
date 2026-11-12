package table_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/core/context/ctxTable"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/table"
	tableAction "github.com/goiridium/iridium/core/table/action"
	"github.com/goiridium/iridium/network/wrapper"
)

// Each Callback call registered the action's route again, so an action given
// a callback twice (a base action whose callback is overridden) panicked at
// startup: the route "conflicts with" itself. A later Callback replaces the
// first.
func TestActionCallbackCanBeReplaced(t *testing.T) {
	rows := []renderedTableModel{{ID: 1, Status: "shipped"}}
	d := slicedriver.NewSliceDriver(&rows, nil)
	ran := ""
	definition := table.NewTable[renderedTableModel](d).FEID("events").
		RowActions(tableAction.NewRowActionResolvable[renderedTableModel]("archive").Driver(d).
			Callback(func(*ctxTable.TableRowAction[renderedTableModel]) error { ran = "first"; return nil }).
			Callback(func(*ctxTable.TableRowAction[renderedTableModel]) error { ran = "second"; return nil }))

	mux := http.NewServeMux()
	func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				t.Fatalf("registering the action's routes panicked: %v", fmt.Sprint(recovered))
			}
		}()
		definition.Actionable.Execute(wrapper.NewGeneralMux(mux))
	}()

	request := httptest.NewRequest(http.MethodPost, "/actions/table/actions/1/archive", nil)
	request.Header.Set("HX-Request", "true")
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	if response.Code != http.StatusOK || ran != "second" {
		t.Fatalf("status %d, ran %q; want the second callback", response.Code, ran)
	}
}
