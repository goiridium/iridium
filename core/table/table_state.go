package table

import (
	"encoding/json"
	"errors"
	"reflect"

	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/network/request"
)

const (
	tableStateSessionKey     = "ir-table-states"
	maxPersistedTableStates  = 12
	maxPersistedStatePayload = 3000
)

var errSessionStoreUnavailable = errors.New("table persistence requires a configured session store")
var errTableStatePayloadTooLarge = errors.New("persisted table state exceeds the session payload limit")

func loadTableStateFromSession(ctx *ctxDriver.Column, feId string) (*request.TableRequest, error) {
	if auth.Store == nil {
		return nil, errSessionStoreUnavailable
	}

	session, err := auth.Store.Get(ctx.Request, ctxkeys.AuthSessionId)
	if err != nil {
		return nil, err
	}
	encoded, ok := session.Values[tableStateSessionKey].(string)
	if !ok || encoded == "" {
		return nil, nil
	}

	states := make(map[string]request.TableRequest)
	if err := json.Unmarshal([]byte(encoded), &states); err != nil {
		return nil, err
	}
	state, ok := states[feId]
	if !ok {
		return nil, nil
	}
	state = request.NormalizeTableRequest(state)
	return &state, nil
}

func saveTableStateToSession(ctx *ctxDriver.Column, feId string, state request.TableRequest) error {
	if auth.Store == nil {
		return errSessionStoreUnavailable
	}

	session, err := auth.Store.Get(ctx.Request, ctxkeys.AuthSessionId)
	if err != nil {
		return err
	}

	states := make(map[string]request.TableRequest)
	if encoded, ok := session.Values[tableStateSessionKey].(string); ok && encoded != "" {
		if err := json.Unmarshal([]byte(encoded), &states); err != nil {
			// A stale or corrupt payload should not permanently prevent new state
			// from being saved. Start a fresh collection for this session.
			states = make(map[string]request.TableRequest)
		}
	}
	if _, exists := states[feId]; !exists && len(states) >= maxPersistedTableStates {
		for key := range states {
			delete(states, key)
			break
		}
	}
	states[feId] = request.NormalizeTableRequest(state)

	encoded, err := json.Marshal(states)
	if err != nil {
		return err
	}
	if len(encoded) > maxPersistedStatePayload {
		return errTableStatePayloadTooLarge
	}
	session.Values[tableStateSessionKey] = string(encoded)
	return session.Save(ctx.Request, ctx.Writer)
}

func applyTableRequestLifecycle[T core.Model](ctx *ctxDriver.Column, definition *TableDefinition[T], feId string) {
	incomingIsExplicit := request.HasTableStateForTable(ctx.Request, feId)
	state := request.NewTableRequestForTable(ctx.Request, feId)
	persist := definition.PersistBool.Get(ctx)
	var persistedState *request.TableRequest

	if persist {
		loader := definition.LoadTableStateFn
		if loader == nil {
			loader = loadTableStateFromSession
		}
		if loaded, err := loader(ctx, feId); err != nil {
			// Persistence must never prevent a table from rendering.
			logger.Error("Unable to load persisted table state: ", err)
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
			saver = saveTableStateToSession
		}
		if err := saver(ctx, feId, state); err != nil {
			logger.Error("Unable to save persisted table state: ", err)
		}
	}
}
