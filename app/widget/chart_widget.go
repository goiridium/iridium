package widget

import (
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/widget/chart"
)

func NewChart() *chart.ChartWidgetResolvable[*context.WidgetContext] {
	return chart.NewResolvableChartWidget[*context.WidgetContext]("joe").
		SetName("My Chart").
		SetType("line")
}
