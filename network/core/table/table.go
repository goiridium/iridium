package table

import (
	"net/http"

	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/table"
	"github.com/iridiumgo/iridium/network/wrapper"
)

func HandleTableRows[T any](t *table.TableResolvable[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		comp, err := bootstrap.ResolveComponentFromResolvableWithRequest[*table.TableResolvable[T], *table.TableInstance[T], *context.ColumnContext](
			w, r, resolvers.TableResolverList, views.TableRow, t,
		)
		err = comp.Render(r.Context(), w)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}
}

// Getting close. Fic this bugs and push the resoltuon. ITable route shhow be handled separately than view.
// Make the view page actually handle the `list call, by place that where it loads the table and the surrounding shit in that page itself, not next to the other routes!

func HandleTableData[T any](t *table.TableResolvable[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		comp, err := bootstrap.ResolveComponentFromResolvableWithRequest[*table.TableResolvable[T], *table.TableInstance[T], *context.ColumnContext](
			w, r, resolvers.TableResolverList, views.TableViewData, t,
		)
		if err != nil {
			logger.Assert(err.Error())
			http.Error(w, err.Error(), 500)
			return
		}
		err = comp.Render(r.Context(), w)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}
}

func HandleTable[T any](t *table.TableResolvable[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		comp, err := bootstrap.ResolveComponentFromResolvableWithRequest[*table.TableResolvable[T], templ.Component, *context.ColumnContext](
			w, r, resolvers.TableResolverList, views.TableViewBase, t,
		)
		err = comp.Render(r.Context(), w)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}
}

// func Component[T any](t table.TableResolvable[T], w http.ResponseWriter, r *http.Request) templ.Component {
// 	w.Header().Set("Schema-Type", "text/html; charset=utf-8")
//
// 	comp, err := bootstrap.ResolveToComponent(w, r, resolvers.TableResolverList, views.TableViewBase, t)
//
// 	if err != nil {
// 		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
// 		return templ.NopComponent
// 	}
// 	return comp
// }

func RegisterRoutes[T any](t *table.TableResolvable[T], mux wrapper.IMux) {
	mux.Handle(t.Slug+"/table", HandleTable(t))
	mux.Handle(t.Slug+"/table/data", HandleTableData(t))
	mux.Handle(t.Slug+"/table/row", HandleTableRows(t))
	// Register Table Actions
	// for _, action := range t.ActionsArr {
	// 	mux.HandleFunc(action.GetSlug(), action.HandleRegisterFunc)
	// }
	// for _, action := range t.BulkActionsArr {
	// 	mux.HandleFunc(action.GetSlug(), action.HandleRegisterFunc)
	// }
}
