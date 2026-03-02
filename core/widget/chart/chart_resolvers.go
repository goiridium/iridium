package chart

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/context/ctxWidget"
)

func RegisterChartResolvers[T core.Model]() {
	bootstrap.RegisterContextFactory[*ChartWidgetResolvable[*ctxWidget.Widget], *ctxWidget.Widget](
		resolvers.ChartWidgetResolver,
		func(w http.ResponseWriter, r *http.Request, v *ChartWidgetResolvable[*ctxWidget.Widget]) (*ctxWidget.Widget, error) {
			return ctxWidget.NewWidgetContext(r, w), nil
		},
	)
	bootstrap.RegisterContextResolver[*ChartWidgetResolvable[*ctxWidget.Widget], *ChartWidgetConcrete, *ctxWidget.Widget](
		resolvers.ChartWidgetResolver,
		func(ctx *ctxWidget.Widget, v *ChartWidgetResolvable[*ctxWidget.Widget]) (*ChartWidgetConcrete, error) {
			return &ChartWidgetConcrete{
				WidgetConcrete: *v.WidgetResolvable.Resolve(ctx),
				Data:           v.GetData(ctx),
			}, nil
		},
	)

	// For widgets on form pages that need access to the form context. (ex: widget dependent on a current form value for its query)
	bootstrap.RegisterContextResolver[*ChartWidgetResolvable[*ctxForm.Field[T]], *ChartWidgetConcrete, *ctxForm.Field[T]](
		resolvers.ChartWidgetResolver,
		func(ctx *ctxForm.Field[T], v *ChartWidgetResolvable[*ctxForm.Field[T]]) (*ChartWidgetConcrete, error) {

			return &ChartWidgetConcrete{
				WidgetConcrete: *v.WidgetResolvable.Resolve(ctx),
				Data:           v.GetData(ctx),
			}, nil
		},
	)
}
