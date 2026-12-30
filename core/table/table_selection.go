package table

import (
	"encoding/json"
	"math"
	"net/http"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/callbackerr"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/internal/count"
	"github.com/goiridium/iridium/network/request"
)

// matchingRecords is what a table's selection route finds.
type matchingRecords struct {
	// selectable is whether the table's rows can be selected at all.
	selectable bool
	// total is how many records match, which can be more than ids holds.
	total int64
	ids   []string
}

// tableSelection is what a table's selection route answers.
type tableSelection struct {
	IDs []string `json:"ids"`
}

// HandleTableSelection returns the HTTP handler for the selection endpoint,
// which answers with the ID of every record that matches the table's filters
// and search, whichever page it is on. "Select all" adds them to the rows
// selected. More of them than a bulk action takes are refused, as the action
// would refuse them.
func HandleTableSelection[T core.Model](t *TableResolvable[T]) http.HandlerFunc {
	return handleSelection(t.matchingRecords)
}

func handleSelection(find func(ctx *ctxdriver.Column, limit int) (matchingRecords, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r = callbackerr.Request(r)
		if r.Method != http.MethodGet {
			i18n.Error(r.Context(), w, "errors.method_not_allowed", http.StatusMethodNotAllowed)
			return
		}
		limit := config.From(r.Context()).GetBulkActionMaxSelection()
		found, err := find(ctxdriver.NewColumnContext(r, w, request.NewTableRequest(r)), limit)
		if err == nil {
			err = callbackerr.Err(r.Context())
		}
		switch {
		case err != nil:
			failTable(w, r, "table selection", err)
			return
		case !found.selectable:
			i18n.Error(r.Context(), w, "errors.not_found", http.StatusNotFound)
			return
		case found.total > int64(limit):
			i18n.Error(r.Context(), w, "ui.table.select_all_limit", http.StatusBadRequest, count.Text(r.Context(), int64(limit)))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(tableSelection{IDs: found.ids})
	}
}

// matchingRecords finds the records that match ctx's request, as the table
// shows them page by page, and one past limit at most.
func (rt *TableResolvable[T]) matchingRecords(ctx *ctxdriver.Column, limit int) (matchingRecords, error) {
	resolved, err := rt.resolveTableQuery(ctx)
	if err != nil || !resolved.table.rowsAreSelectable() {
		return matchingRecords{}, err
	}
	query := buildDriverQuery(ctx, resolved.table, resolved.visibleColumns)
	// The keys are all it takes, so no column loads its relationship.
	query.Fields = nil
	query.Offset, query.Limit = 0, min(limit, math.MaxInt-1)+1
	found := matchingRecords{selectable: true, ids: []string{}}
	for {
		page, err := resolved.driver.Query(ctx.Request.Context(), query)
		if err != nil {
			return matchingRecords{}, err
		}
		for i := range page.Models {
			// A record without a key has no checkbox either.
			if id := core.GetID(&page.Models[i]); id != "" {
				found.ids = append(found.ids, id)
			}
		}
		query.Offset += len(page.Models)
		found.total = max(page.Total, int64(query.Offset))
		// A driver can cap its answers, as many APIs do, and give the rest of
		// the records when asked again.
		if len(page.Models) == 0 || found.total <= int64(query.Offset) || found.total > int64(limit) {
			return found, nil
		}
	}
}
