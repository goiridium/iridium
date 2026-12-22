package filters

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/ref"
	"github.com/goiridium/iridium/core/table/filters/config"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/internal/refkey"
)

// SelectFilterResolvable is the resolvable form of a select filter. Builder
// methods configure Resolvable fields (static value or per-request callback);
// Resolve produces the concrete SelectFilterConcrete the renderer/driver use.
type SelectFilterResolvable[T core.Model] struct {
	*UniversalFilterResolvable[T]
	*FilterFieldResolvable

	OptionsMap       tools.Resolvable[*ctxdriver.Column, collections.IOrderedMap[string, string]]
	PlaceholderStr   tools.Resolvable[*ctxdriver.Column, string]
	NoResultsTextStr tools.Resolvable[*ctxdriver.Column, string]
	ScrollableBool   tools.Resolvable[*ctxdriver.Column, bool]
	SingleLineBool   tools.Resolvable[*ctxdriver.Column, bool]
	MultipleBool     tools.Resolvable[*ctxdriver.Column, bool]
	SearchableBool   tools.Resolvable[*ctxdriver.Column, bool]
	NullableBool     tools.Resolvable[*ctxdriver.Column, bool]
	PrefixIconObj    tools.Resolvable[*ctxdriver.Column, *icon.Icon]
	PostfixIconObj   tools.Resolvable[*ctxdriver.Column, *icon.Icon]
	DisabledKeys     tools.Resolvable[*ctxdriver.Column, []string]
}

func NewSelect[T core.Model, K ref.Key](key K) *SelectFilterResolvable[T] {
	name := refkey.NameOn[T]("table filter", key)
	return &SelectFilterResolvable[T]{
		UniversalFilterResolvable: NewUniversalFilterResolvable[T](name),
		FilterFieldResolvable:     NewFilterFieldResolvable(name),
		ScrollableBool:            tools.Resolvable[*ctxdriver.Column, bool]{StaticValue: true, IsStatic: true},
	}
}

// ---- select-specific setters ----

func (swc *SelectFilterResolvable[T]) Options(options []collections.Pair[string, string]) *SelectFilterResolvable[T] {
	tools.SetFieldValue(&swc.OptionsMap, collections.IOrderedMap[string, string](collections.NewOrderedMapFromPairs(options)))
	return swc
}

func (swc *SelectFilterResolvable[T]) OptionsFn(fn func(ctx *ctxdriver.Column) ([]collections.Pair[string, string], error)) *SelectFilterResolvable[T] {
	tools.SetFieldValue(&swc.OptionsMap, tools.MapFn(fn, func(pairs []collections.Pair[string, string]) collections.IOrderedMap[string, string] {
		return collections.NewOrderedMapFromPairs(pairs)
	}))
	return swc
}

func (swc *SelectFilterResolvable[T]) OptionsUnordered(options map[string]string) *SelectFilterResolvable[T] {
	tools.SetFieldValue(&swc.OptionsMap, collections.IOrderedMap[string, string](collections.NewUnorderedMap(options)))
	return swc
}

func (swc *SelectFilterResolvable[T]) Placeholder(placeholder string) *SelectFilterResolvable[T] {
	tools.SetFieldValue(&swc.PlaceholderStr, placeholder)
	return swc
}

func (swc *SelectFilterResolvable[T]) PlaceholderFn(fn func(ctx *ctxdriver.Column) (string, error)) *SelectFilterResolvable[T] {
	tools.SetFieldValue(&swc.PlaceholderStr, fn)
	return swc
}

func (swc *SelectFilterResolvable[T]) NoResults(noResults string) *SelectFilterResolvable[T] {
	tools.SetFieldValue(&swc.NoResultsTextStr, noResults)
	return swc
}

// NoResultsFn is the per-request variant of NoResults.
func (swc *SelectFilterResolvable[T]) NoResultsFn(fn func(ctx *ctxdriver.Column) (string, error)) *SelectFilterResolvable[T] {
	tools.SetFieldValue(&swc.NoResultsTextStr, fn)
	return swc
}

// Searchable adds a search input at the top of the dropdown that filters the
// visible options client-side. Mirrors the form select's Searchable().
func (swc *SelectFilterResolvable[T]) Searchable(on ...bool) *SelectFilterResolvable[T] {
	tools.SetFieldValue(&swc.SearchableBool, len(on) == 0 || on[0])
	return swc
}

// SearchableFn is the per-request variant of Searchable.
func (swc *SelectFilterResolvable[T]) SearchableFn(fn func(ctx *ctxdriver.Column) (bool, error)) *SelectFilterResolvable[T] {
	tools.SetFieldValue(&swc.SearchableBool, fn)
	return swc
}

// Nullable lets a single-select filter be cleared back to "no value" after an
// option has been picked, exposing an X button next to the input. Mirrors the
// form select's Nullable().
func (swc *SelectFilterResolvable[T]) Nullable(on ...bool) *SelectFilterResolvable[T] {
	tools.SetFieldValue(&swc.NullableBool, len(on) == 0 || on[0])
	return swc
}

// NullableFn is the per-request variant of Nullable.
func (swc *SelectFilterResolvable[T]) NullableFn(fn func(ctx *ctxdriver.Column) (bool, error)) *SelectFilterResolvable[T] {
	tools.SetFieldValue(&swc.NullableBool, fn)
	return swc
}

// PrefixIcon renders an icon before the select input. Mirrors the form select's
// PrefixIcon().
func (swc *SelectFilterResolvable[T]) PrefixIcon(i *icon.Icon) *SelectFilterResolvable[T] {
	tools.SetFieldValue(&swc.PrefixIconObj, i)
	return swc
}

// PrefixIconFn is the per-request variant of PrefixIcon.
func (swc *SelectFilterResolvable[T]) PrefixIconFn(fn func(ctx *ctxdriver.Column) (*icon.Icon, error)) *SelectFilterResolvable[T] {
	tools.SetFieldValue(&swc.PrefixIconObj, fn)
	return swc
}

// PostfixIcon renders an icon after the select input. Mirrors the form select's
// PostfixIcon().
func (swc *SelectFilterResolvable[T]) PostfixIcon(i *icon.Icon) *SelectFilterResolvable[T] {
	tools.SetFieldValue(&swc.PostfixIconObj, i)
	return swc
}

// PostfixIconFn is the per-request variant of PostfixIcon.
func (swc *SelectFilterResolvable[T]) PostfixIconFn(fn func(ctx *ctxdriver.Column) (*icon.Icon, error)) *SelectFilterResolvable[T] {
	tools.SetFieldValue(&swc.PostfixIconObj, fn)
	return swc
}

func (swc *SelectFilterResolvable[T]) Scrollable(on ...bool) *SelectFilterResolvable[T] {
	tools.SetFieldValue(&swc.ScrollableBool, len(on) == 0 || on[0])
	return swc
}

func (swc *SelectFilterResolvable[T]) NoScroll(on ...bool) *SelectFilterResolvable[T] {
	tools.SetFieldValue(&swc.ScrollableBool, len(on) > 0 && !on[0])
	return swc
}

// SingleLine keeps a multiple select filter one line tall: its selected badges
// stay on one row that scrolls sideways. Mirrors the form select's SingleLine().
func (swc *SelectFilterResolvable[T]) SingleLine(on ...bool) *SelectFilterResolvable[T] {
	tools.SetFieldValue(&swc.SingleLineBool, len(on) == 0 || on[0])
	return swc
}

// SingleLineFn is the per-request variant of SingleLine.
func (swc *SelectFilterResolvable[T]) SingleLineFn(fn func(ctx *ctxdriver.Column) (bool, error)) *SelectFilterResolvable[T] {
	tools.SetFieldValue(&swc.SingleLineBool, fn)
	return swc
}

func (swc *SelectFilterResolvable[T]) Multiple() *SelectFilterResolvable[T] {
	tools.SetFieldValue(&swc.MultipleBool, true)
	return swc
}

func (swc *SelectFilterResolvable[T]) MultipleFn(fn func(ctx *ctxdriver.Column) (bool, error)) *SelectFilterResolvable[T] {
	tools.SetFieldValue(&swc.MultipleBool, fn)
	return swc
}

// DisabledOptions keeps the supplied option keys visible while preventing them
// from being selected. The keys must also be present in Options. Mirrors the
// form select's DisabledOptions().
func (swc *SelectFilterResolvable[T]) DisabledOptions(keys []string) *SelectFilterResolvable[T] {
	tools.SetFieldValue(&swc.DisabledKeys, keys)
	return swc
}

// DisabledOptionsFn is the per-request variant of DisabledOptions.
func (swc *SelectFilterResolvable[T]) DisabledOptionsFn(fn func(ctx *ctxdriver.Column) ([]string, error)) *SelectFilterResolvable[T] {
	tools.SetFieldValue(&swc.DisabledKeys, fn)
	return swc
}

// Resolve assembles the concrete select filter for this request.
func (swc *SelectFilterResolvable[T]) Resolve(ctx *ctxdriver.Column) ITableFilter[T] {
	concrete := NewSelectFilterConcrete[T](swc.GetKey(), ctx.GetRequest().Context())
	concrete.UniversalFilter = swc.UniversalFilterResolvable.Resolve()
	concrete.FilterField = swc.FilterFieldResolvable.Resolve(ctx)

	concrete.OptionsMap = collections.OrEmpty(swc.OptionsMap.Get(ctx))
	concrete.PlaceholderStr = swc.PlaceholderStr.Get(ctx)
	concrete.NoResultsTextStr = swc.NoResultsTextStr.Get(ctx)
	concrete.ScrollableBool = swc.ScrollableBool.Get(ctx)
	concrete.SingleLineBool = swc.SingleLineBool.Get(ctx)
	concrete.MultipleBool = swc.MultipleBool.Get(ctx)
	concrete.SearchableBool = swc.SearchableBool.Get(ctx)
	concrete.NullableSingleBool = swc.NullableBool.Get(ctx)
	concrete.PrefixIconObj = swc.PrefixIconObj.Get(ctx)
	concrete.PostfixIconObj = swc.PostfixIconObj.Get(ctx)
	concrete.DisabledOptionKeysArr = swc.DisabledKeys.Get(ctx)
	return concrete
}

// GENERATED METHODS - DO NOT EDIT MANUALLY
// Generated by: go run internal/cmd/genbuilders/main.go
// To regenerate: go generate ./...

// Label specifies the label of the filter element
func (swc *SelectFilterResolvable[T]) Label(label string) *SelectFilterResolvable[T] {
	tools.SetFieldValue(&swc.LabelStr, label)
	return swc
}

// LabelFn is a callback alias for Label
func (swc *SelectFilterResolvable[T]) LabelFn(fn func(ctx *ctxdriver.Column) (string, error)) *SelectFilterResolvable[T] {
	tools.SetFieldValue(&swc.LabelStr, fn)
	return swc
}

// Inline specifies if the label should be placed inline with the filter component
func (swc *SelectFilterResolvable[T]) Inline(on ...bool) *SelectFilterResolvable[T] {
	tools.SetFieldValue(&swc.InlineBool, len(on) == 0 || on[0])
	return swc
}

// Description specifies the filter component's description (if applicable)
func (swc *SelectFilterResolvable[T]) Description(des string) *SelectFilterResolvable[T] {
	tools.SetFieldValue(&swc.DescriptionStr, des)
	return swc
}

// DescriptionFn is a callback alias for Description
func (swc *SelectFilterResolvable[T]) DescriptionFn(fn func(ctx *ctxdriver.Column) (string, error)) *SelectFilterResolvable[T] {
	tools.SetFieldValue(&swc.DescriptionStr, fn)
	return swc
}

// Tooltip specifies the tooltip of the filter component
func (swc *SelectFilterResolvable[T]) Tooltip(tip string) *SelectFilterResolvable[T] {
	tools.SetFieldValue(&swc.TooltipStr, tip)
	return swc
}

// TooltipFn is a callback alias for Tooltip
func (swc *SelectFilterResolvable[T]) TooltipFn(fn func(ctx *ctxdriver.Column) (string, error)) *SelectFilterResolvable[T] {
	tools.SetFieldValue(&swc.TooltipStr, fn)
	return swc
}

// Disabled shows the filter but keeps the user from changing it. The table
// ignores any value a request gives a disabled filter and applies its default
// (or no value), so a disabled filter can keep a user to one scope.
func (swc *SelectFilterResolvable[T]) Disabled(on ...bool) *SelectFilterResolvable[T] {
	tools.SetFieldValue(&swc.DisabledBool, len(on) == 0 || on[0])
	return swc
}

// DisabledFn is a callback alias for Disabled
func (swc *SelectFilterResolvable[T]) DisabledFn(fn func(ctx *ctxdriver.Column) (bool, error)) *SelectFilterResolvable[T] {
	tools.SetFieldValue(&swc.DisabledBool, fn)
	return swc
}

// Hidden hides the filter's control for this request. A hidden filter still
// takes the value a request gives it (a field's Broadcast, a link into the
// table), so it is not access control: scope the rows in the driver
// (DriverFn, WithGlobalQuery), or lock the filter with Disabled or DisabledFn.
func (swc *SelectFilterResolvable[T]) Hidden(on ...bool) *SelectFilterResolvable[T] {
	tools.SetFieldValue(&swc.HiddenBool, len(on) == 0 || on[0])
	return swc
}

// HiddenFn is a callback alias for Hidden
func (swc *SelectFilterResolvable[T]) HiddenFn(fn func(ctx *ctxdriver.Column) (bool, error)) *SelectFilterResolvable[T] {
	tools.SetFieldValue(&swc.HiddenBool, fn)
	return swc
}

// Attributes allows you to supply custom HTML attributes to this filter. A
// class joins the filter element's own classes.
func (swc *SelectFilterResolvable[T]) Attributes(attrs templ.Attributes) *SelectFilterResolvable[T] {
	tools.SetFieldValue(&swc.AttributesMap, map[string]any(attrs))
	return swc
}

// DefaultValue specifies the default value for this filter element
func (swc *SelectFilterResolvable[T]) DefaultValue(value string) *SelectFilterResolvable[T] {
	tools.SetFieldValue(&swc.FilterFieldResolvable.DefaultValueArr, []string{value})
	return swc
}

// DefaultValueFn is a callback alias for DefaultValue, resolved for each request
func (swc *SelectFilterResolvable[T]) DefaultValueFn(fn func(ctx *ctxdriver.Column) (string, error)) *SelectFilterResolvable[T] {
	tools.SetFieldValue(&swc.FilterFieldResolvable.DefaultValueArr, tools.MapFn(fn, func(value string) []string { return []string{value} }))
	return swc
}

// DefaultValueArr specifies the default values for this filter element
func (swc *SelectFilterResolvable[T]) DefaultValueArr(value []string) *SelectFilterResolvable[T] {
	tools.SetFieldValue(&swc.FilterFieldResolvable.DefaultValueArr, value)
	return swc
}

// DefaultValueArrFn is a callback alias for DefaultValueArr, resolved for each request
func (swc *SelectFilterResolvable[T]) DefaultValueArrFn(fn func(ctx *ctxdriver.Column) ([]string, error)) *SelectFilterResolvable[T] {
	tools.SetFieldValue(&swc.FilterFieldResolvable.DefaultValueArr, fn)
	return swc
}

// HideFromActiveFilters keeps this filter out of the active-filters bar and Clear All.
func (swc *SelectFilterResolvable[T]) HideFromActiveFilters(on ...bool) *SelectFilterResolvable[T] {
	swc.HideFromActiveFiltersBool = len(on) == 0 || on[0]
	return swc
}

// Pinned places this filter to the right of the filter modal inline with your search bar.
func (swc *SelectFilterResolvable[T]) Pinned(on ...bool) *SelectFilterResolvable[T] {
	if len(on) > 0 && !on[0] {
		swc.PositionSet.Delete(config.Pinned)
		return swc
	}
	swc.PositionSet.Add(config.Pinned)
	return swc
}

// AboveTable places this filter above the table.
func (swc *SelectFilterResolvable[T]) AboveTable(on ...bool) *SelectFilterResolvable[T] {
	if len(on) > 0 && !on[0] {
		swc.PositionSet.Delete(config.AboveTable)
		return swc
	}
	swc.PositionSet.Add(config.AboveTable)
	return swc
}

// InFilterModal places this filter in the filter modal.
func (swc *SelectFilterResolvable[T]) InFilterModal(on ...bool) *SelectFilterResolvable[T] {
	if len(on) > 0 && !on[0] {
		swc.PositionSet.Delete(config.Modal)
		return swc
	}
	swc.PositionSet.Add(config.Modal)
	return swc
}

// END GENERATED METHODS
