package resolvable

import (
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/util"
	"github.com/asosick/iridium/core/widget/concrete"
	"github.com/asosick/iridium/network/wrapper"
	"github.com/asosick/iridium/view/widgets"
	"net/http"
)

type ResolvableChartWidget struct {
	ResolvableWidget
	Data util.Resolvable[context.WidgetContext, map[string]any]
}

func NewResolvableChartWidget(slug string) *ResolvableChartWidget {
	return &ResolvableChartWidget{
		ResolvableWidget: *NewResolvableWidget(slug),
		Data:             util.Resolvable[context.WidgetContext, map[string]any]{StaticValue: map[string]any{}, IsStatic: true},
	}
}

// Getters
func (rw *ResolvableChartWidget) GetData(ctx *context.WidgetContext) map[string]any {
	return rw.Data.Get(ctx)
}

// Setters
func (rw *ResolvableChartWidget) SetData(data any) *ResolvableChartWidget {
	util.SetFieldValue(&rw.Data, data)
	return rw
}

func (rw *ResolvableChartWidget) Resolve(ctx *context.WidgetContext) *concrete.ConcreteChartWidget {
	return &concrete.ConcreteChartWidget{
		ConcreteWidget: concrete.ConcreteWidget{
			Slug:     rw.slug,
			Name:     rw.GetName(ctx),
			LazyLoad: rw.IsLazyLoad(ctx),
			Hidden:   rw.IsHidden(ctx),
		},
		Data: rw.GetData(ctx),
	}
}

func (rw *ResolvableChartWidget) RegisterRoutes(mux wrapper.Mux) {
	mux.HandleFunc(rw.GetSlug(), func(w http.ResponseWriter, r *http.Request) {
		ctx := context.NewWidgetContext(r, w)

		chartWidget := widgets.ChartWidget{ConcreteChartWidget: *rw.Resolve(ctx)}
		err := chartWidget.Component().Render(r.Context(), w)
		if err != nil {
			return
		}
	})
}
