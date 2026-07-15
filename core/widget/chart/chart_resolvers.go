package chart

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	irctx "github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/context/ctxWidget"
	"github.com/iridiumgo/iridium/core/widget"
)

func RegisterChartResolvers[T core.Model]() {
	RegisterChartResolversWithContext[*ctxWidget.Widget]()
	RegisterChartResolversWithContext[*ctxForm.Field[T]]()
}

func RegisterChartResolversWithContext[Context irctx.CustomContext]() {
	widget.RegisterWidgetResolversWithContext[Context]()
	registerChartResolverOnce[*ChartWidgetResolvable[Context]](func() {
		registerChartResolver[Context]()
	})
}

func registerChartResolver[Context irctx.CustomContext]() {
	chartWidgetFactoryOnce.Do(func() {
		bootstrap.RegisterContextFactory[*ChartWidgetResolvable[*ctxWidget.Widget], *ctxWidget.Widget](
			resolvers.ChartWidgetResolver,
			func(w http.ResponseWriter, r *http.Request, v *ChartWidgetResolvable[*ctxWidget.Widget]) (*ctxWidget.Widget, error) {
				return ctxWidget.NewWidgetContext(r, w), nil
			},
		)
	})
	bootstrap.RegisterContextResolver[*ChartWidgetResolvable[Context], *ChartWidgetConcrete, Context](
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
