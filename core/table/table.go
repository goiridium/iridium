package table

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/network/wrapper"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/logger"
)

func RegisterRoutes[T core.Model](t *TableResolvable[T], mux wrapper.IMux) {
	mux.Handle(t.TableSlug, HandleTable(t))
	mux.Handle(t.DataSlug, HandleTableData(t))
	mux.Handle(t.RowSlug, HandleTableRows(t))
}

// HandleTableRows returns the HTTP handler for the rows-only endpoint, used by
// HTMX to refresh the table body without re-rendering the surrounding chrome
// (filters, pagination controls, search). Responds with an HTML fragment.
func HandleTableRows[T core.Model](t *TableResolvable[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		comp, err := bootstrap.ResolveComponentFromResolvableWithRequest[*TableResolvable[T], *TableInstance[T], *ctxDriver.Column](
			w, r, resolvers.TableResolverList, views.TableRow, t,
		)
		if err != nil {
			logger.Error("table rows resolve failed: " + err.Error())
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		if err := comp.Render(r.Context(), w); err != nil {
			logger.Error("table rows render failed: " + err.Error())
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}
}

// HandleTableData returns the HTTP handler for the data-section endpoint,
// which includes the rows plus pagination/empty-state markup but not the
// outer table shell. Used by HTMX after filter/search changes.
func HandleTableData[T core.Model](t *TableResolvable[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		comp, err := bootstrap.ResolveComponentFromResolvableWithRequest[*TableResolvable[T], *TableInstance[T], *ctxDriver.Column](
			w, r, resolvers.TableResolverList, views.TableViewData, t,
		)
		if err != nil {
			logger.Error("table data resolve failed: " + err.Error())
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		if err := comp.Render(r.Context(), w); err != nil {
			logger.Error("table data render failed: " + err.Error())
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}
}

// HandleTable returns the HTTP handler for the full table endpoint, rendering
// the complete component (headers, filters, data, pagination). This is the
// initial full-page load; subsequent interactions hit HandleTableData or
// HandleTableRows for partial updates.
func HandleTable[T core.Model](t *TableResolvable[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		comp, err := bootstrap.ResolveComponentFromResolvableWithRequest[*TableResolvable[T], templ.Component, *ctxDriver.Column](
			w, r, resolvers.TableResolverList, views.TableViewBase, t,
		)
		if err != nil {
			logger.Error("table resolve failed: " + err.Error())
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		if err := comp.Render(r.Context(), w); err != nil {
			logger.Error("table render failed: " + err.Error())
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}
}
