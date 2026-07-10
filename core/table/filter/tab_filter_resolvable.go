package filter

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/attributes/shortcuts"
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

	TabsMap tools.Resolvable[*ctxDriver.Column, collections.IOrderedMap[string, string]]
	// TabsAttributeMap allows users to apply attributes directly on an individual tab button
	TabsAttributeMap tools.Resolvable[*ctxDriver.Column, map[string]templ.Attributes]
	TabsShortcutMap  tools.Resolvable[*ctxDriver.Column, map[string]*shortcuts.Shortcut]
	DefaultTabKey    string
	RequiredBool     bool
	MultipleBool     tools.Resolvable[*ctxDriver.Column, bool]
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

// TabsAttributes allows you to apply attributes to each tab button based on its tab key name
func (tfc *TabFilterResolvable[T, Query]) TabsAttributes(attr map[string]templ.Attributes) *TabFilterResolvable[T, Query] {
	tools.SetFieldValue(&tfc.TabsAttributeMap, attr)
	return tfc
}

// TabsAttributesFn is a callback alias for TabsAttributes
func (tfc *TabFilterResolvable[T, Query]) TabsAttributesFn(fn func(ctx *ctxDriver.Column) map[string]templ.Attributes) *TabFilterResolvable[T, Query] {
	tools.SetFieldValue(&tfc.TabsAttributeMap, fn)
	return tfc
}

func (tfc *TabFilterResolvable[T, Query]) TabsShortcuts(shortcutsByTab map[string]string) *TabFilterResolvable[T, Query] {
	tools.SetFieldValue(&tfc.TabsShortcutMap, buildTabShortcuts(shortcutsByTab))
	return tfc
}

func (tfc *TabFilterResolvable[T, Query]) TabsShortcutsFn(fn func(ctx *ctxDriver.Column) map[string]string) *TabFilterResolvable[T, Query] {
	tools.SetFieldValue(&tfc.TabsShortcutMap, func(ctx *ctxDriver.Column) map[string]*shortcuts.Shortcut {
		return buildTabShortcuts(fn(ctx))
	})
	return tfc
}

func buildTabShortcuts(shortcutsByTab map[string]string) map[string]*shortcuts.Shortcut {
	if len(shortcutsByTab) == 0 {
		return nil
	}
	out := make(map[string]*shortcuts.Shortcut, len(shortcutsByTab))
	for key, shortcut := range shortcutsByTab {
		if key == "" || shortcut == "" {
			continue
		}
		out[key] = shortcuts.NewShortcut(shortcut)
	}
	return out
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

// Multiple allows any number of tabs to be selected, including none.
func (tfc *TabFilterResolvable[T, Query]) Multiple() *TabFilterResolvable[T, Query] {
	tools.SetFieldValue(&tfc.MultipleBool, true)
	return tfc
}

// MultipleFn controls multiple selection for the current request.
func (tfc *TabFilterResolvable[T, Query]) MultipleFn(fn func(ctx *ctxDriver.Column) bool) *TabFilterResolvable[T, Query] {
	tools.SetFieldValue(&tfc.MultipleBool, fn)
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
	concrete.MultipleBool = tfc.MultipleBool.Get(ctx)
	concrete.TabsAttributeMap = tfc.TabsAttributeMap.Get(ctx)
	concrete.TabsShortcutMap = tfc.TabsShortcutMap.Get(ctx)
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
