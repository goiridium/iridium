package defaults

import (
	"net/http"

	"github.com/a-h/templ"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	"github.com/asosick/iridium/bootstrap/views"
	iridiumContext "github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/widget/chart"
	"github.com/asosick/iridium/core/widget/stats"
	viewWidgets "github.com/asosick/iridium/view/widgets"
)

func widgets() {
	bootstrap.RegisterNamedResolver[chart.ChartWidgetResolvable](
		resolvers.ChartWidgetResolver,
		func(w http.ResponseWriter, r *http.Request, v chart.ChartWidgetResolvable) (bootstrap.Resolvable, error) {
			return bootstrap.ResolvableFunc(
				func(w http.ResponseWriter, r *http.Request) (any, error) {
					ctx := iridiumContext.NewWidgetContext(r, w)
					comp := v.Resolve(ctx)
					return comp, nil
				},
			), nil
		},
	)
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
