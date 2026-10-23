package panel_test

import (
	"net/http"
	"path"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/core/context/ctxWidget"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/core/table"
	"github.com/iridiumgo/iridium/core/widget/chart"
	formWidget "github.com/iridiumgo/iridium/core/widget/form"
	"github.com/iridiumgo/iridium/core/widget/stats"
	tableWidget "github.com/iridiumgo/iridium/core/widget/table"
)

// The chart widget registered "/widget/" + its slug, which under a page is
// "/widget//reportssales": outside the page, and not a clean path, so
// net/http redirects it before any handler runs. Nothing called it. Every
// route a page registers for its widgets must be a clean path beneath the
// page (where the page's middleware and access checks apply).
func TestPageWidgetRoutesAreCleanPathsBeneathThePage(t *testing.T) {
	batch.RegisterTableViews[hiddenWidgetRecord]()
	page := panel.NewCustomPanelPage("Reports", "/reports").HeaderWidgets(
		chart.NewChartWidgetResolvable[*ctxWidget.Widget]("sales"),
		stats.NewStatsWidgetResolvable("visits"),
		tableWidget.NewTableWidgetResolvable("orders", table.NewTable[hiddenWidgetRecord](nil)),
		formWidget.NewFormWidgetResolvable("settings", form.NewForm[hiddenWidgetRecord](nil).
			Schema(components.NewInputResolvable[hiddenWidgetRecord, string]("Status"))),
	)
	page.CompileRoute("")
	var registered []recordedRoute
	page.RegisterRoutes(routeRecorder{routes: &registered})

	for _, registration := range registered {
		_, pattern, found := strings.Cut(registration.pattern, " ")
		if !found {
			pattern = registration.pattern
		}
		if pattern == "/reports" {
			continue
		}
		if !strings.HasPrefix(pattern, "/reports/") || path.Clean(pattern) != pattern {
			t.Errorf("widget route %q is not a clean path beneath the page", registration.pattern)
		}
	}
}

// A widget listed twice on a page (header and footer) is one widget with one
// set of routes: registering the page must not register them twice, which a
// ServeMux refuses with a panic.
func TestWidgetListedTwiceOnAPageRegistersItsRoutesOnce(t *testing.T) {
	batch.RegisterTableViews[hiddenWidgetRecord]()
	rows := []hiddenWidgetRecord{{ID: 1, Status: "open"}}
	orders := tableWidget.NewTableWidgetResolvable("orders", table.NewTable[hiddenWidgetRecord](slicedriver.NewSliceDriver(&rows, nil)))
	page := panel.NewCustomPanelPage("Reports", "/reports").HeaderWidgets(orders).FooterWidgets(orders)

	response, panicked := servePage(t, page, http.MethodGet, "/reports")
	if panicked != nil || response.Code != http.StatusOK {
		t.Fatalf("status %d, panic %v; want 200", response.Code, panicked)
	}
	if got := orders.GetSlug(); got != "/reports/orders" {
		t.Fatalf("widget slug = %q, want /reports/orders", got)
	}
}

// Chart and stats widgets kept a slug without a leading "/", so a page glued
// it to its own route: "/reportssales", outside the page, with the DOM id
// "chart-/reportssales". Every widget's slug starts with "/", as table and
// form widgets' did, and the chart's id is one a selector can name.
func TestChartAndStatsWidgetsSitBeneathThePage(t *testing.T) {
	sales := chart.NewChartWidgetResolvable[*ctxWidget.Widget]("sales")
	visits := stats.NewStatsWidgetResolvable("visits")
	page := panel.NewCustomPanelPage("Reports", "/reports").HeaderWidgets(sales, visits)

	response, panicked := servePage(t, page, http.MethodGet, "/reports")
	if panicked != nil || response.Code != http.StatusOK {
		t.Fatalf("status %d, panic %v; want 200", response.Code, panicked)
	}
	if sales.GetSlug() != "/reports/sales" || visits.GetSlug() != "/reports/visits" {
		t.Fatalf("widget slugs %q and %q, want /reports/sales and /reports/visits", sales.GetSlug(), visits.GetSlug())
	}
	if body := response.Body.String(); !strings.Contains(body, `id="chart-reports_sales"`) {
		t.Fatalf("the chart's id is not selector-friendly: %.400s", body)
	}
}
