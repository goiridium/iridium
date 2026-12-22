package filters

import (
	"time"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/blocks/bfield"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	config2 "github.com/goiridium/iridium/core/field/fields/config"
	"github.com/goiridium/iridium/core/table/filters/config"
	"github.com/goiridium/iridium/core/tools"
)

// TextFilterResolvable is the resolvable form of a text filter. The field-level
// properties (label, visibility, default, ...) are resolvable; the input's
// structural config (type, mode, icons) is static and applied at Resolve.
type TextFilterResolvable[T core.Model] struct {
	*UniversalFilterResolvable[T]
	*FilterFieldResolvable
	*bfield.TextInputBlock
	// DebounceMs is the Alpine debounce applied to the input's model and change
	// bindings. It matches the global form-input default (500ms) and prevents a
	// server refresh per keystroke.
	// DebounceMsInt is the filter's own debounce (see DebounceMs); zero
	// without DebounceMs uses the app's InputDebounceMs.
	DebounceMsInt uint
	debounceSet   bool
}

func NewText[T core.Model](name string) *TextFilterResolvable[T] {
	resolvable := &TextFilterResolvable[T]{
		UniversalFilterResolvable: NewUniversalFilterResolvable[T](name),
		FilterFieldResolvable:     NewFilterFieldResolvable(name),
		TextInputBlock:            bfield.NewTextInputBlock(),
	}
	resolvable.ClearableBool = true
	return resolvable
}

// ---- input-specific setters (static config) ----

func (tfc *TextFilterResolvable[T]) Type(typeStr config2.InputType) *TextFilterResolvable[T] {
	tfc.TypeStr = typeStr.String()
	return tfc
}
func (tfc *TextFilterResolvable[T]) Email() *TextFilterResolvable[T] {
	tfc.TypeStr = config2.EmailInputType.String()
	return tfc
}
func (tfc *TextFilterResolvable[T]) Password() *TextFilterResolvable[T] {
	tfc.TypeStr = config2.PasswordInputType.String()
	return tfc
}
func (tfc *TextFilterResolvable[T]) Number() *TextFilterResolvable[T] {
	tfc.TypeStr = config2.NumberInputType.String()
	return tfc
}
func (tfc *TextFilterResolvable[T]) Text() *TextFilterResolvable[T] {
	tfc.TypeStr = config2.TextInputType.String()
	return tfc
}
func (tfc *TextFilterResolvable[T]) URL() *TextFilterResolvable[T] {
	tfc.TypeStr = config2.URLInputType.String()
	return tfc
}
func (tfc *TextFilterResolvable[T]) Telephone() *TextFilterResolvable[T] {
	tfc.TypeStr = config2.TelephoneInputType.String()
	return tfc
}
func (tfc *TextFilterResolvable[T]) Mode(modeStr string) *TextFilterResolvable[T] {
	tfc.ModeStr = modeStr
	return tfc
}
func (tfc *TextFilterResolvable[T]) ModeNone() *TextFilterResolvable[T] {
	tfc.ModeStr = config2.NoneInputMode.String()
	return tfc
}
func (tfc *TextFilterResolvable[T]) ModeText() *TextFilterResolvable[T] {
	tfc.ModeStr = config2.TextInputMode.String()
	return tfc
}
func (tfc *TextFilterResolvable[T]) ModeDecimal() *TextFilterResolvable[T] {
	tfc.ModeStr = config2.DecimalInputMode.String()
	return tfc
}
func (tfc *TextFilterResolvable[T]) ModeNumeric() *TextFilterResolvable[T] {
	tfc.ModeStr = config2.NumericInputMode.String()
	return tfc
}
func (tfc *TextFilterResolvable[T]) ModeTelephone() *TextFilterResolvable[T] {
	tfc.ModeStr = config2.TelephoneInputMode.String()
	return tfc
}
func (tfc *TextFilterResolvable[T]) ModeSearch() *TextFilterResolvable[T] {
	tfc.ModeStr = config2.SearchInputMode.String()
	return tfc
}
func (tfc *TextFilterResolvable[T]) ModeEmail() *TextFilterResolvable[T] {
	tfc.ModeStr = config2.EmailInputMode.String()
	return tfc
}
func (tfc *TextFilterResolvable[T]) ModeURL() *TextFilterResolvable[T] {
	tfc.ModeStr = config2.URLInputMode.String()
	return tfc
}
func (tfc *TextFilterResolvable[T]) NumericStep(step float64) *TextFilterResolvable[T] {
	tfc.NumericStepFlt = step
	return tfc
}

// Autocomplete sets the filter's autofill tokens, as an input field's does: "on" without any, off unless it is
// called.
func (tfc *TextFilterResolvable[T]) Autocomplete(tokens ...string) *TextFilterResolvable[T] {
	tfc.AutocompleteStr = bfield.Autocomplete(tokens...)
	return tfc
}

func (tfc *TextFilterResolvable[T]) PrefixIcon(ic *icon.Icon) *TextFilterResolvable[T] {
	tfc.PrefixIconObj = ic
	return tfc
}
func (tfc *TextFilterResolvable[T]) PostfixIcon(ic *icon.Icon) *TextFilterResolvable[T] {
	tfc.PostfixIconObj = ic
	return tfc
}

// Debounce sets the wait applied between keystrokes
// and the table refresh. Defaults to the app's InputDebounceMs (500ms unless
// configured), read when the filter renders.
func (tfc *TextFilterResolvable[T]) Debounce(d time.Duration) *TextFilterResolvable[T] {
	tfc.DebounceMsInt = uint(max(tools.Milliseconds(d), 0))
	tfc.debounceSet = true
	return tfc
}

// Clearable renders a clear (X) control at the filter input's far right that
// empties the input via Alpine when clicked. On by default for text filters;
// Clearable(false) removes it.
func (tfc *TextFilterResolvable[T]) Clearable(on ...bool) *TextFilterResolvable[T] {
	tfc.ClearableBool = len(on) == 0 || on[0]
	return tfc
}

// Float forces a numeric input that accepts decimal values. Mirrors the form
// input's Float(); the default step of 0.01 keeps decimals valid.
func (tfc *TextFilterResolvable[T]) Float() *TextFilterResolvable[T] {
	tfc.TypeStr = config2.NumberInputType.String()
	return tfc
}

// Integer forces a numeric input that only accepts whole numbers by stepping
// in increments of 1. Mirrors the form input's Integer().
func (tfc *TextFilterResolvable[T]) Integer() *TextFilterResolvable[T] {
	tfc.TypeStr = config2.NumberInputType.String()
	tfc.NumericStepFlt = 1.0
	return tfc
}

// MinValue sets the min attribute on numeric filter inputs.
func (tfc *TextFilterResolvable[T]) MinValue(val float64) *TextFilterResolvable[T] {
	tfc.MinValueFlt = val
	tfc.MinValueSetBool = true
	return tfc
}

// MaxValue sets the max attribute on numeric filter inputs.
func (tfc *TextFilterResolvable[T]) MaxValue(val float64) *TextFilterResolvable[T] {
	tfc.MaxValueFlt = val
	tfc.MaxValueSetBool = true
	return tfc
}

// Length sets both min and max lengths to the same value.
func (tfc *TextFilterResolvable[T]) Length(length int) *TextFilterResolvable[T] {
	tfc.MinLengthInt = length
	tfc.MaxLengthInt = length
	return tfc
}

// MinLength sets the minlength attribute on text filter inputs.
func (tfc *TextFilterResolvable[T]) MinLength(length int) *TextFilterResolvable[T] {
	tfc.MinLengthInt = length
	return tfc
}

// MaxLength sets the maxlength attribute on text filter inputs.
func (tfc *TextFilterResolvable[T]) MaxLength(length int) *TextFilterResolvable[T] {
	tfc.MaxLengthInt = length
	return tfc
}

// Placeholder sets the greyed-out hint text shown when the filter is empty.
func (tfc *TextFilterResolvable[T]) Placeholder(placeholder string) *TextFilterResolvable[T] {
	tfc.PlaceholderStr = placeholder
	return tfc
}

// Resolve assembles the concrete text filter for this request.
func (tfc *TextFilterResolvable[T]) Resolve(ctx *ctxdriver.Column) ITableFilter[T] {
	concrete := NewTextFilterConcrete[T](tfc.GetKey())
	concrete.UniversalFilter = tfc.UniversalFilterResolvable.Resolve()
	concrete.FilterField = tfc.FilterFieldResolvable.Resolve(ctx)
	concrete.TextInputBlock = tfc.TextInputBlock
	concrete.DebounceMsInt = ctxbase.ConfigFor(ctx).GetInputDebounceMs()
	if tfc.debounceSet || tfc.DebounceMsInt != 0 {
		concrete.DebounceMsInt = tfc.DebounceMsInt
	}
	return concrete
}

// GENERATED METHODS - DO NOT EDIT MANUALLY
// Generated by: go run internal/cmd/genbuilders/main.go
// To regenerate: go generate ./...

// Label sets the filter's label. Without one, the label is the filter's name
// in words: "Published at" for PublishedAt.
func (swc *TextFilterResolvable[T]) Label(label string) *TextFilterResolvable[T] {
	tools.SetFieldValue(&swc.LabelStr, label)
	return swc
}

// LabelFn is a callback alias for Label
func (swc *TextFilterResolvable[T]) LabelFn(fn func(ctx *ctxdriver.Column) (string, error)) *TextFilterResolvable[T] {
	tools.SetFieldValue(&swc.LabelStr, fn)
	return swc
}

// Inline specifies if the label should be placed inline with the filter component
func (swc *TextFilterResolvable[T]) Inline(on ...bool) *TextFilterResolvable[T] {
	tools.SetFieldValue(&swc.InlineBool, len(on) == 0 || on[0])
	return swc
}

// Description specifies the filter component's description (if applicable)
func (swc *TextFilterResolvable[T]) Description(des string) *TextFilterResolvable[T] {
	tools.SetFieldValue(&swc.DescriptionStr, des)
	return swc
}

// DescriptionFn is a callback alias for Description
func (swc *TextFilterResolvable[T]) DescriptionFn(fn func(ctx *ctxdriver.Column) (string, error)) *TextFilterResolvable[T] {
	tools.SetFieldValue(&swc.DescriptionStr, fn)
	return swc
}

// Tooltip specifies the tooltip of the filter component
func (swc *TextFilterResolvable[T]) Tooltip(tip string) *TextFilterResolvable[T] {
	tools.SetFieldValue(&swc.TooltipStr, tip)
	return swc
}

// TooltipFn is a callback alias for Tooltip
func (swc *TextFilterResolvable[T]) TooltipFn(fn func(ctx *ctxdriver.Column) (string, error)) *TextFilterResolvable[T] {
	tools.SetFieldValue(&swc.TooltipStr, fn)
	return swc
}

// Disabled shows the filter but keeps the user from changing it. The table
// ignores any value a request gives a disabled filter and applies its default
// (or no value), so a disabled filter can keep a user to one scope.
func (swc *TextFilterResolvable[T]) Disabled(on ...bool) *TextFilterResolvable[T] {
	tools.SetFieldValue(&swc.DisabledBool, len(on) == 0 || on[0])
	return swc
}

// DisabledFn is a callback alias for Disabled
func (swc *TextFilterResolvable[T]) DisabledFn(fn func(ctx *ctxdriver.Column) (bool, error)) *TextFilterResolvable[T] {
	tools.SetFieldValue(&swc.DisabledBool, fn)
	return swc
}

// Hidden hides the filter's control for this request. A hidden filter still
// takes the value a request gives it (a field's Broadcast, a link into the
// table), so it is not access control: scope the rows in the driver
// (DriverFn, WithGlobalQuery), or lock the filter with Disabled or DisabledFn.
func (swc *TextFilterResolvable[T]) Hidden(on ...bool) *TextFilterResolvable[T] {
	tools.SetFieldValue(&swc.HiddenBool, len(on) == 0 || on[0])
	return swc
}

// HiddenFn is a callback alias for Hidden
func (swc *TextFilterResolvable[T]) HiddenFn(fn func(ctx *ctxdriver.Column) (bool, error)) *TextFilterResolvable[T] {
	tools.SetFieldValue(&swc.HiddenBool, fn)
	return swc
}

// Attributes allows you to supply custom HTML attributes to this filter. A
// class joins the filter element's own classes.
func (swc *TextFilterResolvable[T]) Attributes(attrs templ.Attributes) *TextFilterResolvable[T] {
	tools.SetFieldValue(&swc.AttributesMap, map[string]any(attrs))
	return swc
}

// DefaultValue specifies the default value for this filter element
func (swc *TextFilterResolvable[T]) DefaultValue(value string) *TextFilterResolvable[T] {
	tools.SetFieldValue(&swc.FilterFieldResolvable.DefaultValueArr, []string{value})
	return swc
}

// DefaultValueFn is a callback alias for DefaultValue, resolved for each request
func (swc *TextFilterResolvable[T]) DefaultValueFn(fn func(ctx *ctxdriver.Column) (string, error)) *TextFilterResolvable[T] {
	tools.SetFieldValue(&swc.FilterFieldResolvable.DefaultValueArr, tools.MapFn(fn, func(value string) []string { return []string{value} }))
	return swc
}

// DefaultValueArr specifies the default values for this filter element
func (swc *TextFilterResolvable[T]) DefaultValueArr(value []string) *TextFilterResolvable[T] {
	tools.SetFieldValue(&swc.FilterFieldResolvable.DefaultValueArr, value)
	return swc
}

// DefaultValueArrFn is a callback alias for DefaultValueArr, resolved for each request
func (swc *TextFilterResolvable[T]) DefaultValueArrFn(fn func(ctx *ctxdriver.Column) ([]string, error)) *TextFilterResolvable[T] {
	tools.SetFieldValue(&swc.FilterFieldResolvable.DefaultValueArr, fn)
	return swc
}

// HideFromActiveFilters keeps this filter out of the active-filters bar and Clear All.
func (swc *TextFilterResolvable[T]) HideFromActiveFilters(on ...bool) *TextFilterResolvable[T] {
	swc.HideFromActiveFiltersBool = len(on) == 0 || on[0]
	return swc
}

// Pinned places this filter to the right of the filter modal inline with your search bar.
func (swc *TextFilterResolvable[T]) Pinned(on ...bool) *TextFilterResolvable[T] {
	if len(on) > 0 && !on[0] {
		swc.PositionSet.Delete(config.Pinned)
		return swc
	}
	swc.PositionSet.Add(config.Pinned)
	return swc
}

// AboveTable places this filter above the table.
func (swc *TextFilterResolvable[T]) AboveTable(on ...bool) *TextFilterResolvable[T] {
	if len(on) > 0 && !on[0] {
		swc.PositionSet.Delete(config.AboveTable)
		return swc
	}
	swc.PositionSet.Add(config.AboveTable)
	return swc
}

// InFilterModal places this filter in the filter modal.
func (swc *TextFilterResolvable[T]) InFilterModal(on ...bool) *TextFilterResolvable[T] {
	if len(on) > 0 && !on[0] {
		swc.PositionSet.Delete(config.Modal)
		return swc
	}
	swc.PositionSet.Add(config.Modal)
	return swc
}

// END GENERATED METHODS
