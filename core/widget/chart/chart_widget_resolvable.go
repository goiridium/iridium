package chart

import (
	"fmt"
	"math/rand"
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

// Getters
func (rw *ChartWidgetResolvable[Context]) GetData(ctx Context) map[string]any {
	return rw.Data.Get(ctx)
}

// Setters
func (rw *ChartWidgetResolvable[Context]) SetData(data any) *ChartWidgetResolvable[Context] {
	tools.SetFieldValue(&rw.Data, data)
	return rw
}

func (rw *ChartWidgetResolvable[Context]) SetType(_type any) *ChartWidgetResolvable[Context] {
	tools.SetFieldValue(&rw.Type, _type)
	return rw
}

func (rw *ChartWidgetResolvable[Context]) SetName(name any) *ChartWidgetResolvable[Context] {
	tools.SetFieldValue(&rw.Name, name)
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
	str := fmt.Sprintf("%d", rand.Int())
	mux.HandleFunc(
		"/widget/"+rw.Slug+str, func(w http.ResponseWriter, r *http.Request) {
			comp, err := bootstrap.ResolveComponentFromResolvableWithRequest[*ChartWidgetResolvable[Context], *ChartWidgetConcrete, Context](
				w, r, resolvers.ChartWidgetResolver, views.ChartWidget, rw,
			)
			if err != nil {
				logger.Assert(err.Error())
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				utils.RenderingError().Render(r.Context(), w)
				return
			}
			err = comp.Render(r.Context(), w)
			if err != nil {
				logger.Assert(err.Error())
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
		logger.Assert(err.Error())
		return utils.RenderingError()
	}
	return comp
}
