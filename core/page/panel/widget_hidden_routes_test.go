package panel_test

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/context/ctxTable"
	"github.com/iridiumgo/iridium/core/context/ctxWidget"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/core/table"
	tableAction "github.com/iridiumgo/iridium/core/table/action"
	"github.com/iridiumgo/iridium/core/tools"
	"github.com/iridiumgo/iridium/core/widget/chart"
	formWidget "github.com/iridiumgo/iridium/core/widget/form"
	tableWidget "github.com/iridiumgo/iridium/core/widget/table"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type hiddenWidgetRecord struct {
	ID     uint
	Status string
}

// routeRecorder is a mux that records every route registered through it with
// the handler it would serve, middleware applied as wrapper.MiddlewareMux does.
type routeRecorder struct {
	routes     *[]recordedRoute
	middleware []func(http.Handler) http.Handler
}

type recordedRoute struct {
	pattern string
	handler http.Handler
}

func (m routeRecorder) Handle(pattern string, handler http.Handler) {
	*m.routes = append(*m.routes, recordedRoute{pattern, tools.ChainHandlers(handler, m.middleware...)})
}

func (m routeRecorder) HandleFunc(pattern string, handler func(http.ResponseWriter, *http.Request)) {
	m.Handle(pattern, http.HandlerFunc(handler))
}

func (m routeRecorder) WithMiddleware(middleware ...func(http.Handler) http.Handler) wrapper.IMux {
	return routeRecorder{routes: m.routes, middleware: append(append([]func(http.Handler) http.Handler(nil), m.middleware...), middleware...)}
}

var routeWildcard = regexp.MustCompile(`\{([^}.$]+)(\.\.\.)?\}`)

// A widget hidden with SetHidden/SetHiddenFn is left off the page, but its
// routes stayed reachable to anyone who could open the page: a table widget
// hidden from guests still served them its rows and ran its row actions.
// Hidden can depend on the user, so every widget route now checks it per
// request and refuses a user the widget is hidden from (403, as a failed
// action Can check), before any of the widget's data is touched.
func TestHiddenWidgetRoutesRefuseTheUsersTheyAreHiddenFrom(t *testing.T) {
	defaults.RegisterDefaultViews()
	batch.RegisterUserType[hiddenWidgetRecord]()
	hiddenFromGuests := func(ctx *ctxWidget.Widget) bool {
		return ctx.GetRequest().Header.Get("X-Role") != "admin"
	}

	reached := map[string]int{}
	rows := []hiddenWidgetRecord{{ID: 1, Status: "open"}}
	records := slicedriver.NewSliceDriver(&rows, nil)

	orders := tableWidget.NewTableWidgetResolvable("orders", table.NewTable[hiddenWidgetRecord](nil).
		FEID("orders").
		RowActions(tableAction.NewRowActionResolvable[hiddenWidgetRecord]("archive", nil).
			Callback(func(*ctxTable.TableRowAction[hiddenWidgetRecord]) error {
				reached["row action"]++
				return nil
			})).
		DriverFn(func(*ctxDriver.TableResolve) (driver.IDriver[hiddenWidgetRecord], error) {
			reached["table driver"]++
			return records, nil
		}))
	orders.SetHiddenFn(hiddenFromGuests)

	settings := formWidget.NewFormWidgetResolvable("settings", form.NewForm[hiddenWidgetRecord](nil).
		FEID("settings").
		DriverFn(func(*ctxDriver.Resolve) (driver.IDriver[hiddenWidgetRecord], error) {
			reached["form driver"]++
			return records, nil
		}).
		Schema(components.NewSelectResolvable[hiddenWidgetRecord, string]("Status").
			SearchResultsUsing(func(*ctxForm.SelectSearch) ([]collections.Pair[string, string], error) {
				reached["select search"]++
				return nil, nil
			})))
	settings.SetHiddenFn(hiddenFromGuests)

	sales := chart.NewChartWidgetResolvable[*ctxWidget.Widget]("sales").
		ChartDataFn(func(*ctxWidget.Widget) map[string]any {
			reached["chart data"]++
			return map[string]any{}
		})
	sales.SetHiddenFn(hiddenFromGuests)

	page := panel.NewCustomPanelPage("Reports", "/reports").
		HeaderWidgets(orders, settings).
		FooterWidgets(sales)
	page.CompileRoute("")
	var registered []recordedRoute
	page.RegisterRoutes(routeRecorder{routes: &registered})

	// Each route the page registered for its widgets, called through the
	// handler it was registered with (the chart's route is not a clean path,
	// so a ServeMux would redirect it before any handler ran).
	type route struct {
		method, path string
		handler      http.Handler
	}
	var widgetRoutes []route
	var patterns []string
	for _, registration := range registered {
		patterns = append(patterns, registration.pattern)
		method, path, found := strings.Cut(registration.pattern, " ")
		if !found {
			method, path = http.MethodGet, registration.pattern
		}
		if !strings.Contains(path, "/orders") && !strings.Contains(path, "/settings") && !strings.Contains(path, "sales") {
			continue
		}
		widgetRoutes = append(widgetRoutes, route{method, path, registration.handler})
	}
	for _, want := range []string{"/orders/table/data", "/orders/table/row", "/archive", "/settings/form/action", "search/Status", "sales"} {
		found := false
		for _, r := range widgetRoutes {
			found = found || strings.Contains(r.path, want)
		}
		if !found {
			t.Fatalf("no widget route containing %q among %v", want, patterns)
		}
	}

	serve := func(role string, r route) *httptest.ResponseRecorder {
		request := httptest.NewRequest(r.method, "/", nil)
		for _, wildcard := range routeWildcard.FindAllStringSubmatch(r.path, -1) {
			value := "1"
			if wildcard[1] == "column" {
				value = "Status"
			}
			request.SetPathValue(wildcard[1], value)
		}
		request.Header.Set("X-Role", role)
		request.Header.Set("HX-Request", "true")
		response := httptest.NewRecorder()
		r.handler.ServeHTTP(response, request)
		return response
	}

	for _, r := range widgetRoutes {
		if response := serve("guest", r); response.Code != http.StatusForbidden {
			t.Errorf("guest %s %s: status %d, want 403", r.method, r.path, response.Code)
		}
	}
	if len(reached) != 0 {
		t.Fatalf("a guest's requests reached the hidden widgets: %v", reached)
	}

	for _, r := range widgetRoutes {
		if response := serve("admin", r); response.Code == http.StatusForbidden {
			t.Errorf("admin %s %s: status 403, the widget is visible to admins", r.method, r.path)
		}
	}
	for _, name := range []string{"table driver", "row action", "form driver", "select search", "chart data"} {
		if reached[name] == 0 {
			t.Errorf("an admin's requests never reached the %s", name)
		}
	}
}
