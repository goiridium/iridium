package panel_test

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
	"github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/core/table"
	tableAction "github.com/iridiumgo/iridium/core/table/action"
	tableComponents "github.com/iridiumgo/iridium/core/table/column/components"
	tableWidget "github.com/iridiumgo/iridium/core/widget/table"
)

type panelWidgetRecord struct {
	ID     uint
	Status string
}

// Panel.Widgets registered each widget's routes on the panel, but not the way
// a page registers them: the routes skipped the widget's Hidden check (a table
// widget hidden from guests served them its rows) and the widget's actions
// were never registered (its row actions answered 404).
func TestPanelWidgetsRefuseHiddenUsersAndServeTheirActions(t *testing.T) {
	defaults.RegisterDefaultViews()
	batch.RegisterUserType[panelWidgetRecord]()
	rows := []panelWidgetRecord{{ID: 1, Status: "awaiting-pickup"}}
	archived := 0
	orders := tableWidget.NewTableWidgetResolvable("orders", table.NewTable[panelWidgetRecord](nil).
		Driver(slicedriver.NewSliceDriver(&rows, nil)).
		Columns(tableComponents.NewTextColumnResolvable[panelWidgetRecord]("Status")).
		RowActions(tableAction.NewRowActionResolvable[panelWidgetRecord]("archive", nil).
			Callback(func(*ctxTable.TableRowAction[panelWidgetRecord]) error {
				archived++
				return nil
			}))).
		HiddenFn(func(ctx *ctxWidget.Widget) bool { return ctx.GetRequest().Header.Get("X-Role") != "admin" })

	base := http.NewServeMux()
	panel.NewPanel(base).Path("admin").Widgets(orders).RegisterRoutes()

	serve := func(method, target, role string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(method, target, nil)
		request.Header.Set("HX-Request", "true")
		request.Header.Set("X-Role", role)
		response := httptest.NewRecorder()
		base.ServeHTTP(response, request)
		return response
	}

	const rowsRoute = "/admin/orders/table/data"
	const archiveRoute = "/admin/orders/actions/table/actions/1/archive"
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
