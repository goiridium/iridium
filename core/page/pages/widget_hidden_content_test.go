package pages_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxwidget"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/core/widget/formwidget"
	"github.com/goiridium/iridium/core/widget/tablewidget"
	"github.com/goiridium/iridium/network/wrapper"
)

// A page resolved each widget's content (its table query, its form's record)
// and only then dropped the widgets hidden from the request. A widget hidden
// from a user still loaded its data for them on every page view, and one
// whose content failed kept its slot with the rendering error, visible to
// the users it is hidden from.
func TestHiddenPageWidgetsAreNotLoadedForTheUsersTheyAreHiddenFrom(t *testing.T) {
	defaults.RegisterDefaultViews()
	configureFormState(t)
	hiddenFromGuests := func(ctx *ctxwidget.Widget) (bool, error) {
		return ctx.GetRequest().Header.Get("X-Role") != "admin", nil
	}
	rows := []hiddenWidgetRecord{{ID: 1, Status: "awaiting-pickup"}}
	// Two widgets load at the same time.
	var ordersLoaded, settingsLoaded atomic.Int32

	orders := tablewidget.New("orders", table.New[hiddenWidgetRecord](nil).
		Columns(columns.NewText[hiddenWidgetRecord]("Status")).
		DriverFn(func(*ctxdriver.TableResolve) (driver.IDriver[hiddenWidgetRecord], error) {
			ordersLoaded.Add(1)
			return slicedriver.New(&rows, nil), nil
		})).
		HiddenFn(hiddenFromGuests)
	settings := formwidget.New("settings", form.New[hiddenWidgetRecord](nil).
		FillModel(func(*ctxform.FormSubmit[hiddenWidgetRecord]) (*hiddenWidgetRecord, error) {
			settingsLoaded.Add(1)
			return nil, errors.New("settings store offline")
		}).
		Schema(fields.NewInput[hiddenWidgetRecord]("Status"))).
		HiddenFn(hiddenFromGuests)

	page := pages.NewCustomPanelPage("Reports", "/reports").HeaderWidgets(orders, settings)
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
	if orders, settings := ordersLoaded.Load(), settingsLoaded.Load(); orders+settings != 0 {
		t.Errorf("a guest's page view loaded the hidden widgets' data: %d orders tables, %d settings forms", orders, settings)
	}
	if strings.Contains(body, "error rendering this component") || strings.Contains(body, "awaiting-pickup") {
		t.Errorf("a guest's page shows a hidden widget: %.300q", body)
	}

	body = serve("admin")
	if ordersLoaded.Load() == 0 || !strings.Contains(body, "awaiting-pickup") {
		t.Errorf("an admin's page view did not load the orders table (loads %d)", ordersLoaded.Load())
	}
	if settingsLoaded.Load() == 0 || !strings.Contains(body, "error rendering this component") {
		t.Errorf("an admin's page view did not try the settings form (loads %d)", settingsLoaded.Load())
	}
}
