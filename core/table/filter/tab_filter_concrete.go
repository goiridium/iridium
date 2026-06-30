package filter

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/attributes/shortcuts"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/table/filter/config"
)

// TabFilterConcrete renders a row of mutually-exclusive tab buttons above
// (or wherever positioned) the table. Clicking a tab sets a single filter
// value (the tab's key) on the table; the user-supplied query callback is
// then run with that value to narrow the rows.
type TabFilterConcrete[T core.Model, Query any] struct {
	*UniversalFilter[T, Query]
	*FilterField
	// TabsMap is the ordered list of {key -> label} entries shown as tabs.
	// Iteration order is preserved so the UI matches the user's setup.
	TabsMap collections.IOrderedMap[string, string]
	// TabsAttributeMap allows you to specify attributes on a per tab button basis
	TabsAttributeMap map[string]templ.Attributes
	TabsShortcutMap  map[string]*shortcuts.Shortcut
	// DefaultTabKey, if set, is auto-selected by the front-end Alpine
	// component (tab_filter.js) when the URL has no filter value yet
	// for this filter - effectively a pre-selection on first render.
	DefaultTabKey string
	// RequiredBool marks this tab filter as non-dismissable: the user must
	// always have one tab selected. Clearing it (via the active-filter chip or
	// "Clear all") re-applies the default tab instead of removing the filter.
	RequiredBool bool
	// HideFromActiveFiltersBool removes this filter from the active-filters bar
	// and exempts it from "Clear all" (its current value is left untouched).
	// Useful when the filter has its own always-visible control (the tab strip).
	HideFromActiveFiltersBool bool
}

func NewTabFilterConcrete[T core.Model, Query any](name string) *TabFilterConcrete[T, Query] {
	return &TabFilterConcrete[T, Query]{
		UniversalFilter: NewUniversalFilter[T, Query](name),
		FilterField:     NewFilterField(name),
		TabsMap:         collections.NewOrderedMap[string, string](),
	}
}

// Tabs sets the tab list from an explicitly-ordered list of (key, label) pairs.
// This mirrors SelectFilter/Select Options for a consistent pairs-based API.
func (tfc *TabFilterConcrete[T, Query]) Tabs(tabs []collections.Pair[string, string]) *TabFilterConcrete[T, Query] {
	tfc.TabsMap = collections.NewOrderedMapFromPairs(tabs)
	return tfc
}

// TabsFromPairs is a deprecated alias for Tabs. Prefer Tabs.
func (tfc *TabFilterConcrete[T, Query]) TabsFromPairs(tabs []collections.Pair[string, string]) *TabFilterConcrete[T, Query] {
	return tfc.Tabs(tabs)
}

// TabsOrderedMap replaces the tab list with an already-built ordered map, for
// callers that have one on hand and don't want to convert it back into pairs.
func (tfc *TabFilterConcrete[T, Query]) TabsOrderedMap(tabs collections.IOrderedMap[string, string]) *TabFilterConcrete[T, Query] {
	tfc.TabsMap = tabs
	return tfc
}

// TabsRandom takes a plain map and inserts the entries in iteration order.
// Use only when the caller genuinely doesn't care about display order -
// Go maps don't preserve insertion order, so the resulting tab order is
// non-deterministic across runs.
func (tfc *TabFilterConcrete[T, Query]) TabsRandom(tabs map[string]string) *TabFilterConcrete[T, Query] {
	for k, v := range tabs {
		tfc.TabsMap.Set(k, v)
	}
	return tfc
}

// DefaultTab marks one tab as the "no filter applied yet" state. When the
// user first lands on the table, the JS Alpine component (tab_filter.js)
// looks for this key and treats it as "selected" without firing a query.
func (tfc *TabFilterConcrete[T, Query]) DefaultTab(key string) *TabFilterConcrete[T, Query] {
	tfc.DefaultTabKey = key
	return tfc
}

// View interface satisfaction - the templ component
// (view/core/table/filters/tab_filters.templ) calls these to render.

func (tfc *TabFilterConcrete[T, Query]) GetName() string {
	return tfc.Key
}

func (tfc *TabFilterConcrete[T, Query]) GetTabsArr() collections.IOrderedMap[string, string] {
	return tfc.TabsMap
}

func (tfc *TabFilterConcrete[T, Query]) GetTabsAttributesMap() map[string]templ.Attributes {
	return tfc.TabsAttributeMap
}

func (tfc *TabFilterConcrete[T, Query]) GetTabsShortcutMap() map[string]*shortcuts.Shortcut {
	return tfc.TabsShortcutMap
}

func (tfc *TabFilterConcrete[T, Query]) HasRenderableTabs() bool {
	if tfc.TabsMap == nil {
		return false
	}
	for _, tab := range tfc.TabsMap.Items() {
		if tab.Key != "" {
			return true
		}
	}
	return false
}

func (tfc *TabFilterConcrete[T, Query]) IsHidden() bool {
	return tfc.HiddenBool || !tfc.HasRenderableTabs()
}

// Required marks this tab filter as non-dismissable — the user must always have
// a tab selected. Combine with DefaultTab to set the initial selection. See the
// IRequiredFilter interface for the behaviour this enables.
func (tfc *TabFilterConcrete[T, Query]) Required() *TabFilterConcrete[T, Query] {
	tfc.RequiredBool = true
	return tfc
}

// HideFromActiveFilters removes this filter from the active-filters bar and
// exempts it from "Clear all". The filter still applies — it's just managed via
// its own control (the tab strip) rather than the active-filters chips.
func (tfc *TabFilterConcrete[T, Query]) HideFromActiveFilters() *TabFilterConcrete[T, Query] {
	tfc.HideFromActiveFiltersBool = true
	return tfc
}

// Sticky is the convenience for a "silent" tab filter: it's Required (always one
// tab selected, never cleared away) AND hidden from the active-filters bar. The
// table sets the default on first render and the user flips between tabs, but
// can never end up in an unfiltered state. Pair with DefaultTab.
func (tfc *TabFilterConcrete[T, Query]) Sticky() *TabFilterConcrete[T, Query] {
	tfc.RequiredBool = true
	tfc.HideFromActiveFiltersBool = true
	return tfc
}

// IsHiddenFromActiveFilters implements filter.IHiddenActiveFilter.
func (tfc *TabFilterConcrete[T, Query]) IsHiddenFromActiveFilters() bool {
	return tfc.HideFromActiveFiltersBool
}

// GetValueLabels implements filter.IFilterLabels: maps each tab key to its label
// so the active-filters bar can show the label instead of the raw key.
func (tfc *TabFilterConcrete[T, Query]) GetValueLabels() map[string]string {
	labels := make(map[string]string)
	if tfc.TabsMap == nil {
		return labels
	}
	for _, pair := range tfc.TabsMap.Items() {
		labels[pair.Key] = pair.Value
	}
	return labels
}

// IsFilterRequired implements filter.IRequiredFilter.
func (tfc *TabFilterConcrete[T, Query]) IsFilterRequired() bool {
	return tfc.RequiredBool
}

// GetRequiredDefault implements filter.IRequiredFilter: the default tab is the
// value the table falls back to when a required filter would be cleared.
func (tfc *TabFilterConcrete[T, Query]) GetRequiredDefault() string {
	return tfc.GetDefaultTabKey()
}

// GetDefaultTabKey returns the configured default tab key, or "" if none
// was set OR if the configured key isn't actually one of the tabs (we
// never want to point the JS at a phantom tab).
func (tfc *TabFilterConcrete[T, Query]) GetDefaultTabKey() string {
	if tfc.TabsMap == nil || tfc.DefaultTabKey == "" {
		return ""
	}
	if _, present := tfc.TabsMap.Get(tfc.DefaultTabKey); !present {
		return ""
	}
	return tfc.DefaultTabKey
}

func (tfc *TabFilterConcrete[T, Query]) Component() templ.Component {
	if tfc.IsHidden() {
		return templ.NopComponent
	}
	return bootstrap.MustResolveTypedView(views.TableTabsFilter, tfc)
}

// GENERATED METHODS - DO NOT EDIT MANUALLY
// Generated by: go run tools/generate_builders/main.go
// To regenerate: go generate ./...

// Label specifies the label of the filter element
func (swc *TabFilterConcrete[T, Query]) Label(label string) *TabFilterConcrete[T, Query] {
	swc.LabelStr = label
	return swc
}

// Inline specifies if the label should be placed inline with the filter component
func (swc *TabFilterConcrete[T, Query]) Inline() *TabFilterConcrete[T, Query] {
	swc.InlineBool = true
	return swc
}

// Description specifics the filter component's description (if applicable)
func (swc *TabFilterConcrete[T, Query]) Description(des string) *TabFilterConcrete[T, Query] {
	swc.DescriptionStr = des
	return swc
}

// Tooltip specifies the tooltip of the filter component
func (swc *TabFilterConcrete[T, Query]) Tooltip(tip string) *TabFilterConcrete[T, Query] {
	swc.TooltipStr = tip
	return swc
}

// Disabled determines if the filter component should remain visible, yet disabled from user input
func (swc *TabFilterConcrete[T, Query]) Disabled() *TabFilterConcrete[T, Query] {
	swc.DisabledBool = true
	return swc
}

// Attributes allows you to supply custom HTML attributes to this filter
func (swc *TabFilterConcrete[T, Query]) Attributes(attrs map[string]any) *TabFilterConcrete[T, Query] {
	swc.AttributesMap = attrs
	return swc
}

// DefaultValue specifies the default value for this filter element
func (swc *TabFilterConcrete[T, Query]) DefaultValue(value string) *TabFilterConcrete[T, Query] {
	swc.DefaultValueArr = []string{value}
	return swc
}

func (swc *TabFilterConcrete[T, Query]) DefaultArrValue(value []string) *TabFilterConcrete[T, Query] {
	swc.DefaultValueArr = value
	return swc
}

// Query lets you supply a driver-specific callback to translate this
// filter's selected tab key into rows. E.g. for the array driver:
//
//	Query(func(item *T, ctx *ctxTable.FilterQuery) bool {
//	    return item.Status == ctx.Value
//	})
func (swc *TabFilterConcrete[T, Query]) Query(fn Query) *TabFilterConcrete[T, Query] {
	swc.QueryCallback = fn
	swc.UsingCustomQueryCallbackBool = true
	return swc
}

// Pinned places this filter to the right of the filter modal inline with your search bar.
func (swc *TabFilterConcrete[T, Query]) Pinned() *TabFilterConcrete[T, Query] {
	swc.PositionSet.Add(config.Pinned)
	return swc
}

// AboveTable places this filter above the table - the most common
// placement for tab filters because they're meant to be the user's
// primary navigation across "kinds of rows".
func (swc *TabFilterConcrete[T, Query]) AboveTable() *TabFilterConcrete[T, Query] {
	swc.PositionSet.Add(config.AboveTable)
	return swc
}

// InFilterModal places this filter in the filter modal.
func (swc *TabFilterConcrete[T, Query]) InFilterModal() *TabFilterConcrete[T, Query] {
	swc.PositionSet.Add(config.Modal)
	return swc
}

// END GENERATED METHODS
