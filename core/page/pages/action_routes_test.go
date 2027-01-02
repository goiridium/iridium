package pages_test

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/core/table/tableactions"
	"github.com/goiridium/iridium/network/wrapper"
)

type hall struct {
	ID   string
	Name string
}

// A page gave its actions the route it was built with, so one that was given
// another route afterwards left them behind. Beneath another record page, the
// route that RecordParam left behind has {id} in it twice, and an app whose
// form there had a searching select stopped as it started.
func TestAPagesActionsAreBeneathItsRoute(t *testing.T) {
	nothing := func(*ctxpanel.PanelPage) error { return nil }
	searching := form.New[hall](nil).Schema(fields.NewSelect[hall]("Name").
		SearchResultsUsing(func(*ctxform.SelectSearch) ([]collections.Pair[string, string], error) { return nil, nil }))
	for _, test := range []struct {
		name string
		page pages.IPanelPage
		want []string
	}{
		{"a custom page", pages.NewCustomPanelPage("Halls", "/old").HeaderActions(page.NewHeaderAction[any]("refresh").Callback(nothing)).Route("/halls"),
			[]string{"POST /site/halls/header-actions/refresh"}},
		{"a form page", pages.NewPanelFormPage("Halls", "/old", form.New[hall](nil)).HeaderActions(page.NewHeaderAction[hall]("refresh").Callback(nothing)).Route("/halls"),
			[]string{"POST /site/halls/header-actions/refresh"}},
		{"a table page", pages.NewPanelTablePage("Halls", "/old", table.New[hall](nil)).HeaderActions(page.NewHeaderAction[hall]("refresh").Callback(nothing)).Route("/halls"),
			[]string{"POST /site/halls/header-actions/refresh"}},
		{"a record page beneath another", pages.NewPanelFormRecordPage("Site", "/{id}/old", form.New[hall](nil)).NestedPages("halls",
			pages.NewPanelFormRecordPage("Hall", "/{id}/old", searching).
				HeaderActions(page.NewHeaderRecordAction[hall]("next").Callback(func(*ctxpanel.PanelPageRecord[hall]) error { return nil })).
				RecordParam("hall").
				Route("/{hall}/edit"),
		).Route("/{id}"),
			[]string{"POST /site/{id}/halls/{hall}/edit/header-actions/next", "POST /site/{id}/halls/{hall}/edit/actions/search/Name"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			test.page.CompileRoute("site")
			var registered []recordedRoute
			test.page.RegisterRoutes(routeRecorder{routes: &registered})
			var patterns []string
			for _, route := range registered {
				patterns = append(patterns, route.pattern)
				if strings.Contains(route.pattern, "/old") {
					t.Errorf("%s is beneath the route the page was built with", route.pattern)
				}
			}
			for _, want := range test.want {
				if !slices.Contains(patterns, want) {
					t.Errorf("no route %q among %q", want, patterns)
				}
			}
		})
	}
}

// A standalone table page registered its table's own routes and none of its
// actions', so every one of them answered 404. It has no panel around it, which
// has the dialogs that an action's form and its confirmation open in.
func TestAStandaloneTablePagesActionsAreReached(t *testing.T) {
	defaults.RegisterDefaultViews()
	configureFormState(t)
	halls := []hall{{ID: "7", Name: "Great hall"}}
	source := slicedriver.New(&halls, nil)
	ran, allowed := "", true
	page := pages.NewStandaloneTablePage("Halls", "/halls", table.New[hall](source).ID("halls").
		Columns(columns.NewText[hall]("Name")).
		HeaderActions(tableactions.NewHeaderAction[hall]("count").Callback(func(*ctxtable.Table[hall]) error {
			ran = "count"
			return nil
		})).
		RowActions(
			tableactions.NewRowAction[hall]("sweep").Callback(func(ctx *ctxtable.TableRowAction[hall]) error {
				ran = "sweep " + ctx.Model.ID
				return nil
			}),
			tableactions.NewRowAction[hall]("rename").ModalForm(form.New[hall](source).Schema(fields.NewInput[hall]("Name"))),
		).
		GroupedActions(tableactions.NewRowGroupedActions[hall]().MenuActions(
			tableactions.NewMenuAction[hall]("lock").Callback(func(ctx *ctxtable.TableRowAction[hall]) error {
				ran = "lock " + ctx.Model.ID
				return nil
			}),
		))).
		Authorize(auth.AllowWhen(func(*ctxpanel.PanelPage) bool { return allowed }))
	mux := http.NewServeMux()
	page.RegisterRoutes(wrapper.NewGeneralMux(mux))
	serve := func(method, address string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(method, address, nil)
		request.Header.Set("HX-Request", "true")
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		return response
	}
	shown, err := goquery.NewDocumentFromReader(serve(http.MethodGet, "/halls").Body)
	if err != nil {
		t.Fatal(err)
	}
	// What they open: a reload of the page's #content leaves it alone.
	for _, dialog := range []string{"#modal-content", "[data-iridium-dialog]"} {
		if all, replaced := shown.Find(dialog).Length(), shown.Find("#content "+dialog).Length(); all != 1 || replaced != 0 {
			t.Errorf("the page has %d of %s, %d of them in its content; want one around it", all, dialog, replaced)
		}
	}
	for action, test := range map[string]struct{ method, attribute, ran, body string }{
		"count":  {http.MethodPost, "hx-post", "count", ""},
		"sweep":  {http.MethodPost, "hx-post", "sweep 7", ""},
		"lock":   {http.MethodPost, "hx-post", "lock 7", ""},
		"rename": {http.MethodGet, "hx-get", "", `value="Great hall"`},
	} {
		address, _ := shown.Find(`[` + test.attribute + `*="/` + action + `"]`).Attr(test.attribute)
		if !strings.HasPrefix(address, "/halls/") {
			t.Errorf("%s: its address is %q, want it beneath /halls", action, address)
			continue
		}
		ran, allowed = "", true
		if response := serve(test.method, address); response.Code != http.StatusOK || ran != test.ran || !strings.Contains(response.Body.String(), test.body) {
			t.Errorf("%s: %s answered %d and ran %q, want it to run %q: %s", action, address, response.Code, ran, test.ran, response.Body)
		}
		ran, allowed = "", false
		if response := serve(test.method, address); response.Code != http.StatusForbidden || ran != "" {
			t.Errorf("%s: for someone the page refuses, %s answered %d and ran %q", action, address, response.Code, ran)
		}
	}
}
