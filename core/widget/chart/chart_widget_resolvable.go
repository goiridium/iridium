package chart

//
// import (
// 	"fmt"
// 	"math/rand"
// 	"net/http"
//
// 	"github.com/a-h/templ"
//
// 	"github.com/asosick/iridium/bootstrap"
// 	"github.com/asosick/iridium/bootstrap/resolvers"
// 	"github.com/asosick/iridium/bootstrap/views"
// 	"github.com/asosick/iridium/core/context"
// 	"github.com/asosick/iridium/core/util"
// 	"github.com/asosick/iridium/core/widget"
// 	"github.com/asosick/iridium/network/wrapper"
// )
//
// type ChartWidgetResolvable struct {
// 	widget.WidgetResolvable
// 	Type util.Resolvable[context.WidgetContext, string]
// 	Data util.Resolvable[context.WidgetContext, map[string]any]
// }
//
// func NewResolvableChartWidget(slug string) *ChartWidgetResolvable {
// 	return &ChartWidgetResolvable{
// 		WidgetResolvable: *widget.NewResolvableWidget(slug),
// 		Data:             util.Resolvable[context.WidgetContext, map[string]any]{StaticValue: map[string]any{}, IsStatic: true},
// 	}
// }
//
// // Getters
// func (rw *ChartWidgetResolvable) GetData(ctx *context.WidgetContext) map[string]any {
// 	return rw.Data.Get(ctx)
// }
//
// // Setters
// func (rw *ChartWidgetResolvable) SetData(data any) *ChartWidgetResolvable {
// 	util.SetFieldValue(&rw.Data, data)
// 	return rw
// }
//
// func (rw *ChartWidgetResolvable) SetType(_type any) *ChartWidgetResolvable {
// 	util.SetFieldValue(&rw.Type, _type)
// 	return rw
// }
//
// func (rw *ChartWidgetResolvable) SetName(name any) *ChartWidgetResolvable {
// 	util.SetFieldValue(&rw.Name, name)
// 	return rw
// }
//
// func (rw *ChartWidgetResolvable) Resolve(ctx *context.WidgetContext) widget.IWidgetConcrete {
// 	return &ChartWidgetConcrete{
// 		WidgetConcrete: *rw.WidgetResolvable.Resolve(ctx),
// 		Data:           rw.GetData(ctx),
// 	}
// }
//
// func (rw *ChartWidgetResolvable) RegisterRoutes(mux wrapper.IMux) {
// 	str := fmt.Sprintf("%d", rand.Int())
// 	mux.HandleFunc(
// 		"/widget/"+rw.Slug+str, func(w http.ResponseWriter, r *http.Request) {
// 			comp := util.UnwrapComponent(
// 				bootstrap.ResolveToComponent(
// 					w, r, resolvers.ChartWidgetResolver,
// 					views.ChartWidget, rw,
// 				),
// 			)
// 			err := comp.Render(r.Context(), w)
// 			if err != nil {
// 				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
// 			}
// 		},
// 	)
// }
//
// func (rw *ChartWidgetResolvable) Component(w http.ResponseWriter, r *http.Request) templ.Component {
// 	return util.UnwrapComponent(
// 		bootstrap.ResolveToComponent(
// 			w, r, resolvers.ChartWidgetResolver, views.ChartWidget, rw,
// 		),
// 	)
// }
