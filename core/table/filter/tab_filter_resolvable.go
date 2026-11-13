package filter

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/attributes/shortcuts"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxDriver"
	"github.com/goiridium/iridium/core/table/filter/config"
	"github.com/goiridium/iridium/core/tools"
)

// TabFilterResolvable is the resolvable form of a tab filter. Its tab list and
// presentational properties may be static or per-request callbacks; Resolve
// produces the concrete TabFilterConcrete. Hand-written (no bfield block).
type TabFilterResolvable[T core.Model] struct {
	*UniversalFilterResolvable[T]
	*FilterFieldResolvable

	TabsMap tools.Resolvable[*ctxDriver.Column, collections.IOrderedMap[string, string]]
	// TabsAttributeMap allows users to apply attributes directly on an individual tab button
	TabsAttributeMap tools.Resolvable[*ctxDriver.Column, map[string]templ.Attributes]
	TabsShortcutMap  tools.Resolvable[*ctxDriver.Column, map[string]*shortcuts.Shortcut]
	DefaultTabKey    string
	RequiredBool     bool
	MultipleBool     tools.Resolvable[*ctxDriver.Column, bool]
	// labelShown marks a label set with Label or LabelFn: shown above the
	// tabs. The default label, the filter's name, only labels its chip.
	labelShown bool
}

func NewTabFilterResolvable[T core.Model](name string) *TabFilterResolvable[T] {
	RegisterTabFilterView[T]()
	return &TabFilterResolvable[T]{
		UniversalFilterResolvable: NewUniversalFilterResolvable[T](name),
		FilterFieldResolvable:     NewFilterFieldResolvable(name),
	}
}

// ---- tab-specific setters ----

// Tabs sets the tab list from an explicitly-ordered list of (key, label) pairs.
func (tfc *TabFilterResolvable[T]) Tabs(tabs []collections.Pair[string, string]) *TabFilterResolvable[T] {
	tools.SetFieldValue(&tfc.TabsMap, collections.IOrderedMap[string, string](collections.NewOrderedMapFromPairs(tabs)))
	return tfc
}

// TabsFn is a per-request callback alias for Tabs.
func (tfc *TabFilterResolvable[T]) TabsFn(fn func(ctx *ctxDriver.Column) []collections.Pair[string, string]) *TabFilterResolvable[T] {
	tools.SetFieldValue(&tfc.TabsMap, func(ctx *ctxDriver.Column) collections.IOrderedMap[string, string] {
		return collections.NewOrderedMapFromPairs(fn(ctx))
	})
	return tfc
}

// TabsOrderedMap sets the tab list from an already-built ordered map.
func (tfc *TabFilterResolvable[T]) TabsOrderedMap(tabs collections.IOrderedMap[string, string]) *TabFilterResolvable[T] {
	tools.SetFieldValue(&tfc.TabsMap, collections.OrEmpty(tabs))
	return tfc
}

// TabsAttributes allows you to apply attributes to each tab button based on its tab key name
func (tfc *TabFilterResolvable[T]) TabsAttributes(attr map[string]templ.Attributes) *TabFilterResolvable[T] {
	tools.SetFieldValue(&tfc.TabsAttributeMap, attr)
	return tfc
}

// TabsAttributesFn is a callback alias for TabsAttributes
func (tfc *TabFilterResolvable[T]) TabsAttributesFn(fn func(ctx *ctxDriver.Column) map[string]templ.Attributes) *TabFilterResolvable[T] {
	tools.SetFieldValue(&tfc.TabsAttributeMap, fn)
	return tfc
}

func (tfc *TabFilterResolvable[T]) TabsShortcuts(shortcutsByTab map[string]string) *TabFilterResolvable[T] {
	tools.SetFieldValue(&tfc.TabsShortcutMap, buildTabShortcuts(shortcutsByTab))
	return tfc
}

func (tfc *TabFilterResolvable[T]) TabsShortcutsFn(fn func(ctx *ctxDriver.Column) map[string]string) *TabFilterResolvable[T] {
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
func (tfc *TabFilterResolvable[T]) DefaultTab(key string) *TabFilterResolvable[T] {
	tfc.DefaultTabKey = key
	return tfc
}

// Required marks this tab filter as non-dismissable: the user must always have a
// tab selected, and clearing filters re-applies the default tab rather than
// removing it. Pair with DefaultTab to choose the fallback.
func (tfc *TabFilterResolvable[T]) Required(on ...bool) *TabFilterResolvable[T] {
	tfc.RequiredBool = len(on) == 0 || on[0]
	return tfc
}

// Multiple allows any number of tabs to be selected, including none.
func (tfc *TabFilterResolvable[T]) Multiple() *TabFilterResolvable[T] {
	tools.SetFieldValue(&tfc.MultipleBool, true)
	return tfc
}

// MultipleFn controls multiple selection for the current request.
func (tfc *TabFilterResolvable[T]) MultipleFn(fn func(ctx *ctxDriver.Column) bool) *TabFilterResolvable[T] {
	tools.SetFieldValue(&tfc.MultipleBool, fn)
	return tfc
}

// HideFromActiveFilters removes this filter from the active-filters bar and
// exempts it from "Clear all" (its current value is left untouched).
func (tfc *TabFilterResolvable[T]) HideFromActiveFilters(on ...bool) *TabFilterResolvable[T] {
	tfc.HideFromActiveFiltersBool = len(on) == 0 || on[0]
	return tfc
}

// Sticky is the convenience for a "silent" tab filter: Required AND hidden from
// the active-filters bar. The default is applied on first render and the user
// flips between tabs without ever reaching an unfiltered state. Pair with
// DefaultTab. Sticky(false) turns both off.
func (tfc *TabFilterResolvable[T]) Sticky(on ...bool) *TabFilterResolvable[T] {
	tfc.RequiredBool = len(on) == 0 || on[0]
	tfc.HideFromActiveFiltersBool = len(on) == 0 || on[0]
	return tfc
}

// Resolve assembles the concrete tab filter for this request.
func (tfc *TabFilterResolvable[T]) Resolve(ctx *ctxDriver.Column) ITableFilter[T] {
	concrete := NewTabFilterConcrete[T](tfc.GetKey())
	concrete.UniversalFilter = tfc.UniversalFilterResolvable.Resolve()
	concrete.FilterField = tfc.FilterFieldResolvable.Resolve(ctx)
	concrete.TabsMap = collections.OrEmpty(tfc.TabsMap.Get(ctx))
	concrete.DefaultTabKey = tfc.DefaultTabKey
	concrete.RequiredBool = tfc.RequiredBool
	concrete.MultipleBool = tfc.MultipleBool.Get(ctx)
	concrete.TabsAttributeMap = tfc.TabsAttributeMap.Get(ctx)
	concrete.TabsShortcutMap = tfc.TabsShortcutMap.Get(ctx)
	// An empty label resolves to the filter's name for the chip; above the
	// tabs it shows nothing.
	concrete.LabelShownBool = tfc.labelShown && tfc.FilterFieldResolvable.LabelStr.Get(ctx) != ""
	return concrete
}

// ---- shared filter methods (hand-written; Tab is excluded from the generator) ----

// Label labels the filter's chip and is shown above its tabs (the default
// label, the filter's name, labels only the chip). Label("") shows no label
// above the tabs and leaves the chip with the filter's name.
func (tfc *TabFilterResolvable[T]) Label(label string) *TabFilterResolvable[T] {
	tools.SetFieldValue(&tfc.LabelStr, label)
	tfc.labelShown = true
	return tfc
}

// LabelFn is a callback alias for Label.
func (tfc *TabFilterResolvable[T]) LabelFn(fn func(ctx *ctxDriver.Column) string) *TabFilterResolvable[T] {
	tools.SetFieldValue(&tfc.LabelStr, fn)
	tfc.labelShown = true
	return tfc
}

// Disabled shows the tabs disabled and applies the filter's default whatever
// the request asks, as for other filters.
func (tfc *TabFilterResolvable[T]) Disabled(on ...bool) *TabFilterResolvable[T] {
	tools.SetFieldValue(&tfc.DisabledBool, len(on) == 0 || on[0])
	return tfc
}

// DisabledFn is a callback alias for Disabled.
func (tfc *TabFilterResolvable[T]) DisabledFn(fn func(ctx *ctxDriver.Column) bool) *TabFilterResolvable[T] {
	tools.SetFieldValue(&tfc.DisabledBool, fn)
	return tfc
}

// Attributes sets attributes on the filter's tab strip (TabsAttributes sets
// them on each tab).
func (tfc *TabFilterResolvable[T]) Attributes(attrs map[string]any) *TabFilterResolvable[T] {
	tools.SetFieldValue(&tfc.AttributesMap, attrs)
	return tfc
}

// AttributesFn is a callback alias for Attributes.
func (tfc *TabFilterResolvable[T]) AttributesFn(fn func(ctx *ctxDriver.Column) map[string]any) *TabFilterResolvable[T] {
	tools.SetFieldValue(&tfc.AttributesMap, fn)
	return tfc
}

func (tfc *TabFilterResolvable[T]) Inline(on ...bool) *TabFilterResolvable[T] {
	tools.SetFieldValue(&tfc.InlineBool, len(on) == 0 || on[0])
	return tfc
}

func (tfc *TabFilterResolvable[T]) Description(des string) *TabFilterResolvable[T] {
	tools.SetFieldValue(&tfc.DescriptionStr, des)
	return tfc
}

func (tfc *TabFilterResolvable[T]) Tooltip(tip string) *TabFilterResolvable[T] {
	tools.SetFieldValue(&tfc.TooltipStr, tip)
	return tfc
}

// Hidden hides the filter's control for this request. A hidden filter still
// takes the value a request gives it (a field's Broadcast, a link into the
// table), so it is not access control: scope the rows in the driver
// (DriverFn, WithGlobalQuery).
func (tfc *TabFilterResolvable[T]) Hidden(on ...bool) *TabFilterResolvable[T] {
	tools.SetFieldValue(&tfc.HiddenBool, len(on) == 0 || on[0])
	return tfc
}

// HiddenFn is a callback alias for Hidden
func (tfc *TabFilterResolvable[T]) HiddenFn(fn func(ctx *ctxDriver.Column) bool) *TabFilterResolvable[T] {
	tools.SetFieldValue(&tfc.HiddenBool, fn)
	return tfc
}

func (tfc *TabFilterResolvable[T]) Pinned(on ...bool) *TabFilterResolvable[T] {
	if len(on) > 0 && !on[0] {
		tfc.PositionSet.Delete(config.Pinned)
		return tfc
	}
	tfc.PositionSet.Add(config.Pinned)
	return tfc
}

func (tfc *TabFilterResolvable[T]) AboveTable(on ...bool) *TabFilterResolvable[T] {
	if len(on) > 0 && !on[0] {
		tfc.PositionSet.Delete(config.AboveTable)
		return tfc
	}
	tfc.PositionSet.Add(config.AboveTable)
	return tfc
}

func (tfc *TabFilterResolvable[T]) InFilterModal(on ...bool) *TabFilterResolvable[T] {
	if len(on) > 0 && !on[0] {
		tfc.PositionSet.Delete(config.Modal)
		return tfc
	}
	tfc.PositionSet.Add(config.Modal)
	return tfc
}
