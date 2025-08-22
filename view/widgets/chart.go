package widgets

import (
	"github.com/asosick/iridium/core/widget/chart"
)

type ChartWidget struct {
	chart.ConcreteChartWidget
}

func NewChartWidget(u chart.ConcreteChartWidget) *ChartWidget {
	return &ChartWidget{
		ConcreteChartWidget: u,
	}
}
