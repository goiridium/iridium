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

func applyTableRequestLifecycle[T core.Model](ctx *ctxDriver.Column, definition *TableDefinition[T], feId string) {
	incomingIsExplicit := request.HasTableStateForTable(ctx.Request, feId)
	state := request.NewTableRequestForTable(ctx.Request, feId)
	persist := definition.PersistBool.Get(ctx)
	var persistedState *request.TableRequest

	if persist && definition.LoadTableStateFn != nil {
		if loaded, err := definition.LoadTableStateFn(ctx, feId); err != nil {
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
	ctx.TableRequest = state

	if persist && incomingIsExplicit && (persistedState == nil || !reflect.DeepEqual(*persistedState, state)) {
		saver := definition.SaveTableStateFn
		if saver == nil {
			return
		}
		if err := saver(ctx, feId, state); err != nil {
			logger.Error("Unable to save persisted table state: %v", err)
		}
	}
}
