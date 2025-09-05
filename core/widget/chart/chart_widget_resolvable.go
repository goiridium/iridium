package chart

import (
	"fmt"
	"math/rand"
	"net/http"

	"github.com/a-h/templ"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	"github.com/asosick/iridium/bootstrap/views"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/util"
	"github.com/asosick/iridium/core/widget"
	"github.com/asosick/iridium/network/wrapper"
)

type ResolvableChartWidget struct {
	widget.ResolvableWidget
	Type util.Resolvable[context.WidgetContext, string]
	Data util.Resolvable[context.WidgetContext, map[string]any]
}

func NewResolvableChartWidget(slug string) *ResolvableChartWidget {
	return &ResolvableChartWidget{
		ResolvableWidget: *widget.NewResolvableWidget(slug),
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

func (rw *ResolvableChartWidget) SetType(_type any) *ResolvableChartWidget {
	util.SetFieldValue(&rw.Type, _type)
	return rw
}

func (rw *ResolvableChartWidget) SetName(name any) *ResolvableChartWidget {
	util.SetFieldValue(&rw.Name, name)
	return rw
}

func (rw *ResolvableChartWidget) Resolve(ctx *context.WidgetContext) widget.IConcreteWidget {
	return &ConcreteChartWidget{
		ConcreteWidget: *rw.ResolvableWidget.Resolve(ctx),
		Data:           rw.GetData(ctx),
	}
}

func (rw *ResolvableChartWidget) RegisterRoutes(mux wrapper.Mux) {
	str := fmt.Sprintf("%d", rand.Int())
	mux.HandleFunc(
		"/widget/"+rw.Slug+str, func(w http.ResponseWriter, r *http.Request) {
			comp := util.UnwrapComponent(
				bootstrap.ResolveToComponent(
					w, r, resolvers.ChartWidgetResolver,
					views.ChartWidget, rw,
				),
			)
			err := comp.Render(r.Context(), w)
			if err != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
		},
	)
}

func (rw *ResolvableChartWidget) Component(w http.ResponseWriter, r *http.Request) templ.Component {
	return util.UnwrapComponent(
		bootstrap.ResolveToComponent(
			w, r, resolvers.ChartWidgetResolver, views.ChartWidget, rw,
		),
	)
}
