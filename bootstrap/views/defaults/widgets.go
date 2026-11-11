package defaults

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/widget/chart"
	"github.com/goiridium/iridium/core/widget/form"

	"github.com/goiridium/iridium/bootstrap"
	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/core/widget/stats"
	widgetTable "github.com/goiridium/iridium/core/widget/table"
	viewWidgets "github.com/goiridium/iridium/view/core/widgets"
)

func widgetViews() {
	bootstrap.RegisterNamedView[*stats.StatsWidgetConcrete](
		views.StatWidget, func(u *stats.StatsWidgetConcrete) (templ.Component, error) {
			return viewWidgets.NewStatWidgets(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[*chart.ChartWidgetConcrete](
		views.ChartWidget, func(u *chart.ChartWidgetConcrete) (templ.Component, error) {
			return viewWidgets.NewChart(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[*form.FormWidgetInstance](
		views.FormWidget, func(u *form.FormWidgetInstance) (templ.Component, error) {
			return viewWidgets.NewFormWidget(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[*widgetTable.TableWidgetInstance](
		views.TableWidget, func(u *widgetTable.TableWidgetInstance) (templ.Component, error) {
			return viewWidgets.NewTableWidget(u).Component(), nil
		},
	)
}
