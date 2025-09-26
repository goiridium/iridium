package widgets

import (
	"github.com/iridiumgo/iridium/core/widget/chart"
)

type ChartWidget struct {
	chart.ChartWidgetConcrete
}

func NewChartWidget(u chart.ChartWidgetConcrete) *ChartWidget {
	return &ChartWidget{
		ChartWidgetConcrete: u,
	}
}
