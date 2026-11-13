package resources

import (
	"github.com/goiridium/iridium/core/context/ctxWidget"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/widget/chart"
)

// newChartPage shows a chart widget above a table, for the specs that check
// the page's Content-Security-Policy. It is left out of the sidebar.
func newChartPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	chart.RegisterChartResolvers[City]()
	populations := chart.NewChartWidgetResolvable[*ctxWidget.Widget]("populations").
		ChartType("bar").
		ChartData(map[string]any{
			"categories": []string{"Edmonton", "Red Deer", "Kamloops"},
			"series":     []map[string]any{{"name": "Population", "data": []int{1_010_899, 100_844, 97_902}}},
		})
	return pages.NewPanelTablePage[City]("chart", "chart", getCityRowMenuTable(driver)).
		Title("Chart").
		Description("A chart widget above the table").
		HeaderWidgets(populations).
		NavHidden()
}
