package pages_test

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/context/ctxwidget"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/tableactions"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/core/widget/formwidget"
	"github.com/goiridium/iridium/core/widget/tablewidget"
	"github.com/goiridium/iridium/network/routes"
	"github.com/goiridium/iridium/network/wrapper"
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

// A widget hidden with Hidden/HiddenFn is left off the page, but its
// routes stayed reachable to anyone who could open the page: a table widget
// hidden from guests still served them its rows and ran its row actions.
// Hidden can depend on the user, so every widget route now checks it per
// request and refuses a user the widget is hidden from (403, as a failed
// action Authorize check), before any of the widget's data is touched.
func TestHiddenWidgetRoutesRefuseTheUsersTheyAreHiddenFrom(t *testing.T) {
	defaults.RegisterDefaultViews()
	hiddenFromGuests := func(ctx *ctxwidget.Widget) (bool, error) {
		return ctx.GetRequest().Header.Get("X-Role") != "admin", nil
	}

	reached := map[string]int{}
	rows := []hiddenWidgetRecord{{ID: 1, Status: "open"}}
	records := slicedriver.New(&rows, nil)

	orders := tablewidget.New("orders", table.New[hiddenWidgetRecord](nil).
		ID("orders").
		RowActions(tableactions.NewRowAction[hiddenWidgetRecord]("archive").
			Callback(func(*ctxtable.TableRowAction[hiddenWidgetRecord]) error {
				reached["row action"]++
				return nil
			})).
		DriverFn(func(*ctxdriver.TableResolve) (driver.IDriver[hiddenWidgetRecord], error) {
			reached["table driver"]++
			return records, nil
		})).
		HiddenFn(hiddenFromGuests)

	settings := formwidget.New("settings", form.New[hiddenWidgetRecord](nil).
		ID("settings").
		DriverFn(func(*ctxdriver.Resolve) (driver.IDriver[hiddenWidgetRecord], error) {
			reached["form driver"]++
			return records, nil
		}).
		Schema(fields.NewSelect[hiddenWidgetRecord]("Status").
			SearchResultsUsing(func(*ctxform.SelectSearch) ([]collections.Pair[string, string], error) {
				reached["select search"]++
				return nil, nil
			}))).
		HiddenFn(hiddenFromGuests)

	page := pages.NewCustomPanelPage("Reports", "/reports").
		HeaderWidgets(orders).
		FooterWidgets(settings)
	page.CompileRoute("")
	var registered []recordedRoute
	page.RegisterRoutes(routeRecorder{routes: &registered})

	// Each route the page registered for its widgets, called through the
	// handler it was registered with.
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
		if !strings.Contains(path, "/orders") && !strings.Contains(path, "/settings") {
			continue
		}
		widgetRoutes = append(widgetRoutes, route{method, path, registration.handler})
	}
	for _, want := range []string{"/orders/table/data", "/orders/table/row", "/orders/table/selection", "/archive", "/settings/form/action", "search/Status"} {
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
			if wildcard[1] == routes.TableColumnParam {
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
	for _, name := range []string{"table driver", "row action", "form driver", "select search"} {
		if reached[name] == 0 {
			t.Errorf("an admin's requests never reached the %s", name)
		}
	}
}
