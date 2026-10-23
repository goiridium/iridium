package widget_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/context/ctxTable"
	"github.com/iridiumgo/iridium/core/context/ctxWidget"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/table"
	tableAction "github.com/iridiumgo/iridium/core/table/action"
	tableComponents "github.com/iridiumgo/iridium/core/table/column/components"
	"github.com/iridiumgo/iridium/core/widget"
	tableWidget "github.com/iridiumgo/iridium/core/widget/table"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type registeredWidgetRecord struct {
	ID     uint
	Status string
}

// A widget registered on its own (a page's CustomRoutes, for a widget its own
// content renders) refuses its routes for the requests it is hidden from and
// serves its actions.
func TestRegisteredWidgetRefusesHiddenUsersAndServesItsActions(t *testing.T) {
	defaults.RegisterDefaultViews()
	batch.RegisterTableViews[registeredWidgetRecord]()
	rows := []registeredWidgetRecord{{ID: 1, Status: "awaiting-pickup"}}
	archived := 0
	orders := tableWidget.NewTableWidgetResolvable("orders", table.NewTable[registeredWidgetRecord](nil).
		Driver(slicedriver.NewSliceDriver(&rows, nil)).
		Columns(tableComponents.NewTextColumnResolvable[registeredWidgetRecord]("Status")).
		RowActions(tableAction.NewRowActionResolvable[registeredWidgetRecord]("archive", nil).
			Callback(func(*ctxTable.TableRowAction[registeredWidgetRecord]) error {
				archived++
				return nil
			}))).
		HiddenFn(func(ctx *ctxWidget.Widget) bool { return ctx.GetRequest().Header.Get("X-Role") != "admin" })

	base := http.NewServeMux()
	widget.Register(wrapper.NewGeneralMux(base), orders)

	serve := func(method, target, role string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(method, target, nil)
		request.Header.Set("HX-Request", "true")
		request.Header.Set("X-Role", role)
		response := httptest.NewRecorder()
		base.ServeHTTP(response, request)
		return response
	}

	const rowsRoute = "/orders/table/data"
	const archiveRoute = "/orders/actions/table/actions/1/archive"
	if response := serve(http.MethodGet, rowsRoute, "guest"); response.Code != http.StatusForbidden {
		t.Errorf("guest %s: status %d, want 403 (body %.120q)", rowsRoute, response.Code, response.Body.String())
	}
	if response := serve(http.MethodPost, archiveRoute, "guest"); response.Code != http.StatusForbidden || archived != 0 {
		t.Errorf("guest %s: status %d, archived %d; want 403 and nothing archived", archiveRoute, response.Code, archived)
	}
	if response := serve(http.MethodGet, rowsRoute, "admin"); response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "awaiting-pickup") {
		t.Errorf("admin %s: status %d, want 200 with the row (body %.120q)", rowsRoute, response.Code, response.Body.String())
	}
	if response := serve(http.MethodPost, archiveRoute, "admin"); response.Code == http.StatusNotFound || archived != 1 {
		t.Errorf("admin %s: status %d, archived %d; want the row action to run", archiveRoute, response.Code, archived)
	}
}
