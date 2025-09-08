package defaults

import (
	"github.com/a-h/templ"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/views"
	"github.com/asosick/iridium/core/widget/chart"
	"github.com/asosick/iridium/core/widget/stats"
	viewWidgets "github.com/asosick/iridium/view/widgets"
)

func widgetViews() {
	bootstrap.RegisterNamedView[chart.ChartWidgetConcrete](
		views.ChartWidget, func(u chart.ChartWidgetConcrete) (templ.Component, error) {
			return viewWidgets.NewChartWidget(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[stats.StatWidgetConcrete](
		views.StatWidget, func(u stats.StatWidgetConcrete) (templ.Component, error) {
			return viewWidgets.NewStatWidgets(u).Component(), nil
		},
	)
}
