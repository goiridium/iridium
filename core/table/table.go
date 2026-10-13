package table

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"

	context2 "github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/table/column"
	"github.com/iridiumgo/iridium/network/request"
	"github.com/iridiumgo/iridium/network/wrapper"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/bootstrap/views"
	appconfig "github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/logger"
	coreNet "github.com/iridiumgo/iridium/core/net"
	"github.com/iridiumgo/iridium/i18n"
)

func RegisterRoutes[T core.Model](t *TableResolvable[T], mux wrapper.IMux) {
	mux.Handle(t.TableSlug, HandleTable(t))
	mux.Handle(t.DataSlug, HandleTableData(t))
	mux.Handle(t.RowSlug, HandleTableRows(t))
	mux.Handle(t.SelectionSlug, HandleTableSelection(t))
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

// tableSelectionResponse is the select-all route's answer.
type tableSelectionResponse struct {
	IDs []string `json:"ids"`
}

// HandleTableSelection returns the handler behind the selection bar's "Select
// all": the IDs of every record that matches the table's current filters and
// search, as JSON. It refuses a table whose rows can't be selected, and a match
// larger than BulkActionMaxSelection, which no bulk action would take.
func HandleTableSelection[T core.Model](t *TableResolvable[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			i18n.Error(r.Context(), w, "errors.method_not_allowed", http.StatusMethodNotAllowed)
			return
		}

		ctx := ctxDriver.NewColumnContext(r, w, request.NewTableRequest(r))
		resolved, err := t.resolveTableQuery(ctx)
		if err != nil {
			logger.Error("table selection resolve failed: " + err.Error())
			i18n.Error(r.Context(), w, coreNet.ErrorTranslationKey(err), coreNet.ErrorStatus(err))
			return
		}
		if !resolved.Table.HasABulkAction() && !resolved.Table.ClickToSelectBool {
			http.NotFound(w, r)
			return
		}

		// Only the IDs are wanted: no columns or relations are loaded, and one
		// row past the limit is enough to know the match is too large.
		limit := appconfig.Config.GetBulkActionMaxSelection()
		query := buildDriverQuery(ctx, &resolved.Table, resolved.VisibleColumns)
		query.Fields = nil
		query.Offset = 0
		query.Limit = limit + 1
		page, err := resolved.Driver.Query(r.Context(), query)
		if err != nil {
			logger.Error("table selection query failed: " + err.Error())
			i18n.Error(r.Context(), w, coreNet.ErrorTranslationKey(err), coreNet.ErrorStatus(err))
			return
		}
		if page.Total > int64(limit) || len(page.Models) > limit {
			i18n.Error(r.Context(), w, "errors.bulk_selection_too_large", http.StatusBadRequest)
			return
		}

		ids := make([]string, 0, len(page.Models))
		for i := range page.Models {
			ids = append(ids, core.GetID(&page.Models[i]))
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		if err := json.NewEncoder(w).Encode(tableSelectionResponse{IDs: ids}); err != nil {
			logger.Error("table selection encode failed: " + err.Error())
		}
	}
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

		comp, err := bootstrap.ResolveComponentFromResolvableWithRequest[*TableResolvable[T], *TableInstance[T], *ctxDriver.Column](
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
