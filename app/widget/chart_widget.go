package widget

import (
	"github.com/asosick/iridium/core/widget/chart"
)

func NewChart() *chart.ChartWidgetResolvable {
	return chart.NewResolvableChartWidget("joe").
		SetName("My Chart").
		SetType("line")
}
