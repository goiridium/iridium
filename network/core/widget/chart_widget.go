package widget

import (
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/widget/resolvable"
	"github.com/asosick/iridium/network/wrapper"
	"github.com/asosick/iridium/view/widgets"
	"net/http"
)

func RegisterRoutes(mux wrapper.Mux, widget resolvable.ResolvableChartWidget) {
	mux.HandleFunc(widget.GetSlug(), func(w http.ResponseWriter, r *http.Request) {
		ctx := context.NewWidgetContext(r, w)

		chartWidget := widgets.ChartWidget{ConcreteChartWidget: *widget.Resolve(ctx)}
		err := chartWidget.Component().Render(r.Context(), w)
		if err != nil {
			return
		}
	})
}
