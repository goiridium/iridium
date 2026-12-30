package defaults

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/widget/chart"
	"github.com/goiridium/iridium/core/widget/formwidget"

	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/core/widget/stats"
	"github.com/goiridium/iridium/core/widget/tablewidget"
	viewWidgets "github.com/goiridium/iridium/view/core/widgets"
)

func widgetViews() {
	register(
		views.StatWidget, func(u *stats.StatsWidgetConcrete) (templ.Component, error) {
			return viewWidgets.NewStatWidgets(u).Component(), nil
		},
	)
	register(
		views.ChartWidget, func(u *chart.ChartWidgetConcrete) (templ.Component, error) {
			return viewWidgets.NewChart(u).Component(), nil
		},
	)
	register(
		views.FormWidget, func(u *formwidget.FormWidgetInstance) (templ.Component, error) {
			return viewWidgets.NewFormWidget(u).Component(), nil
		},
	)
	register(
		views.TableWidget, func(u *tablewidget.TableWidgetInstance) (templ.Component, error) {
			return viewWidgets.NewTableWidget(u).Component(), nil
		},
	)
}
