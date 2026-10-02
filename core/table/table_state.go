package table

import (
	"reflect"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/table/filter"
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
	ctx.TableRequest = state
	state = lockDisabledFilters(ctx, definition, state)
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

// lockDisabledFilters replaces the values the request (or stored state) gave
// each filter disabled for this request with the filter's default, or with no
// value when it has none. The user can't change a disabled filter, so a value
// for it can only come from an edited URL or a crafted request, and a disabled
// filter is how a table keeps a user to one scope.
func lockDisabledFilters[T core.Model](ctx *ctxDriver.Column, definition *TableDefinition[T], state request.TableRequest) request.TableRequest {
	var locked []request.TableFilter
	for _, f := range definition.ResolveFilters(ctx).Values() {
		if isDisabledFilter[T](f) {
			values := disabledFilterValues[T](f)
			multiple, _ := any(f).(interface{ IsMultiple() bool })
			locked = append(locked, request.TableFilter{
				Name:     f.GetKey(),
				Values:   values,
				Multiple: len(values) > 1 || multiple != nil && multiple.IsMultiple(),
			})
		}
	}
	if len(locked) == 0 {
		return state
	}
	isLocked := make(map[string]bool, len(locked))
	for _, f := range locked {
		isLocked[f.Name] = true
	}
	filters := make([]request.TableFilter, 0, len(state.Filters)+len(locked))
	for _, f := range state.Filters {
		if !isLocked[f.Name] {
			filters = append(filters, f)
		}
	}
	for _, f := range locked {
		if len(f.Values) > 0 {
			filters = append(filters, f)
		}
	}
	state.Filters = filters
	return state
}

// isDisabledFilter reports whether a resolved filter is disabled for this
// request.
func isDisabledFilter[T core.Model](f filter.ITableFilter[T]) bool {
	d, ok := any(f).(interface{ IsDisabled() bool })
	return ok && d.IsDisabled()
}

// disabledFilterValues returns the values a disabled filter is locked to: its
// default values when it has several, otherwise the single default the first
// render applies (see filterDefaultValue).
func disabledFilterValues[T core.Model](f filter.ITableFilter[T]) []string {
	if d, ok := any(f).(interface{ GetDefaultValue() []string }); ok {
		values := make([]string, 0, len(d.GetDefaultValue()))
		for _, v := range d.GetDefaultValue() {
			if v != "" {
				values = append(values, v)
			}
		}
		if len(values) > 1 {
			return values
		}
	}
	if v := filterDefaultValue[T](f); v != "" {
		return []string{v}
	}
	return nil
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
