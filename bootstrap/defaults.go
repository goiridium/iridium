package bootstrap

import (
	// Replace with your actual module paths
	// core concretes:
	// "github.com/your/module/core/table"
	// "github.com/your/module/core/form"
	// "github.com/your/module/core/widget/concrete"

	// default views:
	// viewtables "github.com/your/module/view/tables"
	// viewforms "github.com/your/module/view/forms"
	// viewwidgets "github.com/your/module/view/widgets"

	"github.com/a-h/templ"
	"github.com/asosick/iridium/core/widget/concrete"
	"github.com/asosick/iridium/presenter"
	"github.com/asosick/iridium/view/widgets"
)

func RegisterFrameworkDefaults(r *presenter.Registry) {
	presenter.RegisterView[concrete.ConcreteChartWidget](r, func(d concrete.ConcreteChartWidget) templ.Component {
		// Keep it simple; a real app will call a generated templ component here.
		a := widgets.ChartWidget{ConcreteChartWidget: d}
		return a.Component()
	})
}
