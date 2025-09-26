package widget

import (
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/widget/chart"
)

func NewChart() *chart.ChartWidgetResolvable[*context.WidgetContext] {
	return chart.NewResolvableChartWidget[*context.WidgetContext]("joe").
		SetName("Chart").
		SetType("line")
}
