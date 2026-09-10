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
			persistedState = &normalized
			if !incomingIsExplicit {
				state = normalized
			}
		}
	}

	state = request.NormalizeTableRequest(state)
	if definition.OnTableRequestFn != nil {
		state = request.NormalizeTableRequest(definition.OnTableRequestFn(ctx, state))
	}
	state = limitTableSorts(state, definition.MultiSortBool.Get(ctx))
	ctx.TableRequest = state

	if persist && incomingIsExplicit && (persistedState == nil || !reflect.DeepEqual(*persistedState, state)) {
		saver := definition.SaveTableStateFn
		if saver == nil {
			return
		}
		if err := saver(ctx, feID, state); err != nil {
			logger.Error("Unable to save persisted table state: %v", err)
		}
	}
}

func limitTableSorts(state request.TableRequest, multiSort bool) request.TableRequest {
	if multiSort || len(state.Sort) <= 1 {
		return state
	}
	state.Sort = state.Sort[:1]
	return state
}
