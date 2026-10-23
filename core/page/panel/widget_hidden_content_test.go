package panel_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/context/ctxWidget"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/core/table"
	tableComponents "github.com/iridiumgo/iridium/core/table/column/components"
	formWidget "github.com/iridiumgo/iridium/core/widget/form"
	tableWidget "github.com/iridiumgo/iridium/core/widget/table"
	"github.com/iridiumgo/iridium/network/wrapper"
)

// A page resolved each widget's content (its table query, its form's record)
// and only then dropped the widgets hidden from the request. A widget hidden
// from a user still loaded its data for them on every page view, and one
// whose content failed kept its slot with the rendering error, visible to
// the users it is hidden from.
func TestHiddenPageWidgetsAreNotLoadedForTheUsersTheyAreHiddenFrom(t *testing.T) {
	defaults.RegisterDefaultViews()
	configureFormState(t)
	batch.RegisterTableViews[hiddenWidgetRecord]()
	hiddenFromGuests := func(ctx *ctxWidget.Widget) bool {
		return ctx.GetRequest().Header.Get("X-Role") != "admin"
	}
	rows := []hiddenWidgetRecord{{ID: 1, Status: "awaiting-pickup"}}
	loaded := map[string]int{}

	orders := tableWidget.NewTableWidgetResolvable("orders", table.NewTable[hiddenWidgetRecord](nil).
		Columns(tableComponents.NewTextColumnResolvable[hiddenWidgetRecord]("Status")).
		DriverFn(func(*ctxDriver.TableResolve) (driver.IDriver[hiddenWidgetRecord], error) {
			loaded["orders"]++
			return slicedriver.NewSliceDriver(&rows, nil), nil
		})).
		HiddenFn(hiddenFromGuests)
	settings := formWidget.NewFormWidgetResolvable("settings", form.NewForm[hiddenWidgetRecord](nil).
		FillModel(func(*ctxForm.FormSubmit[hiddenWidgetRecord]) (*hiddenWidgetRecord, error) {
			loaded["settings"]++
			return nil, errors.New("settings store offline")
		}).
		Schema(components.NewInputResolvable[hiddenWidgetRecord, string]("Status"))).
		HiddenFn(hiddenFromGuests)

	page := panel.NewCustomPanelPage("Reports", "/reports").HeaderWidgets(orders, settings)
	page.CompileRoute("")
	mux := http.NewServeMux()
	page.RegisterRoutes(wrapper.NewGeneralMux(mux))
	serve := func(role string) string {
		request := httptest.NewRequest(http.MethodGet, "/reports", nil)
		request.Header.Set("X-Role", role)
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("%s: status %d, want 200", role, response.Code)
		}
		return response.Body.String()
	}

	body := serve("guest")
	if len(loaded) != 0 {
		t.Errorf("a guest's page view loaded the hidden widgets' data: %v", loaded)
	}
	if strings.Contains(body, "error rendering this component") || strings.Contains(body, "awaiting-pickup") {
		t.Errorf("a guest's page shows a hidden widget: %.300q", body)
	}

	body = serve("admin")
	if loaded["orders"] == 0 || !strings.Contains(body, "awaiting-pickup") {
		t.Errorf("an admin's page view did not load the orders table (loads %v)", loaded)
	}
	if loaded["settings"] == 0 || !strings.Contains(body, "error rendering this component") {
		t.Errorf("an admin's page view did not try the settings form (loads %v)", loaded)
	}
}
