package table

import (
	"reflect"
	"slices"

	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/report"
	"github.com/goiridium/iridium/core/table/filters"
	"github.com/goiridium/iridium/network/request"
)

func usesClientTablePersistence[T core.Model](definition *TableDefinition[T], ctx *ctxdriver.Column) bool {
	return definition.PersistBool.Get(&ctx.Table) && definition.LoadTableStateFn == nil && definition.SaveTableStateFn == nil
}

func applyTableRequestLifecycle[T core.Model](ctx *ctxdriver.Column, definition *TableDefinition[T], feID string) {
	incomingIsExplicit := request.HasTableStateForTable(ctx.Request, feID)
	state := request.NewTableRequestForTable(ctx.Request, feID)
	// A live refresh and a "Select all" ask about what the table shows, which
	// was saved when it changed: there is nothing to load or save.
	asShown := isSelectionRequest(ctx.Request) || (incomingIsExplicit && isLiveRefreshRequest(ctx.Request))
	persist := !asShown && definition.PersistBool.Get(&ctx.Table)
	var persistedState *request.TableRequest

	if persist && definition.LoadTableStateFn != nil {
		if loaded, err := definition.LoadTableStateFn(&ctx.Table, feID); err != nil {
			// Persistence must never prevent a table from rendering.
			report.Failed(ctx.Request, "loading the persisted table state", err)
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

	sizes := perPageSizes(definition.PaginationPerPageArr.Get(&ctx.Table))
	if !state.PerPageSet || !slices.Contains(sizes, state.PerPage) {
		state.PerPage, state.PerPageSet = sizes[0], false
	}
	state = request.NormalizeTableRequest(state)
	ctx.TableRequest = state
	resolvedFilters := definition.ResolveFilters(ctx).Values()
	state = lockDisabledFilters(resolvedFilters, state)
	if definition.OnTableRequestFn != nil {
		// The hook is app code: bound what it returns, but keep every filter
		// it and the disabled-filter lock set.
		state = request.BoundTableRequest(definition.OnTableRequestFn(&ctx.Table, state))
	}
	state = limitTableSorts(state, definition.MultiSortBool.Get(&ctx.Table))
	state = dropUnofferedFilterValues(resolvedFilters, state)
	ctx.TableRequest = state

	if saver := definition.SaveTableStateFn; persist && incomingIsExplicit && saver != nil {
		state = withoutDefaultFilters(resolvedFilters, state)
		if persistedState != nil && sameTableState(*persistedState, state) {
			return
		}
		if err := saver(&ctx.Table, feID, state); err != nil {
			report.Failed(ctx.Request, "saving the persisted table state", err)
		}
	}
}

// withoutDefaultFilters leaves out each filter that has its default value. The
// table gives it its default again when the state is loaded, which may be
// another by then: a filter on today that the user never touched would stay on
// the day the state was saved.
func withoutDefaultFilters[T core.Model](resolved []filters.ITableFilter[T], state request.TableRequest) request.TableRequest {
	defaults := make(map[string][]string, len(resolved))
	for _, f := range resolved {
		defaults[f.GetKey()] = filterDefaultValues(f)
	}
	state.Filters = slices.DeleteFunc(slices.Clone(state.Filters), func(f request.TableFilter) bool {
		return len(f.Values) > 0 && slices.Equal(f.Values, defaults[f.Name])
	})
	return state
}

// lockDisabledFilters replaces the values the request (or stored state) gave
// each filter disabled for this request with the filter's default, or with no
// value when it has none. The user can't change a disabled filter, so a value
// for it can only come from an edited URL or a crafted request, and a disabled
// filter is how a table keeps a user to one scope.
func lockDisabledFilters[T core.Model](resolved []filters.ITableFilter[T], state request.TableRequest) request.TableRequest {
	var locked []request.TableFilter
	for _, f := range resolved {
		if isDisabledFilter(f) {
			values := disabledFilterValues(f)
			locked = append(locked, request.TableFilter{
				Name:     f.GetKey(),
				Values:   values,
				Multiple: len(values) > 1 || isMultipleFilter(f),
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
	// The locked filters go first, so no later cap on the filter count can
	// drop them in favour of filters the request sent.
	filters := make([]request.TableFilter, 0, len(state.Filters)+len(locked))
	for _, f := range locked {
		if len(f.Values) > 0 {
			filters = append(filters, f)
		}
	}
	for _, f := range state.Filters {
		if !isLocked[f.Name] {
			filters = append(filters, f)
		}
	}
	state.Filters = filters
	return state
}

// dropUnofferedFilterValues removes the values a select or tab filter doesn't
// offer this request, and a filter left with none, as the query does. A link
// or a stored state naming one would otherwise show it chosen, in the
// filter and its chip, over rows it doesn't filter.
func dropUnofferedFilterValues[T core.Model](resolved []filters.ITableFilter[T], state request.TableRequest) request.TableRequest {
	offered := make(map[string]filters.IOfferedValues, len(resolved))
	for _, f := range resolved {
		if o, ok := any(f).(filters.IOfferedValues); ok && !isDisabledFilter(f) {
			offered[f.GetKey()] = o
		}
	}
	if len(offered) == 0 {
		return state
	}
	kept := make([]request.TableFilter, 0, len(state.Filters))
	for _, f := range state.Filters {
		if o, ok := offered[f.Name]; ok {
			f.Values = slices.DeleteFunc(slices.Clone(f.Values), func(value string) bool { return !o.Offers(value) })
			if len(f.Values) == 0 {
				continue
			}
		}
		kept = append(kept, f)
	}
	state.Filters = kept
	return state
}

// normalizeFilterValues returns the values a filter's driver gets: each as
// the filter normalizes it, leaving out those it makes empty.
func normalizeFilterValues(f filters.INormalizedValues, values []string) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		if value = f.NormalizeValue(value); value != "" {
			out = append(out, value)
		}
	}
	return out
}

// isDisabledFilter reports whether a resolved filter is disabled for this
// request.
func isDisabledFilter(f filters.ITableFilterView) bool {
	d, ok := any(f).(interface{ IsDisabled() bool })
	return ok && d.IsDisabled()
}

// disabledFilterValues returns the values a disabled filter is locked to: its
// default values when it has several, otherwise the single default the first
// render applies (see filterDefaultValue).
func disabledFilterValues(f filters.ITableFilterView) []string {
	return filterDefaultValues(f)
}

// sameTableState reports whether two states show the same table. Whether the
// page size came from the request or the table default does not matter.
func sameTableState(a, b request.TableRequest) bool {
	a.PerPageSet, b.PerPageSet = false, false
	return reflect.DeepEqual(a, b)
}

// perPageSizes are the page sizes a table with these options shows. The first
// is the default, which it shows until the user picks another: the first
// option, or 10 when there are none.
func perPageSizes(options []uint) []int {
	sizes := []int{10}
	for i, option := range options {
		size := int(min(option, uint(request.MaxPerPage)))
		switch {
		case size == 0:
		case i == 0:
			sizes[0] = size
		default:
			sizes = append(sizes, size)
		}
	}
	return sizes
}

func limitTableSorts(state request.TableRequest, multiSort bool) request.TableRequest {
	if multiSort || len(state.Sort) <= 1 {
		return state
	}
	state.Sort = state.Sort[:1]
	return state
}
