package defaults

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/widget/chart"
	"github.com/goiridium/iridium/core/widget/form"

	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/core/widget/stats"
	widgetTable "github.com/goiridium/iridium/core/widget/table"
	"github.com/goiridium/iridium/internal/registry"
	viewWidgets "github.com/goiridium/iridium/view/core/widgets"
)

func widgetViews() {
	registry.RegisterNamedView[*stats.StatsWidgetConcrete](
		views.StatWidget, func(u *stats.StatsWidgetConcrete) (templ.Component, error) {
			return viewWidgets.NewStatWidgets(u).Component(), nil
		},
	)
	registry.RegisterNamedView[*chart.ChartWidgetConcrete](
		views.ChartWidget, func(u *chart.ChartWidgetConcrete) (templ.Component, error) {
			return viewWidgets.NewChart(u).Component(), nil
		},
	)
	registry.RegisterNamedView[*form.FormWidgetInstance](
		views.FormWidget, func(u *form.FormWidgetInstance) (templ.Component, error) {
			return viewWidgets.NewFormWidget(u).Component(), nil
		},
	)
	registry.RegisterNamedView[*widgetTable.TableWidgetInstance](
		views.TableWidget, func(u *widgetTable.TableWidgetInstance) (templ.Component, error) {
			return viewWidgets.NewTableWidget(u).Component(), nil
		},
	)
}
