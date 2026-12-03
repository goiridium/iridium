package chart

import (
	"net/http"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxwidget"
	"github.com/goiridium/iridium/core/widget"
	"github.com/goiridium/iridium/internal/registry"
)

func RegisterChartResolvers[T core.Model]() {
	RegisterChartResolversWithContext[*ctxwidget.Widget]()
	RegisterChartResolversWithContext[*ctxform.Field[T]]()
}

func RegisterChartResolversWithContext[Context ctxbase.CustomContext]() {
	widget.RegisterWidgetResolversWithContext[Context]()
	registerChartResolverOnce[*ChartWidgetResolvable[Context]](func() {
		registerChartResolver[Context]()
	})
}

func registerChartResolver[Context ctxbase.CustomContext]() {
	chartWidgetFactoryOnce.Do(func() {
		registry.RegisterContextFactory[*ChartWidgetResolvable[*ctxwidget.Widget], *ctxwidget.Widget](
			resolvers.ChartWidgetResolver,
			func(w http.ResponseWriter, r *http.Request, v *ChartWidgetResolvable[*ctxwidget.Widget]) (*ctxwidget.Widget, error) {
				return ctxwidget.NewWidgetContext(r, w), nil
			},
		)
	})
	registry.RegisterContextResolver[*ChartWidgetResolvable[Context], *ChartWidgetConcrete, Context](
		resolvers.ChartWidgetResolver,
		func(ctx Context, v *ChartWidgetResolvable[Context]) (*ChartWidgetConcrete, error) {
			return &ChartWidgetConcrete{
				WidgetConcrete: *v.WidgetResolvable.Resolve(ctx),
				Type:           v.Type.Get(ctx),
				Data:           v.GetData(ctx),
			}, nil
		},
	)
}
