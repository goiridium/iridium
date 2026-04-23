package chart

import (
	"net/http"

	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/tools"
	"github.com/iridiumgo/iridium/core/widget"
	"github.com/iridiumgo/iridium/network/wrapper"
	"github.com/iridiumgo/iridium/view/utils"
)

type ChartWidgetResolvable[Context context.CustomContext] struct {
	widget.WidgetResolvable[Context]
	Type tools.Resolvable[Context, string]
	Data tools.Resolvable[Context, map[string]any]
}

func NewResolvableChartWidget[Context context.CustomContext](slug string) *ChartWidgetResolvable[Context] {
	return &ChartWidgetResolvable[Context]{
		WidgetResolvable: *widget.NewResolvableWidget[Context](slug),
		Data:             tools.Resolvable[Context, map[string]any]{StaticValue: map[string]any{}, IsStatic: true},
	}
}

// GetData resolves the data map for the given context.
func (rw *ChartWidgetResolvable[Context]) GetData(ctx Context) map[string]any {
	return rw.Data.Get(ctx)
}

// ChartData sets a static data map for the chart.
func (rw *ChartWidgetResolvable[Context]) ChartData(data map[string]any) *ChartWidgetResolvable[Context] {
	tools.SetFieldValue(&rw.Data, data)
	return rw
}

// ChartDataFn sets the chart data via a context-resolved callback.
func (rw *ChartWidgetResolvable[Context]) ChartDataFn(fn func(Context) map[string]any) *ChartWidgetResolvable[Context] {
	tools.SetFieldValue(&rw.Data, fn)
	return rw
}

// ChartType sets the chart type (e.g. "area", "bar", "line").
func (rw *ChartWidgetResolvable[Context]) ChartType(chartType string) *ChartWidgetResolvable[Context] {
	tools.SetFieldValue(&rw.Type, chartType)
	return rw
}

// ChartTypeFn sets the chart type via a context-resolved callback.
func (rw *ChartWidgetResolvable[Context]) ChartTypeFn(fn func(Context) string) *ChartWidgetResolvable[Context] {
	tools.SetFieldValue(&rw.Type, fn)
	return rw
}

// WidgetName sets a static display name for the widget.
func (rw *ChartWidgetResolvable[Context]) WidgetName(name string) *ChartWidgetResolvable[Context] {
	tools.SetFieldValue(&rw.Name, name)
	return rw
}

// WidgetNameFn sets the display name via a context-resolved callback.
func (rw *ChartWidgetResolvable[Context]) WidgetNameFn(fn func(Context) string) *ChartWidgetResolvable[Context] {
	tools.SetFieldValue(&rw.Name, fn)
	return rw
}

func (rw *ChartWidgetResolvable[Context]) ResolveViaRequest(r *http.Request, w http.ResponseWriter) widget.IWidgetConcrete {
	return bootstrap.MustResolveConcreteWithRequest[*ChartWidgetResolvable[Context], *ChartWidgetConcrete, Context](
		w, r, resolvers.ChartWidgetResolver, rw,
	)
}

func (rw *ChartWidgetResolvable[Context]) Resolve(ctx Context) widget.IWidgetConcrete {
	return bootstrap.MustResolveConcreteWithContext[*ChartWidgetResolvable[Context], *ChartWidgetConcrete, Context](
		ctx, resolvers.ChartWidgetResolver, rw,
	)
}

func (rw *ChartWidgetResolvable[Context]) RegisterRoutes(mux wrapper.IMux) {
	mux.HandleFunc(
		"/widget/"+rw.Slug, func(w http.ResponseWriter, r *http.Request) {
			comp, err := bootstrap.ResolveComponentFromResolvableWithRequest[*ChartWidgetResolvable[Context], *ChartWidgetConcrete, Context](
				w, r, resolvers.ChartWidgetResolver, views.ChartWidget, rw,
			)
			if err != nil {
				logger.Error("chart widget resolve failed: " + err.Error())
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				utils.RenderingError().Render(r.Context(), w)
				return
			}
			if err := comp.Render(r.Context(), w); err != nil {
				logger.Error("chart widget render failed: " + err.Error())
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				utils.RenderingError().Render(r.Context(), w)
				return
			}
		},
	)
}

func (rw *ChartWidgetResolvable[Context]) Component(w http.ResponseWriter, r *http.Request) templ.Component {
	comp, err := bootstrap.ResolveComponentFromResolvableWithRequest[*ChartWidgetResolvable[Context], *ChartWidgetConcrete, Context](
		w, r, resolvers.ChartWidgetResolver, views.ChartWidget, rw,
	)
	if err != nil {
		logger.Error("chart widget resolve failed: " + err.Error())
		return utils.RenderingError()
	}
	return comp
}
