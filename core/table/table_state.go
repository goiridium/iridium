package table

import (
	"reflect"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/network/request"
)

func usesClientTablePersistence[T core.Model](definition *TableDefinition[T], ctx *ctxDriver.Column) bool {
	return definition.PersistBool.Get(ctx) && definition.LoadTableStateFn == nil && definition.SaveTableStateFn == nil
}

func applyTableRequestLifecycle[T core.Model](ctx *ctxDriver.Column, definition *TableDefinition[T], feID string) {
	incomingIsExplicit := request.HasTableStateForTable(ctx.Request, feID)
	state := request.NewTableRequestForTable(ctx.Request, feID)
	persist := definition.PersistBool.Get(ctx)
	var persistedState *request.TableRequest

	if persist && definition.LoadTableStateFn != nil {
		if loaded, err := definition.LoadTableStateFn(ctx, feID); err != nil {
			// Persistence must never prevent a table from rendering.
			logger.Error("Unable to load persisted table state: %v", err)
		} else if loaded != nil {
			normalized := request.NormalizeTableRequest(*loaded)
			// A stored page size counts as chosen even when the store only
			// kept the number.
			normalized.PerPageSet = normalized.PerPageSet || loaded.PerPage > 0
			persistedState = &normalized
			if !incomingIsExplicit {
				state = normalized
			}
		}
	}

	if !state.PerPageSet {
		state.PerPage = defaultPerPage(definition.PaginationPerPageArr.Get(ctx))
	}
	state = request.NormalizeTableRequest(state)
	if definition.OnTableRequestFn != nil {
		state = request.NormalizeTableRequest(definition.OnTableRequestFn(ctx, state))
	}
	state = limitTableSorts(state, definition.MultiSortBool.Get(ctx))
	ctx.TableRequest = state

	if persist && incomingIsExplicit && (persistedState == nil || !sameTableState(*persistedState, state)) {
		saver := definition.SaveTableStateFn
		if saver == nil {
			return
		}
		if err := saver(ctx, feID, state); err != nil {
			logger.Error("Unable to save persisted table state: %v", err)
		}
	}
}

// sameTableState reports whether two states show the same table. Whether the
// page size came from the request or the table default does not matter.
func sameTableState(a, b request.TableRequest) bool {
	a.PerPageSet, b.PerPageSet = false, false
	return reflect.DeepEqual(a, b)
}

// defaultPerPage is the page size a table shows until the user picks one: the
// first configured option, or 10 when there are none.
func defaultPerPage(options []uint) int {
	if len(options) == 0 || options[0] == 0 {
		return 10
	}
	return int(min(options[0], uint(request.MaxPerPage)))
}

func limitTableSorts(state request.TableRequest, multiSort bool) request.TableRequest {
	if multiSort || len(state.Sort) <= 1 {
		return state
	}
	state.Sort = state.Sort[:1]
	return state
}
