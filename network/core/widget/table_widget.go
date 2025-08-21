package widget

import (
	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/core/widget/resolvable"
	"github.com/asosick/iridium/network/wrapper"
	"net/http"
)

func HandleTableWidget[T any](widget resolvable.ResolvableTableWidget[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		comp, err := bootstrap.ResolveToComponent(w, r, bootstrap.TableWidgetResolver, bootstrap.TableWidget, widget)
		err = comp.Render(r.Context(), w)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}
}

func RegisterRoutes[T any](mux wrapper.Mux, widget resolvable.ResolvableTableWidget[T]) {
	mux.Handle(widget.GetSlug(), HandleTableWidget(widget))
}
