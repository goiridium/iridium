package resolvable

import (
	"fmt"
	"github.com/a-h/templ"
	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/util"
	"github.com/asosick/iridium/core/widget"
	"github.com/asosick/iridium/core/widget/concrete"
	"github.com/asosick/iridium/network/wrapper"
	"math/rand"
	"net/http"
)

type ResolvableChartWidget struct {
	ResolvableWidget
	Type util.Resolvable[context.WidgetContext, string]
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

func (rw *ResolvableChartWidget) SetType(_type any) *ResolvableChartWidget {
	util.SetFieldValue(&rw.Type, _type)
	return rw
}

func (rw *ResolvableChartWidget) SetName(name any) *ResolvableChartWidget {
	util.SetFieldValue(&rw.name, name)
	return rw
}

func (rw *ResolvableChartWidget) Resolve(ctx *context.WidgetContext) widget.IConcreteWidget {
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
	str := fmt.Sprintf("%d", rand.Int())
	mux.HandleFunc("/widget/"+rw.slug+str, func(w http.ResponseWriter, r *http.Request) {
		comp := util.UnwrapComponent(bootstrap.ResolveToComponent(w, r, bootstrap.ChartWidgetResolver, bootstrap.ChartWidget, rw))
		err := comp.Render(r.Context(), w)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		}
	})
}

func (rw *ResolvableChartWidget) Component(w http.ResponseWriter, r *http.Request) templ.Component {
	return util.UnwrapComponent(bootstrap.ResolveToComponent(w, r, bootstrap.ChartWidgetResolver, bootstrap.ChartWidget, rw))
}
