package widgets

import (
	"github.com/asosick/iridium/core/widget/concrete"
)

type ChartWidget struct {
	concrete.ConcreteChartWidget
}

func NewChartWidget(u concrete.ConcreteChartWidget) *ChartWidget {
	return &ChartWidget{
		ConcreteChartWidget: u,
	}
}
