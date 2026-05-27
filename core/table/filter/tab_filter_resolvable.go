package filter

import (
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/table/filter/config"
	"github.com/iridiumgo/iridium/core/tools"
)

// TabFilterResolvable is the resolvable form of a tab filter. Its tab list and
// presentational properties may be static or per-request callbacks; Resolve
// produces the concrete TabFilterConcrete. Hand-written (no bfield block).
type TabFilterResolvable[T core.Model, Query any] struct {
	*UniversalFilterResolvable[T, Query]
	*FilterFieldResolvable

	TabsMap                   tools.Resolvable[*ctxDriver.Column, collections.IOrderedMap[string, string]]
	DefaultTabKey             string
	RequiredBool              bool
	HideFromActiveFiltersBool bool
}

func NewTabFilterResolvable[T core.Model, Query any](name string) *TabFilterResolvable[T, Query] {
	return &TabFilterResolvable[T, Query]{
		UniversalFilterResolvable: NewUniversalFilterResolvable[T, Query](name),
		FilterFieldResolvable:     NewFilterFieldResolvable(name),
	}
}

// ---- tab-specific setters ----

// Tabs sets the tab list from an explicitly-ordered list of (key, label) pairs.
func (tfc *TabFilterResolvable[T, Query]) Tabs(tabs []collections.Pair[string, string]) *TabFilterResolvable[T, Query] {
	tools.SetFieldValue(&tfc.TabsMap, collections.IOrderedMap[string, string](collections.NewOrderedMapFromPairs(tabs)))
	return tfc
}

// TabsFn is a per-request callback alias for Tabs.
func (tfc *TabFilterResolvable[T, Query]) TabsFn(fn func(ctx *ctxDriver.Column) []collections.Pair[string, string]) *TabFilterResolvable[T, Query] {
	tools.SetFieldValue(&tfc.TabsMap, func(ctx *ctxDriver.Column) collections.IOrderedMap[string, string] {
		return collections.NewOrderedMapFromPairs(fn(ctx))
	})
	return tfc
}

// TabsOrderedMap sets the tab list from an already-built ordered map.
func (tfc *TabFilterResolvable[T, Query]) TabsOrderedMap(tabs collections.IOrderedMap[string, string]) *TabFilterResolvable[T, Query] {
	tools.SetFieldValue(&tfc.TabsMap, tabs)
	return tfc
}

// DefaultTab marks one tab key as the pre-selected ("no filter yet") state.
func (tfc *TabFilterResolvable[T, Query]) DefaultTab(key string) *TabFilterResolvable[T, Query] {
	tfc.DefaultTabKey = key
	return tfc
}

// Required marks this tab filter as non-dismissable: the user must always have a
// tab selected, and clearing filters re-applies the default tab rather than
// removing it. Pair with DefaultTab to choose the fallback.
func (tfc *TabFilterResolvable[T, Query]) Required() *TabFilterResolvable[T, Query] {
	tfc.RequiredBool = true
	return tfc
}

// HideFromActiveFilters removes this filter from the active-filters bar and
// exempts it from "Clear all" (its current value is left untouched).
func (tfc *TabFilterResolvable[T, Query]) HideFromActiveFilters() *TabFilterResolvable[T, Query] {
	tfc.HideFromActiveFiltersBool = true
	return tfc
}

// Sticky is the convenience for a "silent" tab filter: Required AND hidden from
// the active-filters bar. The default is applied on first render and the user
// flips between tabs without ever reaching an unfiltered state. Pair with
// DefaultTab.
func (tfc *TabFilterResolvable[T, Query]) Sticky() *TabFilterResolvable[T, Query] {
	tfc.RequiredBool = true
	tfc.HideFromActiveFiltersBool = true
	return tfc
}

// Resolve assembles the concrete tab filter for this request.
func (tfc *TabFilterResolvable[T, Query]) Resolve(ctx *ctxDriver.Column) ITableFilter[T] {
	concrete := NewTabFilterConcrete[T, Query](tfc.GetKey())
	concrete.UniversalFilter = tfc.UniversalFilterResolvable.Resolve()
	concrete.FilterField = tfc.FilterFieldResolvable.Resolve(ctx)
	if tabs := tfc.TabsMap.Get(ctx); tabs != nil {
		concrete.TabsMap = tabs
	}
	concrete.DefaultTabKey = tfc.DefaultTabKey
	concrete.RequiredBool = tfc.RequiredBool
	concrete.HideFromActiveFiltersBool = tfc.HideFromActiveFiltersBool
	return concrete
}

// ---- shared filter methods (hand-written; Tab is excluded from the generator) ----

func (tfc *TabFilterResolvable[T, Query]) Label(label string) *TabFilterResolvable[T, Query] {
	tools.SetFieldValue(&tfc.LabelStr, label)
	return tfc
}

func (tfc *TabFilterResolvable[T, Query]) LabelFn(fn func(ctx *ctxDriver.Column) string) *TabFilterResolvable[T, Query] {
	tools.SetFieldValue(&tfc.LabelStr, fn)
	return tfc
}

func (tfc *TabFilterResolvable[T, Query]) Inline() *TabFilterResolvable[T, Query] {
	tools.SetFieldValue(&tfc.InlineBool, true)
	return tfc
}

func (tfc *TabFilterResolvable[T, Query]) Description(des string) *TabFilterResolvable[T, Query] {
	tools.SetFieldValue(&tfc.DescriptionStr, des)
	return tfc
}

func (tfc *TabFilterResolvable[T, Query]) Tooltip(tip string) *TabFilterResolvable[T, Query] {
	tools.SetFieldValue(&tfc.TooltipStr, tip)
	return tfc
}

func (tfc *TabFilterResolvable[T, Query]) Hidden() *TabFilterResolvable[T, Query] {
	tools.SetFieldValue(&tfc.HiddenBool, true)
	return tfc
}

func (tfc *TabFilterResolvable[T, Query]) HiddenFn(fn func(ctx *ctxDriver.Column) bool) *TabFilterResolvable[T, Query] {
	tools.SetFieldValue(&tfc.HiddenBool, fn)
	return tfc
}

func (tfc *TabFilterResolvable[T, Query]) Query(fn Query) *TabFilterResolvable[T, Query] {
	tfc.QueryCallback = fn
	tfc.UsingCustomQueryCallbackBool = true
	return tfc
}

func (tfc *TabFilterResolvable[T, Query]) Pinned() *TabFilterResolvable[T, Query] {
	tfc.PositionSet.Add(config.Pinned)
	return tfc
}

func (tfc *TabFilterResolvable[T, Query]) AboveTable() *TabFilterResolvable[T, Query] {
	tfc.PositionSet.Add(config.AboveTable)
	return tfc
}

func (tfc *TabFilterResolvable[T, Query]) InFilterModal() *TabFilterResolvable[T, Query] {
	tfc.PositionSet.Add(config.Modal)
	return tfc
}
