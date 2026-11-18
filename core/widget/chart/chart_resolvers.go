package chart

import (
	"net/http"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxBase"
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/context/ctxWidget"
	"github.com/goiridium/iridium/core/widget"
	"github.com/goiridium/iridium/internal/registry"
)

func RegisterChartResolvers[T core.Model]() {
	RegisterChartResolversWithContext[*ctxWidget.Widget]()
	RegisterChartResolversWithContext[*ctxForm.Field[T]]()
}

func RegisterChartResolversWithContext[Context ctxBase.CustomContext]() {
	widget.RegisterWidgetResolversWithContext[Context]()
	registerChartResolverOnce[*ChartWidgetResolvable[Context]](func() {
		registerChartResolver[Context]()
	})
}

func registerChartResolver[Context ctxBase.CustomContext]() {
	chartWidgetFactoryOnce.Do(func() {
		registry.RegisterContextFactory[*ChartWidgetResolvable[*ctxWidget.Widget], *ctxWidget.Widget](
			resolvers.ChartWidgetResolver,
			func(w http.ResponseWriter, r *http.Request, v *ChartWidgetResolvable[*ctxWidget.Widget]) (*ctxWidget.Widget, error) {
				return ctxWidget.NewWidgetContext(r, w), nil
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
