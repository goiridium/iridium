package chart

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
)

func RegisterChartResolvers[T core.Model]() {
	bootstrap.RegisterContextFactory[*ChartWidgetResolvable[*context.WidgetContext], *context.WidgetContext](
		resolvers.ChartWidgetResolver,
		func(w http.ResponseWriter, r *http.Request, v *ChartWidgetResolvable[*context.WidgetContext]) (*context.WidgetContext, error) {
			return context.NewWidgetContext(r, w), nil
		},
	)
	bootstrap.RegisterContextResolver[*ChartWidgetResolvable[*context.WidgetContext], *ChartWidgetConcrete, *context.WidgetContext](
		resolvers.ChartWidgetResolver,
		func(ctx *context.WidgetContext, v *ChartWidgetResolvable[*context.WidgetContext]) (*ChartWidgetConcrete, error) {
			return &ChartWidgetConcrete{
				WidgetConcrete: *v.WidgetResolvable.Resolve(ctx),
				Data:           v.GetData(ctx),
			}, nil
		},
	)

	// For widgets on form pages that need access to the form context. (ex: widget dependent on a current form value for its query)
	bootstrap.RegisterContextResolver[*ChartWidgetResolvable[*ctxPage.FieldContext[T]], *ChartWidgetConcrete, *ctxPage.FieldContext[T]](
		resolvers.ChartWidgetResolver,
		func(ctx *ctxPage.FieldContext[T], v *ChartWidgetResolvable[*ctxPage.FieldContext[T]]) (*ChartWidgetConcrete, error) {

			return &ChartWidgetConcrete{
				WidgetConcrete: *v.WidgetResolvable.Resolve(ctx),
				Data:           v.GetData(ctx),
			}, nil
		},
	)
}
