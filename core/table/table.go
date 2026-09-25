package table

import (
	"net/http"
	"net/url"
	"strconv"

	"github.com/a-h/templ"
	context2 "github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/table/column"
	"github.com/iridiumgo/iridium/network/request"
	"github.com/iridiumgo/iridium/network/wrapper"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/logger"
	coreNet "github.com/iridiumgo/iridium/core/net"
	"github.com/iridiumgo/iridium/i18n"
)

func RegisterRoutes[T core.Model](t *TableResolvable[T], mux wrapper.IMux) {
	mux.Handle(t.TableSlug, HandleTable(t))
	mux.Handle(t.DataSlug, HandleTableData(t))
	mux.Handle(t.RowSlug, HandleTableRows(t))
	mux.Handle(t.InlineUpdateSlug, HandleInlineTableUpdate(t))
}

// HandleInlineTableUpdate dispatches a cell update only to a registered inline
// column. Client-provided column names never select arbitrary model fields.
func HandleInlineTableUpdate[T core.Model](t *TableResolvable[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			i18n.Error(r.Context(), w, "errors.method_not_allowed", http.StatusMethodNotAllowed)
			return
		}

		resolvable, ok := t.TableDefinition.ColumnsMap.Get(r.PathValue("column"))
		if !ok {
			http.NotFound(w, r)
			return
		}
		editable, ok := resolvable.(column.IInlineEditableResolvable[T])
		if !ok {
			http.NotFound(w, r)
			return
		}

		tableRequest := tableRequestFromInlineUpdate(r)
		// A column excluded for this request is not rendered, so it cannot be
		// edited either.
		columnCtx := ctxDriver.NewColumnContext(r, w, tableRequest)
		columnCtx.TableFEID = r.URL.Query().Get("feid")
		if resolvable.ShouldHide(columnCtx) {
			http.NotFound(w, r)
			return
		}
		d, err := t.TableDefinition.ModelDriver.Resolve(&ctxDriver.TableResolve{
			Context:      context2.NewContext(r, w),
			TableRequest: tableRequest,
		})
		if err != nil || d == nil {
			if err != nil {
				i18n.Error(r.Context(), w, coreNet.ErrorTranslationKey(err), coreNet.ErrorStatus(err))
				return
			}
			i18n.Error(r.Context(), w, "errors.table_unavailable", http.StatusInternalServerError)
			return
		}
		editable.HandleInlineUpdate(w, r, d)
	}
}

func tableRequestFromInlineUpdate(r *http.Request) request.TableRequest {
	feID := r.URL.Query().Get("feid")
	currentURL := r.Header.Get("HX-Current-URL")
	if currentURL == "" {
		return request.NewTableRequestForTable(r, feID)
	}
	parsed, err := url.Parse(currentURL)
	if err != nil {
		return request.NewTableRequestForTable(r, feID)
	}
	currentRequest := r.Clone(r.Context())
	currentRequest.URL = parsed
	return request.NewTableRequestForTable(currentRequest, feID)
}

// HandleTableRows returns the HTTP handler for the rows-only endpoint, used by
// HTMX to refresh the table body without re-rendering the surrounding chrome
// (filters, pagination controls, search). Responds with an HTML fragment.
func HandleTableRows[T core.Model](t *TableResolvable[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		echoTableRequestGeneration(w, r)

		comp, err := bootstrap.ResolveComponentFromResolvableWithRequest[*TableResolvable[T], *TableInstance[T], *ctxDriver.Column](
			w, r, resolvers.TableResolverList, views.TableViewRow, t,
		)
		if err != nil {
			logger.Error("table rows resolve failed: " + err.Error())
			i18n.Error(r.Context(), w, coreNet.ErrorTranslationKey(err), coreNet.ErrorStatus(err))
			return
		}
		if err := comp.Render(r.Context(), w); err != nil {
			logger.Error("table rows render failed: " + err.Error())
			i18n.Error(r.Context(), w, "errors.internal", http.StatusInternalServerError)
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
		echoTableRequestGeneration(w, r)
		comp, err := bootstrap.ResolveComponentFromResolvableWithRequest[*TableResolvable[T], *TableInstance[T], *ctxDriver.Column](
			w, r, resolvers.TableResolverList, views.TableViewData, t,
		)
		if err != nil {
			logger.Error("table data resolve failed: " + err.Error())
			i18n.Error(r.Context(), w, coreNet.ErrorTranslationKey(err), coreNet.ErrorStatus(err))
			return
		}
		if err := comp.Render(r.Context(), w); err != nil {
			logger.Error("table data render failed: " + err.Error())
			i18n.Error(r.Context(), w, "errors.internal", http.StatusInternalServerError)
			return
		}
	}
}

func echoTableRequestGeneration(w http.ResponseWriter, r *http.Request) {
	generation, err := strconv.ParseUint(r.URL.Query().Get("request_generation"), 10, 64)
	const maxJavaScriptSafeInteger = uint64(1<<53 - 1)
	if err != nil || generation == 0 || generation > maxJavaScriptSafeInteger {
		return
	}
	w.Header().Set("X-Iridium-Table-Generation", strconv.FormatUint(generation, 10))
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
			i18n.Error(r.Context(), w, coreNet.ErrorTranslationKey(err), coreNet.ErrorStatus(err))
			return
		}
		if err := comp.Render(r.Context(), w); err != nil {
			logger.Error("table render failed: " + err.Error())
			i18n.Error(r.Context(), w, "errors.internal", http.StatusInternalServerError)
			return
		}
	}
}
