package widget

import (
	"github.com/asosick/iridium/core/widget/resolvable"
	"github.com/asosick/iridium/network/wrapper"
	"github.com/asosick/iridium/presenter"
	"net/http"
)

func RegisterRoutes(mux wrapper.Mux, widget resolvable.ResolvableChartWidget) {
	mux.HandleFunc("/widgets/test", func(w http.ResponseWriter, r *http.Request) {
		resolvedWidget := resolvable.NewResolvableChartWidget("a")
		// widget.SetName("compact") // if you need a named view

		comp, err := presenter.SVC.PresentHTTP(r, w, resolvedWidget)
		if err != nil {
			http.Error(w, "present error: "+err.Error(), http.StatusInternalServerError)
			return
		}
		if err := comp.Render(r.Context(), w); err != nil {
			http.Error(w, "render error: "+err.Error(), http.StatusInternalServerError)
			return
		}
	})
}
