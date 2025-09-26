package widget

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/widget/table"
	"github.com/iridiumgo/iridium/network/wrapper"
)

func HandleTableWidget[T any](widget table.TableWidgetResolvable[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		comp, err := bootstrap.ResolveToComponent(w, r, resolvers.TableWidgetResolver, views.TableWidget, widget)
		err = comp.Render(r.Context(), w)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}
}

// func Component[T any](widget resolvable.TableWidgetResolvable[T], w http.ResponseWriter, r *http.Request) templ.Component {
//	comp, err := bootstrap.ResolveToComponent(w, r, bootstrap.TableWidgetResolver, bootstrap.TableWidget, widget)
//	if err != nil {
//		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
//		return utils.RenderingError()
//	}
//	return comp
// }

func RegisterRoutes[T any](mux wrapper.IMux, widget table.TableWidgetResolvable[T]) {
	mux.Handle(widget.GetSlug(), HandleTableWidget(widget))
}
