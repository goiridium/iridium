package resources

import (
	"strings"

	"github.com/goiridium/iridium/core/context/ctxwidget"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/widget/chart"
)

// newChartPage shows a chart widget above a table, for the specs that check
// the page's Content-Security-Policy, and a chart that has values only when the
// request gives them (?arrivals=3,5). It is left out of the sidebar.
func newChartPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	chart.RegisterChartResolvers[City]()
	populations := chart.New[*ctxwidget.Widget]("populations").
		ChartType("bar").
		ChartData(map[string]any{
			"categories": []string{"Edmonton", "Red Deer", "Kamloops"},
			"series":     []map[string]any{{"name": "Population", "data": []int{1_010_899, 100_844, 97_902}}},
		})
	arrivals := chart.New[*ctxwidget.Widget]("arrivals").
		Label("Arrivals").
		ChartDataFn(func(ctx *ctxwidget.Widget) (map[string]any, error) {
			var values []string
			if given := ctx.Request.URL.Query().Get("arrivals"); given != "" {
				values = strings.Split(given, ",")
			}
			return map[string]any{
				"categories": []string{"Monday", "Tuesday"},
				"series":     []map[string]any{{"name": "Arrivals", "data": values}},
			}, nil
		})
	return pages.NewPanelTablePage[City]("chart", "chart", getCityRowMenuTable(driver)).
		Title("Chart").
		Description("A chart widget above the table").
		HeaderWidgets(populations, arrivals).
		NavHidden()
}
