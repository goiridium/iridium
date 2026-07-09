package filter

import (
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/table/filter/config"
	"github.com/iridiumgo/iridium/core/tools"
)

// SelectFilterResolvable is the resolvable form of a select filter. Builder
// methods configure Resolvable fields (static value or per-request callback);
// Resolve produces the concrete SelectFilterConcrete the renderer/driver use.
type SelectFilterResolvable[T core.Model, Query any] struct {
	*UniversalFilterResolvable[T, Query]
	*FilterFieldResolvable

	OptionsMap       tools.Resolvable[*ctxDriver.Column, collections.IOrderedMap[string, string]]
	PlaceholderStr   tools.Resolvable[*ctxDriver.Column, string]
	NoResultsTextStr tools.Resolvable[*ctxDriver.Column, string]
	ScrollableBool   tools.Resolvable[*ctxDriver.Column, bool]
	MultipleBool     tools.Resolvable[*ctxDriver.Column, bool]
	SearchableBool   tools.Resolvable[*ctxDriver.Column, bool]
	NullableBool     tools.Resolvable[*ctxDriver.Column, bool]
	PrefixIconObj    tools.Resolvable[*ctxDriver.Column, *icon.Icon]
	PostfixIconObj   tools.Resolvable[*ctxDriver.Column, *icon.Icon]
}

func NewSelectFilterResolvable[T core.Model, Query any](name string) *SelectFilterResolvable[T, Query] {
	return &SelectFilterResolvable[T, Query]{
		UniversalFilterResolvable: NewUniversalFilterResolvable[T, Query](name),
		FilterFieldResolvable:     NewFilterFieldResolvable(name),
	}
}

// ---- select-specific setters ----

func (swc *SelectFilterResolvable[T, Query]) Options(options []collections.Pair[string, string]) *SelectFilterResolvable[T, Query] {
	tools.SetFieldValue(&swc.OptionsMap, collections.IOrderedMap[string, string](collections.NewOrderedMapFromPairs(options)))
	return swc
}

func (swc *SelectFilterResolvable[T, Query]) OptionsFn(fn func(ctx *ctxDriver.Column) []collections.Pair[string, string]) *SelectFilterResolvable[T, Query] {
	tools.SetFieldValue(&swc.OptionsMap, func(ctx *ctxDriver.Column) collections.IOrderedMap[string, string] {
		return collections.NewOrderedMapFromPairs(fn(ctx))
	})
	return swc
}

func (swc *SelectFilterResolvable[T, Query]) OptionsUnordered(options map[string]string) *SelectFilterResolvable[T, Query] {
	tools.SetFieldValue(&swc.OptionsMap, collections.IOrderedMap[string, string](collections.NewUnorderedMap(options)))
	return swc
}

func (swc *SelectFilterResolvable[T, Query]) Placeholder(placeholder string) *SelectFilterResolvable[T, Query] {
	tools.SetFieldValue(&swc.PlaceholderStr, placeholder)
	return swc
}

func (swc *SelectFilterResolvable[T, Query]) PlaceholderFn(fn func(ctx *ctxDriver.Column) string) *SelectFilterResolvable[T, Query] {
	tools.SetFieldValue(&swc.PlaceholderStr, fn)
	return swc
}

func (swc *SelectFilterResolvable[T, Query]) NoResults(noResults string) *SelectFilterResolvable[T, Query] {
	tools.SetFieldValue(&swc.NoResultsTextStr, noResults)
	return swc
}

// NoResultsFn is the per-request variant of NoResults.
func (swc *SelectFilterResolvable[T, Query]) NoResultsFn(fn func(ctx *ctxDriver.Column) string) *SelectFilterResolvable[T, Query] {
	tools.SetFieldValue(&swc.NoResultsTextStr, fn)
	return swc
}

// Searchable adds a search input at the top of the dropdown that filters the
// visible options client-side. Mirrors the form select's Searchable().
func (swc *SelectFilterResolvable[T, Query]) Searchable() *SelectFilterResolvable[T, Query] {
	tools.SetFieldValue(&swc.SearchableBool, true)
	return swc
}

// SearchableFn is the per-request variant of Searchable.
func (swc *SelectFilterResolvable[T, Query]) SearchableFn(fn func(ctx *ctxDriver.Column) bool) *SelectFilterResolvable[T, Query] {
	tools.SetFieldValue(&swc.SearchableBool, fn)
	return swc
}

// Nullable lets a single-select filter be cleared back to "no value" after an
// option has been picked, exposing an X button next to the input. Mirrors the
// form select's Nullable().
func (swc *SelectFilterResolvable[T, Query]) Nullable() *SelectFilterResolvable[T, Query] {
	tools.SetFieldValue(&swc.NullableBool, true)
	return swc
}

// NullableFn is the per-request variant of Nullable.
func (swc *SelectFilterResolvable[T, Query]) NullableFn(fn func(ctx *ctxDriver.Column) bool) *SelectFilterResolvable[T, Query] {
	tools.SetFieldValue(&swc.NullableBool, fn)
	return swc
}

// PrefixIcon renders an icon before the select input. Mirrors the form select's
// PrefixIcon().
func (swc *SelectFilterResolvable[T, Query]) PrefixIcon(i *icon.Icon) *SelectFilterResolvable[T, Query] {
	tools.SetFieldValue(&swc.PrefixIconObj, i)
	return swc
}

// PrefixIconFn is the per-request variant of PrefixIcon.
func (swc *SelectFilterResolvable[T, Query]) PrefixIconFn(fn func(ctx *ctxDriver.Column) *icon.Icon) *SelectFilterResolvable[T, Query] {
	tools.SetFieldValue(&swc.PrefixIconObj, fn)
	return swc
}

// PostfixIcon renders an icon after the select input. Mirrors the form select's
// PostfixIcon().
func (swc *SelectFilterResolvable[T, Query]) PostfixIcon(i *icon.Icon) *SelectFilterResolvable[T, Query] {
	tools.SetFieldValue(&swc.PostfixIconObj, i)
	return swc
}

// PostfixIconFn is the per-request variant of PostfixIcon.
func (swc *SelectFilterResolvable[T, Query]) PostfixIconFn(fn func(ctx *ctxDriver.Column) *icon.Icon) *SelectFilterResolvable[T, Query] {
	tools.SetFieldValue(&swc.PostfixIconObj, fn)
	return swc
}

func (swc *SelectFilterResolvable[T, Query]) Scrollable() *SelectFilterResolvable[T, Query] {
	tools.SetFieldValue(&swc.ScrollableBool, true)
	return swc
}

func (swc *SelectFilterResolvable[T, Query]) NoScroll() *SelectFilterResolvable[T, Query] {
	tools.SetFieldValue(&swc.ScrollableBool, false)
	return swc
}

func (swc *SelectFilterResolvable[T, Query]) Multiple() *SelectFilterResolvable[T, Query] {
	tools.SetFieldValue(&swc.MultipleBool, true)
	return swc
}

func (swc *SelectFilterResolvable[T, Query]) MultipleFn(fn func(ctx *ctxDriver.Column) bool) *SelectFilterResolvable[T, Query] {
	tools.SetFieldValue(&swc.MultipleBool, fn)
	return swc
}

// Resolve assembles the concrete select filter for this request.
func (swc *SelectFilterResolvable[T, Query]) Resolve(ctx *ctxDriver.Column) ITableFilter[T] {
	concrete := NewSelectFilterConcrete[T, Query](swc.GetKey())
	concrete.UniversalFilter = swc.UniversalFilterResolvable.Resolve()
	concrete.FilterField = swc.FilterFieldResolvable.Resolve(ctx)

	if opts := swc.OptionsMap.Get(ctx); opts != nil {
		concrete.OptionsMap = opts
	}
	concrete.PlaceholderStr = swc.PlaceholderStr.Get(ctx)
	concrete.NoResultsTextStr = swc.NoResultsTextStr.Get(ctx)
	concrete.ScrollableBool = swc.ScrollableBool.Get(ctx)
	concrete.MultipleBool = swc.MultipleBool.Get(ctx)
	concrete.SearchableBool = swc.SearchableBool.Get(ctx)
	concrete.NullableSingleBool = swc.NullableBool.Get(ctx)
	concrete.PrefixIconObj = swc.PrefixIconObj.Get(ctx)
	concrete.PostfixIconObj = swc.PostfixIconObj.Get(ctx)
	return concrete
}

// GENERATED METHODS - DO NOT EDIT MANUALLY
// Generated by: go run tools/generate_builders/main.go
// To regenerate: go generate ./...

// Label specifies the label of the filter element
func (swc *SelectFilterResolvable[T, Query]) Label(label string) *SelectFilterResolvable[T, Query] {
	tools.SetFieldValue(&swc.LabelStr, label)
	return swc
}

// LabelFn is a callback alias for Label
func (swc *SelectFilterResolvable[T, Query]) LabelFn(fn func(ctx *ctxDriver.Column) string) *SelectFilterResolvable[T, Query] {
	tools.SetFieldValue(&swc.LabelStr, fn)
	return swc
}

// Inline specifies if the label should be placed inline with the filter component
func (swc *SelectFilterResolvable[T, Query]) Inline() *SelectFilterResolvable[T, Query] {
	tools.SetFieldValue(&swc.InlineBool, true)
	return swc
}

// Description specifies the filter component's description (if applicable)
func (swc *SelectFilterResolvable[T, Query]) Description(des string) *SelectFilterResolvable[T, Query] {
	tools.SetFieldValue(&swc.DescriptionStr, des)
	return swc
}

// DescriptionFn is a callback alias for Description
func (swc *SelectFilterResolvable[T, Query]) DescriptionFn(fn func(ctx *ctxDriver.Column) string) *SelectFilterResolvable[T, Query] {
	tools.SetFieldValue(&swc.DescriptionStr, fn)
	return swc
}

// Tooltip specifies the tooltip of the filter component
func (swc *SelectFilterResolvable[T, Query]) Tooltip(tip string) *SelectFilterResolvable[T, Query] {
	tools.SetFieldValue(&swc.TooltipStr, tip)
	return swc
}

// TooltipFn is a callback alias for Tooltip
func (swc *SelectFilterResolvable[T, Query]) TooltipFn(fn func(ctx *ctxDriver.Column) string) *SelectFilterResolvable[T, Query] {
	tools.SetFieldValue(&swc.TooltipStr, fn)
	return swc
}

// Disabled determines if the filter component should remain visible, yet disabled from user input
func (swc *SelectFilterResolvable[T, Query]) Disabled() *SelectFilterResolvable[T, Query] {
	tools.SetFieldValue(&swc.DisabledBool, true)
	return swc
}

// DisabledFn is a callback alias for Disabled
func (swc *SelectFilterResolvable[T, Query]) DisabledFn(fn func(ctx *ctxDriver.Column) bool) *SelectFilterResolvable[T, Query] {
	tools.SetFieldValue(&swc.DisabledBool, fn)
	return swc
}

// Hidden hides the filter for this request.
func (swc *SelectFilterResolvable[T, Query]) Hidden() *SelectFilterResolvable[T, Query] {
	tools.SetFieldValue(&swc.HiddenBool, true)
	return swc
}

// HiddenFn is a callback alias for Hidden
func (swc *SelectFilterResolvable[T, Query]) HiddenFn(fn func(ctx *ctxDriver.Column) bool) *SelectFilterResolvable[T, Query] {
	tools.SetFieldValue(&swc.HiddenBool, fn)
	return swc
}

// Attributes allows you to supply custom HTML attributes to this filter
func (swc *SelectFilterResolvable[T, Query]) Attributes(attrs map[string]any) *SelectFilterResolvable[T, Query] {
	tools.SetFieldValue(&swc.AttributesMap, attrs)
	return swc
}

// DefaultValue specifies the default value for this filter element
func (swc *SelectFilterResolvable[T, Query]) DefaultValue(value string) *SelectFilterResolvable[T, Query] {
	tools.SetFieldValue(&swc.DefaultValueArr, []string{value})
	return swc
}

// DefaultArrValue specifies the default values for this filter element
func (swc *SelectFilterResolvable[T, Query]) DefaultArrValue(value []string) *SelectFilterResolvable[T, Query] {
	tools.SetFieldValue(&swc.DefaultValueArr, value)
	return swc
}

// Query sets the driver-specific filter query callback.
func (swc *SelectFilterResolvable[T, Query]) Query(fn Query) *SelectFilterResolvable[T, Query] {
	swc.QueryCallback = fn
	swc.UsingCustomQueryCallbackBool = true
	return swc
}

// HideFromActiveFilters keeps this filter out of the active-filters bar and Clear All.
func (swc *SelectFilterResolvable[T, Query]) HideFromActiveFilters() *SelectFilterResolvable[T, Query] {
	swc.HideFromActiveFiltersBool = true
	return swc
}

// Pinned places this filter to the right of the filter modal inline with your search bar.
func (swc *SelectFilterResolvable[T, Query]) Pinned() *SelectFilterResolvable[T, Query] {
	swc.PositionSet.Add(config.Pinned)
	return swc
}

// AboveTable places this filter above the table.
func (swc *SelectFilterResolvable[T, Query]) AboveTable() *SelectFilterResolvable[T, Query] {
	swc.PositionSet.Add(config.AboveTable)
	return swc
}

// InFilterModal places this filter in the filter modal.
func (swc *SelectFilterResolvable[T, Query]) InFilterModal() *SelectFilterResolvable[T, Query] {
	swc.PositionSet.Add(config.Modal)
	return swc
}

// END GENERATED METHODS
