package table

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/table"
	"github.com/iridiumgo/iridium/network/wrapper"
)

func HandleTableRows[T core.Model](t *table.TableResolvable[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		comp, err := bootstrap.ResolveComponentFromResolvableWithRequest[*table.TableResolvable[T], *table.TableInstance[T], *ctxDriver.ColumnContext](
			w, r, resolvers.TableResolverList, views.TableRow, t,
		)
		err = comp.Render(r.Context(), w)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}
}

func HandleTableData[T core.Model](t *table.TableResolvable[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		comp, err := bootstrap.ResolveComponentFromResolvableWithRequest[*table.TableResolvable[T], *table.TableInstance[T], *ctxDriver.ColumnContext](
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

func HandleTable[T core.Model](t *table.TableResolvable[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		comp, err := bootstrap.ResolveComponentFromResolvableWithRequest[*table.TableResolvable[T], templ.Component, *ctxDriver.ColumnContext](
			w, r, resolvers.TableResolverList, views.TableViewBase, t,
		)
		err = comp.Render(r.Context(), w)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}
}

func RegisterRoutes[T core.Model](t *table.TableResolvable[T], mux wrapper.IMux) {
	mux.Handle(t.TableSlug, HandleTable(t))
	mux.Handle(t.DataSlug, HandleTableData(t))
	mux.Handle(t.RowSlug, HandleTableRows(t))
}
