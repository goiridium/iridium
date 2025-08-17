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
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/widget/concrete"
	"github.com/asosick/iridium/core/widget/resolvable"
	"github.com/asosick/iridium/presenter"
	"github.com/asosick/iridium/view/widgets"
)

func RegisterFrameworkDefaults(r *presenter.Registry) {
	presenter.RegisterResolver[*resolvable.ResolvableChartWidget, concrete.ConcreteChartWidget](r,
		func(in *resolvable.ResolvableChartWidget, p presenter.ResolveParams) (concrete.ConcreteChartWidget, error) {
			// Build your custom HTTP wrapper
			ctx := &context.WidgetContext{
				Context: context.NewContext(p.Request, p.Writer),
			}
			out := in.Resolve(ctx)
			return *out, nil
		},
	)

	// 2) Register the view that renders the concrete model.
	presenter.RegisterView[concrete.ConcreteChartWidget](r, func(d concrete.ConcreteChartWidget) templ.Component {
		widget := widgets.ChartWidget{ConcreteChartWidget: d}
		return widget.Component()
	})

}
