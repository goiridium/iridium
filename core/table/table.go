package table

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/callbackerr"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/report"
	"github.com/goiridium/iridium/core/table/column"
	"github.com/goiridium/iridium/network/request"
	"github.com/goiridium/iridium/network/wrapper"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/logger"
	coreNet "github.com/goiridium/iridium/core/net"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
	routes2 "github.com/goiridium/iridium/network/routes"
)

func RegisterRoutes[T core.Model](t *TableResolvable[T], mux wrapper.IMux) {
	checkFilters(t)
	mux.Handle(t.TableSlug, HandleTable(t))
	mux.Handle(t.DataSlug, HandleTableData(t))
	mux.Handle(t.RowSlug, HandleTableRows(t))
	mux.Handle(t.SelectionSlug, HandleTableSelection(t))
	mux.Handle(t.InlineUpdateSlug, HandleInlineTableUpdate(t))
}

// checkFilters asks a table's driver, when it is fixed and can say, whether it
// can apply each of the table's filters. A filter naming no field of the model,
// or a time filter without a query of its own, otherwise failed only once a
// user applied it, replacing the table with an error.
func checkFilters[T core.Model](t *TableResolvable[T]) {
	if t.TableDefinition == nil || !t.TableDefinition.ModelDriver.IsStatic {
		return
	}
	checker, ok := t.TableDefinition.ModelDriver.StaticValue.(driver.IFilterChecker)
	if !ok {
		return
	}
	for _, key := range t.TableDefinition.FiltersMap.Keys() {
		if err := checker.CheckFilter(key); err != nil {
			logger.Assert("table %q: %v", t.TableSlug, err)
		}
	}
}

// tableErrorMessage is the text a failed table request answers with. In
// development it is the cause (a driver's "register a custom filter with
// WithFilter", say), which otherwise only reached the log.
func tableErrorMessage(r *http.Request, err error) string {
	if config.From(r.Context()).IsDevelopment() {
		return err.Error()
	}
	return i18n.T(r.Context(), coreNet.ErrorTranslationKey(err))
}

// HandleInlineTableUpdate dispatches a cell update only to a registered inline
// column. Client-provided column names never select arbitrary model fields.
func HandleInlineTableUpdate[T core.Model](t *TableResolvable[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r = callbackerr.Request(r)
		if r.Method != http.MethodPost {
			i18n.Error(r.Context(), w, "errors.method_not_allowed", http.StatusMethodNotAllowed)
			return
		}

		resolvable, ok := t.TableDefinition.ColumnsMap.Get(r.PathValue(routes2.TableColumnParam))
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
		columnCtx := ctxdriver.NewColumnContext(r, w, tableRequest)
		columnCtx.TableFEID = r.URL.Query().Get("feid")
		hidden := resolvable.ShouldHide(columnCtx)
		// A callback that failed deciding it (an ExcludeFn) fails the
		// request: the column it left shown may not be editable.
		if err := callbackerr.Err(r.Context()); err != nil {
			report.Failed(r, "table inline update", err)
			i18n.Error(r.Context(), w, coreNet.ErrorTranslationKey(err), coreNet.ErrorStatus(err))
			return
		}
		if hidden {
			http.NotFound(w, r)
			return
		}
		d, err := t.TableDefinition.ModelDriver.Resolve(&ctxdriver.TableResolve{
			Context:      ctxbase.NewContext(r, w),
			TableRequest: tableRequest,
		})
		if err != nil || d == nil {
			if err != nil {
				report.Failed(r, "table driver", err)
				i18n.Error(r.Context(), w, coreNet.ErrorTranslationKey(err), coreNet.ErrorStatus(err))
				return
			}
			report.Error(r, errors.New("table driver resolved to nil"))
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
		r = callbackerr.Request(r)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		echoTableRequestGeneration(w, r)

		comp, err := registry.ResolveComponentFromResolvableWithRequest[*TableResolvable[T], *TableInstance, *ctxdriver.Column](
			w, r, resolvers.TableResolverList, viewname.TableViewRow, t,
		)
		if err == nil {
			err = callbackerr.Err(r.Context())
		}
		if err != nil {
			failTable(w, r, "table rows resolve", err)
			return
		}
		writeTable(w, r, "table rows", comp)
	}
}

// HandleTableData returns the HTTP handler for the data-section endpoint,
// which includes the rows plus pagination/empty-state markup but not the
// outer table shell. Used by HTMX after filter/search changes.
func HandleTableData[T core.Model](t *TableResolvable[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r = callbackerr.Request(r)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		echoTableRequestGeneration(w, r)
		comp, err := registry.ResolveComponentFromResolvableWithRequest[*TableResolvable[T], *TableInstance, *ctxdriver.Column](
			w, r, resolvers.TableResolverList, viewname.TableViewData, t,
		)
		if err == nil {
			err = callbackerr.Err(r.Context())
		}
		if err != nil {
			failTable(w, r, "table data resolve", err)
			return
		}
		writeTable(w, r, "table data", comp)
	}
}

// failTable answers r with err, which failed the table's what ("table data
// resolve"): with the status err declares, and the cause in development.
func failTable(w http.ResponseWriter, r *http.Request, what string, err error) {
	report.Failed(r, what, err)
	http.Error(w, tableErrorMessage(r, err), coreNet.ErrorStatus(err))
}

// writeTable writes comp, the table's what resolved for r. It renders into a
// buffer: a builder callback that fails as it renders (a column's StateFn, a
// cell's CellTooltipFn) fails the request, and nothing of the table is sent.
func writeTable(w http.ResponseWriter, r *http.Request, what string, comp templ.Component) {
	err := callbackerr.Render(r.Context(), w, comp)
	if err == nil {
		return
	}
	if failed := callbackerr.Err(r.Context()); failed != nil {
		failTable(w, r, what+" render", failed)
		return
	}
	report.Errorf(r, "%s render failed: %w", what, err)
	i18n.Error(r.Context(), w, "errors.internal", http.StatusInternalServerError)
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
		r = callbackerr.Request(r)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		comp, err := registry.ResolveComponentFromResolvableWithRequest[*TableResolvable[T], *TableInstance, *ctxdriver.Column](
			w, r, resolvers.TableResolverList, viewname.TableViewBase, t,
		)
		if err == nil {
			err = callbackerr.Err(r.Context())
		}
		if err != nil {
			failTable(w, r, "table resolve", err)
			return
		}
		writeTable(w, r, "table", comp)
	}
}
