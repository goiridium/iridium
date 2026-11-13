package filter

import (
	"reflect"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap"
	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/attributes/shortcuts"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/table/filter/config"
)

// TabFilterConcrete renders a row of mutually-exclusive tab buttons above
// (or wherever positioned) the table. Clicking a tab sets a single filter
// value (the tab's key) on the table; the user-supplied query callback is
// then run with that value to narrow the rows.
type TabFilterConcrete[T core.Model] struct {
	*UniversalFilter[T]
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
	// LabelShownBool shows the label above the tabs: it was set with Label
	// or LabelFn. The default label, the filter's name, labels only the chip.
	LabelShownBool bool
	// RequiredBool marks this tab filter as non-dismissable: the user must
	// always have one tab selected. Clearing it (via the active-filter chip or
	// "Clear all") re-applies the default tab instead of removing the filter.
	RequiredBool bool
	// MultipleBool allows tabs to be toggled independently. The filter value is
	// submitted as an array and may be empty.
	MultipleBool bool
}

func NewTabFilterConcrete[T core.Model](name string) *TabFilterConcrete[T] {
	return &TabFilterConcrete[T]{
		UniversalFilter: NewUniversalFilter[T](name),
		FilterField:     NewFilterField(name),
		TabsMap:         collections.NewOrderedMap[string, string](),
	}
}

// Tabs sets the tab list from an explicitly-ordered list of (key, label) pairs.
// This mirrors SelectFilter/Select Options for a consistent pairs-based API.
func (tfc *TabFilterConcrete[T]) Tabs(tabs []collections.Pair[string, string]) *TabFilterConcrete[T] {
	tfc.TabsMap = collections.NewOrderedMapFromPairs(tabs)
	return tfc
}

// TabsOrderedMap replaces the tab list with an already-built ordered map, for
// callers that have one on hand and don't want to convert it back into pairs.
func (tfc *TabFilterConcrete[T]) TabsOrderedMap(tabs collections.IOrderedMap[string, string]) *TabFilterConcrete[T] {
	tfc.TabsMap = collections.OrEmpty(tabs)
	return tfc
}

// TabsUnordered takes a plain map and inserts the entries in iteration order.
// Use only when the caller genuinely doesn't care about display order -
// Go maps don't preserve insertion order, so the resulting tab order is
// non-deterministic across runs.
func (tfc *TabFilterConcrete[T]) TabsUnordered(tabs map[string]string) *TabFilterConcrete[T] {
	for k, v := range tabs {
		tfc.TabsMap.Set(k, v)
	}
	return tfc
}

// DefaultTab marks one tab as the "no filter applied yet" state. When the
// user first lands on the table, the JS Alpine component (tab_filter.js)
// looks for this key and treats it as "selected" without firing a query.
func (tfc *TabFilterConcrete[T]) DefaultTab(key string) *TabFilterConcrete[T] {
	tfc.DefaultTabKey = key
	return tfc
}

// View interface satisfaction - the templ component
// (view/core/table/filters/tab_filters.templ) calls these to render.

func (tfc *TabFilterConcrete[T]) GetName() string {
	return tfc.Key
}

// GetShownLabel is the label shown above the tabs, or "" when none was set.
func (tfc *TabFilterConcrete[T]) GetShownLabel() string {
	if !tfc.LabelShownBool {
		return ""
	}
	return tfc.GetLabel()
}

func (tfc *TabFilterConcrete[T]) GetTabs() collections.IOrderedMap[string, string] {
	return tfc.TabsMap
}

func (tfc *TabFilterConcrete[T]) GetTabsAttributesMap() map[string]templ.Attributes {
	return tfc.TabsAttributeMap
}

func (tfc *TabFilterConcrete[T]) GetTabsShortcutMap() map[string]*shortcuts.Shortcut {
	return tfc.TabsShortcutMap
}

func (tfc *TabFilterConcrete[T]) HasRenderableTabs() bool {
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

func (tfc *TabFilterConcrete[T]) IsHidden() bool {
	return tfc.HiddenBool || !tfc.HasRenderableTabs()
}

// Required marks this tab filter as non-dismissable — the user must always have
// a tab selected. Combine with DefaultTab to set the initial selection. See the
// IRequiredFilter interface for the behaviour this enables.
func (tfc *TabFilterConcrete[T]) Required(on ...bool) *TabFilterConcrete[T] {
	tfc.RequiredBool = len(on) == 0 || on[0]
	return tfc
}

// Multiple allows any number of tabs to be selected, including none.
func (tfc *TabFilterConcrete[T]) Multiple() *TabFilterConcrete[T] {
	tfc.MultipleBool = true
	return tfc
}

// HideFromActiveFilters removes this filter from the active-filters bar and
// exempts it from "Clear all". The filter still applies — it's just managed via
// its own control (the tab strip) rather than the active-filters chips.
func (tfc *TabFilterConcrete[T]) HideFromActiveFilters(on ...bool) *TabFilterConcrete[T] {
	tfc.HideFromActiveFiltersBool = len(on) == 0 || on[0]
	return tfc
}

// Sticky is the convenience for a "silent" tab filter: it's Required (always one
// tab selected, never cleared away) AND hidden from the active-filters bar. The
// table sets the default on first render and the user flips between tabs, but
// can never end up in an unfiltered state. Pair with DefaultTab. Sticky(false)
// turns both off.
func (tfc *TabFilterConcrete[T]) Sticky(on ...bool) *TabFilterConcrete[T] {
	tfc.RequiredBool = len(on) == 0 || on[0]
	tfc.HideFromActiveFiltersBool = len(on) == 0 || on[0]
	return tfc
}

// GetValueLabels implements filter.IFilterLabels: maps each tab key to its label
// so the active-filters bar can show the label instead of the raw key.
func (tfc *TabFilterConcrete[T]) GetValueLabels() map[string]string {
	labels := make(map[string]string)
	if tfc.TabsMap == nil {
		return labels
	}
	for _, pair := range tfc.TabsMap.Items() {
		labels[pair.Key] = pair.Value
	}
	return labels
}

// Offers implements filter.IOfferedValues: value is one of the tabs. A filter
// without tabs takes any value.
func (tfc *TabFilterConcrete[T]) Offers(value string) bool {
	if tfc.TabsMap == nil || tfc.TabsMap.Len() == 0 {
		return true
	}
	_, ok := tfc.TabsMap.Get(value)
	return ok
}

// IsFilterRequired implements filter.IRequiredFilter.
func (tfc *TabFilterConcrete[T]) IsFilterRequired() bool {
	return tfc.RequiredBool
}

func (tfc *TabFilterConcrete[T]) IsMultiple() bool {
	return tfc.MultipleBool
}

// GetRequiredDefault implements filter.IRequiredFilter: the default tab is the
// value the table falls back to when a required filter would be cleared.
func (tfc *TabFilterConcrete[T]) GetRequiredDefault() string {
	return tfc.GetDefaultTabKey()
}

// GetDefaultTabKey returns the configured default tab key, or "" if none
// was set OR if the configured key isn't actually one of the tabs (we
// never want to point the JS at a phantom tab).
func (tfc *TabFilterConcrete[T]) GetDefaultTabKey() string {
	if tfc.TabsMap == nil || tfc.DefaultTabKey == "" {
		return ""
	}
	if _, present := tfc.TabsMap.Get(tfc.DefaultTabKey); !present {
		return ""
	}
	return tfc.DefaultTabKey
}

func (tfc *TabFilterConcrete[T]) Component() templ.Component {
	if tfc.IsHidden() {
		return templ.NopComponent
	}
	RegisterTabFilterView[T]()
	return bootstrap.MustResolveTypedView(views.TableTabsFilter, tfc)
}

var tabFilterViewTypes bootstrap.Registrations

// RegisterTabFilterView registers the tab filter view for a model's own
// *TabFilterConcrete, rendering the view of ITabFilterView, which is compiled
// once for every model. One model's tab filter view stays replaceable with an
// override for its *TabFilterConcrete, which can wrap it with ViewFor.
func RegisterTabFilterView[T core.Model]() {
	tabFilterViewTypes.Do(reflect.TypeFor[*TabFilterConcrete[T]](), func() {
		bootstrap.RegisterNamedView(views.TableTabsFilter, func(f *TabFilterConcrete[T]) (templ.Component, error) {
			return bootstrap.ResolveTypedView[ITabFilterView](views.TableTabsFilter, f)
		})
	})
}

// ITabFilterView is a tab filter as its view renders it. The view takes it,
// not a model's TabFilterConcrete, so it is registered once for every model.
type ITabFilterView interface {
	GetID() string
	GetName() string
	GetLabel() string
	GetShownLabel() string
	GetTooltip() string
	GetDescription() string
	GetValidationMessages() []string
	GetAttributes() templ.Attributes
	IsRequired() bool
	ShouldHideRequired() bool
	IsInline() bool
	IsDisabled() bool
	IsMultiple() bool
	GetTabs() collections.IOrderedMap[string, string]
	GetDefaultTabKey() string
	GetTabsAttributesMap() map[string]templ.Attributes
	GetTabsShortcutMap() map[string]*shortcuts.Shortcut
}

// GENERATED METHODS - DO NOT EDIT MANUALLY
// Generated by: go run tools/generate_builders/main.go
// To regenerate: go generate ./...

// Label specifies the label of the filter element
func (swc *TabFilterConcrete[T]) Label(label string) *TabFilterConcrete[T] {
	swc.LabelStr = label
	return swc
}

// Inline specifies if the label should be placed inline with the filter component
func (swc *TabFilterConcrete[T]) Inline(on ...bool) *TabFilterConcrete[T] {
	swc.InlineBool = len(on) == 0 || on[0]
	return swc
}

// Description specifics the filter component's description (if applicable)
func (swc *TabFilterConcrete[T]) Description(des string) *TabFilterConcrete[T] {
	swc.DescriptionStr = des
	return swc
}

// Tooltip specifies the tooltip of the filter component
func (swc *TabFilterConcrete[T]) Tooltip(tip string) *TabFilterConcrete[T] {
	swc.TooltipStr = tip
	return swc
}

// Disabled shows the filter but keeps the user from changing it. The table
// ignores any value a request gives a disabled filter and applies its default
// (or no value), so a disabled filter can keep a user to one scope.
func (swc *TabFilterConcrete[T]) Disabled(on ...bool) *TabFilterConcrete[T] {
	swc.DisabledBool = len(on) == 0 || on[0]
	return swc
}

// Attributes allows you to supply custom HTML attributes to this filter
func (swc *TabFilterConcrete[T]) Attributes(attrs map[string]any) *TabFilterConcrete[T] {
	swc.AttributesMap = attrs
	return swc
}

// DefaultValue specifies the default value for this filter element
func (swc *TabFilterConcrete[T]) DefaultValue(value string) *TabFilterConcrete[T] {
	swc.FilterField.DefaultValueArr = []string{value}
	return swc
}

func (swc *TabFilterConcrete[T]) DefaultValueArr(value []string) *TabFilterConcrete[T] {
	swc.FilterField.DefaultValueArr = value
	return swc
}

// Pinned places this filter to the right of the filter modal inline with your search bar.
func (swc *TabFilterConcrete[T]) Pinned(on ...bool) *TabFilterConcrete[T] {
	if len(on) > 0 && !on[0] {
		swc.PositionSet.Delete(config.Pinned)
		return swc
	}
	swc.PositionSet.Add(config.Pinned)
	return swc
}

// AboveTable places this filter above the table - the most common
// placement for tab filters because they're meant to be the user's
// primary navigation across "kinds of rows".
func (swc *TabFilterConcrete[T]) AboveTable(on ...bool) *TabFilterConcrete[T] {
	if len(on) > 0 && !on[0] {
		swc.PositionSet.Delete(config.AboveTable)
		return swc
	}
	swc.PositionSet.Add(config.AboveTable)
	return swc
}

// InFilterModal places this filter in the filter modal.
func (swc *TabFilterConcrete[T]) InFilterModal(on ...bool) *TabFilterConcrete[T] {
	if len(on) > 0 && !on[0] {
		swc.PositionSet.Delete(config.Modal)
		return swc
	}
	swc.PositionSet.Add(config.Modal)
	return swc
}

// END GENERATED METHODS
