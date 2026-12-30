package filters

import (
	"strconv"
	"strings"
	"time"

	"github.com/goiridium/iridium/core/tools"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-icons/icon"
	irconfig "github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/blocks/bfield"
	config2 "github.com/goiridium/iridium/core/field/fields/config"
	"github.com/goiridium/iridium/core/table/filters/config"
)

// TextFilterConcrete is a free-form filter input. Type and mode setters mirror
// the corresponding HTML attributes.
type TextFilterConcrete[T core.Model] struct {
	*UniversalFilter[T]
	*FilterField
	*bfield.TextInputBlock
	// DebounceMs is the Alpine debounce applied to the input's model and change
	// bindings. It matches the global form-input default (500ms) and prevents a
	// server refresh per keystroke.
	DebounceMsInt uint
}

// NormalizeValue drops the spaces around a typed value, which pasted text
// often carries and the values it should match don't.
func (tfc *TextFilterConcrete[T]) NormalizeValue(value string) string {
	return strings.TrimSpace(value)
}

func NewTextFilterConcrete[T core.Model](name string) *TextFilterConcrete[T] {
	concrete := &TextFilterConcrete[T]{
		UniversalFilter: NewUniversalFilter[T](name),
		FilterField:     NewFilterField(name),
		TextInputBlock:  bfield.NewTextInputBlock(),
		// Resolve gives the filter its app's InputDebounceMs.
		DebounceMsInt: irconfig.DefaultInputDebounceMs,
	}
	concrete.ClearableBool = true
	return concrete
}

// Local
func (tfc *TextFilterConcrete[T]) Type(typeStr config2.InputType) *TextFilterConcrete[T] {
	tfc.TypeStr = typeStr.String()
	return tfc
}

func (tfc *TextFilterConcrete[T]) Email() *TextFilterConcrete[T] {
	tfc.TypeStr = config2.EmailInputType.String()
	return tfc
}

func (tfc *TextFilterConcrete[T]) Password() *TextFilterConcrete[T] {
	tfc.TypeStr = config2.PasswordInputType.String()
	return tfc
}

func (tfc *TextFilterConcrete[T]) Number() *TextFilterConcrete[T] {
	tfc.TypeStr = config2.NumberInputType.String()
	return tfc
}

func (tfc *TextFilterConcrete[T]) Text() *TextFilterConcrete[T] {
	tfc.TypeStr = config2.TextInputType.String()
	return tfc
}

func (tfc *TextFilterConcrete[T]) URL() *TextFilterConcrete[T] {
	tfc.TypeStr = config2.URLInputType.String()
	return tfc
}

func (tfc *TextFilterConcrete[T]) Telephone() *TextFilterConcrete[T] {
	tfc.TypeStr = config2.TelephoneInputType.String()
	return tfc
}

func (tfc *TextFilterConcrete[T]) Mode(modeStr string) *TextFilterConcrete[T] {
	tfc.ModeStr = modeStr
	return tfc
}

func (tfc *TextFilterConcrete[T]) ModeNone() *TextFilterConcrete[T] {
	tfc.ModeStr = config2.NoneInputMode.String()
	return tfc
}

func (tfc *TextFilterConcrete[T]) ModeText() *TextFilterConcrete[T] {
	tfc.ModeStr = config2.TextInputMode.String()
	return tfc
}

func (tfc *TextFilterConcrete[T]) ModeDecimal() *TextFilterConcrete[T] {
	tfc.ModeStr = config2.DecimalInputMode.String()
	return tfc
}

func (tfc *TextFilterConcrete[T]) ModeNumeric() *TextFilterConcrete[T] {
	tfc.ModeStr = config2.NumericInputMode.String()
	return tfc
}

func (tfc *TextFilterConcrete[T]) ModeTelephone() *TextFilterConcrete[T] {
	tfc.ModeStr = config2.TelephoneInputMode.String()
	return tfc
}

func (tfc *TextFilterConcrete[T]) ModeSearch() *TextFilterConcrete[T] {
	tfc.ModeStr = config2.SearchInputMode.String()
	return tfc
}

func (tfc *TextFilterConcrete[T]) ModeEmail() *TextFilterConcrete[T] {
	tfc.ModeStr = config2.EmailInputMode.String()
	return tfc
}

func (tfc *TextFilterConcrete[T]) ModeURL() *TextFilterConcrete[T] {
	tfc.ModeStr = config2.URLInputMode.String()
	return tfc
}

func (tfc *TextFilterConcrete[T]) NumericStep(step float64) *TextFilterConcrete[T] {
	tfc.NumericStepFlt = step
	return tfc
}

// Autocomplete sets the filter's autofill tokens, as an input field's does: "on" without any, off unless it is
// called.
func (tfc *TextFilterConcrete[T]) Autocomplete(tokens ...string) *TextFilterConcrete[T] {
	tfc.AutocompleteStr = bfield.Autocomplete(tokens...)
	return tfc
}

func (tfc *TextFilterConcrete[T]) PrefixIcon(ic *icon.Icon) *TextFilterConcrete[T] {
	tfc.PrefixIconObj = ic
	return tfc
}

func (tfc *TextFilterConcrete[T]) PostfixIcon(ic *icon.Icon) *TextFilterConcrete[T] {
	tfc.PostfixIconObj = ic
	return tfc
}

// Debounce sets the wait applied between keystrokes
// and the table refresh. Defaults to the global 500ms input debounce rate.
func (tfc *TextFilterConcrete[T]) Debounce(d time.Duration) *TextFilterConcrete[T] {
	tfc.DebounceMsInt = uint(max(tools.Milliseconds(d), 0))
	return tfc
}

// Clearable renders a clear (X) control at the filter input's far right that
// empties the input via Alpine when clicked. On by default for text filters.
func (tfc *TextFilterConcrete[T]) Clearable(on ...bool) *TextFilterConcrete[T] {
	tfc.ClearableBool = len(on) == 0 || on[0]
	return tfc
}

// Float forces a numeric input that accepts decimal values. Mirrors the form
// input's Float(); the default step of 0.01 keeps decimals valid.
func (tfc *TextFilterConcrete[T]) Float() *TextFilterConcrete[T] {
	tfc.TypeStr = config2.NumberInputType.String()
	return tfc
}

// Integer forces a numeric input that only accepts whole numbers by stepping
// in increments of 1. Mirrors the form input's Integer().
func (tfc *TextFilterConcrete[T]) Integer() *TextFilterConcrete[T] {
	tfc.TypeStr = config2.NumberInputType.String()
	tfc.NumericStepFlt = 1.0
	return tfc
}

// MinValue sets the min attribute on numeric filter inputs.
func (tfc *TextFilterConcrete[T]) MinValue(val float64) *TextFilterConcrete[T] {
	tfc.MinValueFlt = val
	tfc.MinValueSetBool = true
	return tfc
}

// MaxValue sets the max attribute on numeric filter inputs.
func (tfc *TextFilterConcrete[T]) MaxValue(val float64) *TextFilterConcrete[T] {
	tfc.MaxValueFlt = val
	tfc.MaxValueSetBool = true
	return tfc
}

// Length sets both min and max lengths to the same value.
func (tfc *TextFilterConcrete[T]) Length(length int) *TextFilterConcrete[T] {
	tfc.MinLengthInt = length
	tfc.MaxLengthInt = length
	return tfc
}

// MinLength sets the minlength attribute on text filter inputs.
func (tfc *TextFilterConcrete[T]) MinLength(length int) *TextFilterConcrete[T] {
	tfc.MinLengthInt = length
	return tfc
}

// MaxLength sets the maxlength attribute on text filter inputs.
func (tfc *TextFilterConcrete[T]) MaxLength(length int) *TextFilterConcrete[T] {
	tfc.MaxLengthInt = length
	return tfc
}

// Placeholder sets the greyed-out hint text shown when the filter is empty.
func (tfc *TextFilterConcrete[T]) Placeholder(placeholder string) *TextFilterConcrete[T] {
	tfc.PlaceholderStr = placeholder
	return tfc
}

// View Interfaces

func (tfc *TextFilterConcrete[T]) GetPrefixIcon() *icon.Icon {
	return tfc.PrefixIconObj
}

func (tfc *TextFilterConcrete[T]) GetPostfixIcon() *icon.Icon {
	return tfc.PostfixIconObj
}

func (tfc *TextFilterConcrete[T]) GetType() string {
	return tfc.TypeStr
}

func (tfc *TextFilterConcrete[T]) GetMode() string {
	return tfc.ModeStr
}

func (tfc *TextFilterConcrete[T]) GetName() string {
	return tfc.Key
}

func (tfc *TextFilterConcrete[T]) GetLabel() string {
	return tfc.LabelStr
}

func (tfc *TextFilterConcrete[T]) GetSingleValue() string {
	return ""
}

func (tfc *TextFilterConcrete[T]) GetDescription() string {
	return tfc.FilterField.DescriptionStr
}

func (tfc *TextFilterConcrete[T]) GetInline() bool {
	return tfc.InlineBool
}

func (tfc *TextFilterConcrete[T]) GetNumericStep() float64 {
	return tfc.NumericStepFlt
}

func (tfc *TextFilterConcrete[T]) IsDisabled() bool {
	return tfc.DisabledBool
}
func (tfc *TextFilterConcrete[T]) GetPlaceholder() string {
	return tfc.PlaceholderStr
}

func (tfc *TextFilterConcrete[T]) Component() templ.Component {
	if tfc.HiddenBool {
		return templ.NopComponent
	}
	if tfc.AttributesMap == nil {
		tfc.AttributesMap = map[string]any{}
	}
	debounce := ""
	if tfc.DebounceMsInt > 0 {
		debounce = ".debounce." + strconv.FormatUint(uint64(tfc.DebounceMsInt), 10) + "ms"
	}
	hasBinding := func(prefix string) bool {
		for key := range tfc.AttributesMap {
			if key == prefix || strings.HasPrefix(key, prefix+".") {
				return true
			}
		}
		return false
	}
	if !hasBinding("@input") {
		tfc.AttributesMap["@input"+debounce] = "setFilter(" + alpineKey(tfc.Key) + ", $event.target.value)"
	}
	// setFilter is the only writer; the field follows the table's state one
	// way. An x-model on filters.<Key> would assign a property, which the CSP
	// build of Alpine refuses.
	if !hasBinding("x-model") && !hasBinding(":value") && !hasBinding("x-bind:value") {
		tfc.AttributesMap[":value"] = "filters[" + alpineKey(tfc.Key) + "] || ''"
	}
	return tfc.TextInputBlock.BlockComponent(tfc)
}

// GENERATED METHODS - DO NOT EDIT MANUALLY
// Generated by: go run internal/cmd/genbuilders/main.go
// To regenerate: go generate ./...

// Label specifies the label of the filter element
func (swc *TextFilterConcrete[T]) Label(label string) *TextFilterConcrete[T] {
	swc.LabelStr = label
	return swc
}

// Inline specifies if the label should be placed inline with the filter component
func (swc *TextFilterConcrete[T]) Inline(on ...bool) *TextFilterConcrete[T] {
	swc.InlineBool = len(on) == 0 || on[0]
	return swc
}

// Description specifics the filter component's description (if applicable)
func (swc *TextFilterConcrete[T]) Description(des string) *TextFilterConcrete[T] {
	swc.DescriptionStr = des
	return swc
}

// Tooltip specifies the tooltip of the filter component
func (swc *TextFilterConcrete[T]) Tooltip(tip string) *TextFilterConcrete[T] {
	swc.TooltipStr = tip
	return swc
}

// Disabled shows the filter but keeps the user from changing it. The table
// ignores any value a request gives a disabled filter and applies its default
// (or no value), so a disabled filter can keep a user to one scope.
func (swc *TextFilterConcrete[T]) Disabled(on ...bool) *TextFilterConcrete[T] {
	swc.DisabledBool = len(on) == 0 || on[0]
	return swc
}

// Attributes allows you to supply custom HTML attributes to this filter
func (swc *TextFilterConcrete[T]) Attributes(attrs templ.Attributes) *TextFilterConcrete[T] {
	swc.AttributesMap = attrs
	return swc
}

// DefaultValue specifies the default value for this filter element
func (swc *TextFilterConcrete[T]) DefaultValue(value string) *TextFilterConcrete[T] {
	swc.FilterField.DefaultValueArr = []string{value}
	return swc
}

func (swc *TextFilterConcrete[T]) DefaultValueArr(value []string) *TextFilterConcrete[T] {
	swc.FilterField.DefaultValueArr = value
	return swc
}

// HideFromActiveFilters keeps this filter out of the active-filters bar and Clear All.
func (swc *TextFilterConcrete[T]) HideFromActiveFilters(on ...bool) *TextFilterConcrete[T] {
	swc.HideFromActiveFiltersBool = len(on) == 0 || on[0]
	return swc
}

// Pinned places this filter to the right of the filter modal inline with your search bar.
func (swc *TextFilterConcrete[T]) Pinned(on ...bool) *TextFilterConcrete[T] {
	if len(on) > 0 && !on[0] {
		swc.PositionSet.Delete(config.Pinned)
		return swc
	}
	swc.PositionSet.Add(config.Pinned)
	return swc
}

// AboveTable places this filter above the table.
func (swc *TextFilterConcrete[T]) AboveTable(on ...bool) *TextFilterConcrete[T] {
	if len(on) > 0 && !on[0] {
		swc.PositionSet.Delete(config.AboveTable)
		return swc
	}
	swc.PositionSet.Add(config.AboveTable)
	return swc
}

// InFilterModal places this filter in the filter modal.
func (swc *TextFilterConcrete[T]) InFilterModal(on ...bool) *TextFilterConcrete[T] {
	if len(on) > 0 && !on[0] {
		swc.PositionSet.Delete(config.Modal)
		return swc
	}
	swc.PositionSet.Add(config.Modal)
	return swc
}

// END GENERATED METHODS
