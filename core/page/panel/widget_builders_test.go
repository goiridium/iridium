package panel_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxWidget"
	"github.com/goiridium/iridium/core/page/panel"
	"github.com/goiridium/iridium/core/widget/chart"
	"github.com/goiridium/iridium/core/widget/stats"
	"github.com/goiridium/iridium/network/wrapper"
)

// Widget builders were named unlike fields and pages (SetName, SetHidden,
// SetHiddenFn, the chart's WidgetName) and returned the embedded base type, so
// a chain lost the widget's own builders. Widgets now take Label/LabelFn and
// Hidden/HiddenFn/Visible/VisibleFn like fields, each returning the widget's
// own type, and the page applies them per request.
func TestWidgetLabelAndVisibilityBuilders(t *testing.T) {
	defaults.RegisterDefaultViews()
	isAdmin := func(ctx *ctxWidget.Widget) bool { return ctx.GetRequest().Header.Get("X-Role") == "admin" }
	stat := func(title string) *stats.StatResolvable {
		return stats.NewStatResolvable(title).Title(title).Description("1")
	}

	page := panel.NewCustomPanelPage("Dashboard", "/dashboard").HeaderWidgets(
		chart.NewChartWidgetResolvable[*ctxWidget.Widget]("sales").Label("Monthly sales").ChartType("bar"),
		chart.NewChartWidgetResolvable[*ctxWidget.Widget]("visits").
			LabelFn(func(ctx *ctxWidget.Widget) string { return "Visits for " + ctx.GetRequest().Header.Get("X-Role") }).
			ChartType("line"),
		stats.NewStatsWidgetResolvable("always-hidden").Hidden().Stats(stat("Hidden stat")),
		stats.NewStatsWidgetResolvable("switched-off").Visible(false).Stats(stat("Switched off stat")),
		stats.NewStatsWidgetResolvable("shown-again").Hidden().Visible().Stats(stat("Shown again stat")),
		stats.NewStatsWidgetResolvable("admins").VisibleFn(isAdmin).Stats(stat("Admin stat")),
		stats.NewStatsWidgetResolvable("guests").HiddenFn(isAdmin).Stats(stat("Guest stat")),
	)
	page.CompileRoute("")
	mux := http.NewServeMux()
	page.RegisterRoutes(wrapper.NewGeneralMux(mux))

	for _, test := range []struct {
		role          string
		shown, absent []string
	}{
		{
			role:   "admin",
			shown:  []string{"Monthly sales", "Visits for admin", "Shown again stat", "Admin stat"},
			absent: []string{"Hidden stat", "Switched off stat", "Guest stat"},
		},
		{
			role:   "guest",
			shown:  []string{"Monthly sales", "Visits for guest", "Shown again stat", "Guest stat"},
			absent: []string{"Hidden stat", "Switched off stat", "Admin stat"},
		},
	} {
		request := httptest.NewRequest(http.MethodGet, "/dashboard", nil)
		request.Header.Set("X-Role", test.role)
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		body := response.Body.String()
		if response.Code != http.StatusOK {
			t.Fatalf("%s: status %d, want 200", test.role, response.Code)
		}
		for _, want := range test.shown {
			if !strings.Contains(body, want) {
				t.Errorf("%s: %q missing from the page", test.role, want)
			}
		}
		for _, unwanted := range test.absent {
			if strings.Contains(body, unwanted) {
				t.Errorf("%s: %q rendered, want it hidden", test.role, unwanted)
			}
		}
	}
}
