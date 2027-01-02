package pages_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/table"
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
