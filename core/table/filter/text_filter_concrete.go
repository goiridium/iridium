package filter

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/blocks/bfield"
	config2 "github.com/iridiumgo/iridium/core/field/components/config"
	"github.com/iridiumgo/iridium/core/table/filter/config"
)

// TextFilterConcrete is the workhorse filter — a free-form text input that
// runs the user-supplied Query callback every time the input changes
// (debounced).  Type / Mode setters mirror the HTML <input type=...>
// inputmode=... attributes so the right keyboard shows up on mobile and
// the browser applies the right validation hints.
//
// Type parameters mirror the rest of the filter family:
//   - T     — the model type the table is over.
//   - Query — the driver-specific filter callback signature; the driver
//     picks the matching callback off the filter at list-query time.
//     E.g. for the slice driver: func(*T, *ctxTable.FilterQuery) bool.
type TextFilterConcrete[T core.Model, Query any] struct {
	*UniversalFilter[T, Query]
	*FilterField
	*bfield.TextInputBlock
}

func NewTextFilterConcrete[T core.Model, Query any](name string) *TextFilterConcrete[T, Query] {
	return &TextFilterConcrete[T, Query]{
		UniversalFilter: NewUniversalFilter[T, Query](name),
		FilterField:     NewFilterField(name),
		TextInputBlock:  bfield.NewTextInputBlock(),
	}
}

// Local
func (tfc *TextFilterConcrete[T, Query]) Type(typeStr string) *TextFilterConcrete[T, Query] {
	tfc.TypeStr = typeStr
	return tfc
}

func (tfc *TextFilterConcrete[T, Query]) Email() *TextFilterConcrete[T, Query] {
	tfc.TypeStr = config2.EmailInputType.String()
	return tfc
}

func (tfc *TextFilterConcrete[T, Query]) Password() *TextFilterConcrete[T, Query] {
	tfc.TypeStr = config2.PasswordInputType.String()
	return tfc
}

func (tfc *TextFilterConcrete[T, Query]) Number() *TextFilterConcrete[T, Query] {
	tfc.TypeStr = config2.NumberInputType.String()
	return tfc
}

func (tfc *TextFilterConcrete[T, Query]) Text() *TextFilterConcrete[T, Query] {
	tfc.TypeStr = config2.TextInputType.String()
	return tfc
}

func (tfc *TextFilterConcrete[T, Query]) URL() *TextFilterConcrete[T, Query] {
	tfc.TypeStr = config2.URLInputType.String()
	return tfc
}

func (tfc *TextFilterConcrete[T, Query]) Telephone() *TextFilterConcrete[T, Query] {
	tfc.TypeStr = config2.TelephoneInputType.String()
	return tfc
}

func (tfc *TextFilterConcrete[T, Query]) Mode(modeStr string) *TextFilterConcrete[T, Query] {
	tfc.ModeStr = modeStr
	return tfc
}

func (tfc *TextFilterConcrete[T, Query]) ModeNone() *TextFilterConcrete[T, Query] {
	tfc.TypeStr = config2.NoneInputMode.String()
	return tfc
}

func (tfc *TextFilterConcrete[T, Query]) ModeText() *TextFilterConcrete[T, Query] {
	tfc.TypeStr = config2.TextInputMode.String()
	return tfc
}

func (tfc *TextFilterConcrete[T, Query]) ModeDecimal() *TextFilterConcrete[T, Query] {
	tfc.TypeStr = config2.DecimalInputMode.String()
	return tfc
}

func (tfc *TextFilterConcrete[T, Query]) ModeNumeric() *TextFilterConcrete[T, Query] {
	tfc.TypeStr = config2.NumericInputMode.String()
	return tfc
}

func (tfc *TextFilterConcrete[T, Query]) ModeTelephone() *TextFilterConcrete[T, Query] {
	tfc.TypeStr = config2.TelephoneInputMode.String()
	return tfc
}

func (tfc *TextFilterConcrete[T, Query]) ModeSearch() *TextFilterConcrete[T, Query] {
	tfc.TypeStr = config2.SearchInputMode.String()
	return tfc
}

func (tfc *TextFilterConcrete[T, Query]) ModeEmail() *TextFilterConcrete[T, Query] {
	tfc.TypeStr = config2.EmailInputMode.String()
	return tfc
}

func (tfc *TextFilterConcrete[T, Query]) ModeURL() *TextFilterConcrete[T, Query] {
	tfc.TypeStr = config2.URLInputMode.String()
	return tfc
}

func (tfc *TextFilterConcrete[T, Query]) NumericStep(step float64) *TextFilterConcrete[T, Query] {
	tfc.NumericStepFlt = step
	return tfc
}

func (tfc *TextFilterConcrete[T, Query]) Autocomplete() *TextFilterConcrete[T, Query] {
	tfc.AutocompleteBool = true
	return tfc
}

func (tfc *TextFilterConcrete[T, Query]) PrefixIcon(ic *icon.Icon) *TextFilterConcrete[T, Query] {
	tfc.PrefixIconObj = ic
	return tfc
}

func (tfc *TextFilterConcrete[T, Query]) PostfixIcon(ic *icon.Icon) *TextFilterConcrete[T, Query] {
	tfc.PostfixIconObj = ic
	return tfc
}

// View Interfaces

func (tfc *TextFilterConcrete[T, Query]) GetPrefixIcon() *icon.Icon {
	return tfc.PrefixIconObj
}

func (tfc *TextFilterConcrete[T, Query]) GetPostfixIcon() *icon.Icon {
	return tfc.PostfixIconObj
}

func (tfc *TextFilterConcrete[T, Query]) GetType() string {
	return tfc.TypeStr
}

func (tfc *TextFilterConcrete[T, Query]) GetMode() string {
	return tfc.ModeStr
}

func (tfc *TextFilterConcrete[T, Query]) GetName() string {
	return tfc.Key
}

func (tfc *TextFilterConcrete[T, Query]) GetLabel() string {
	return tfc.LabelStr
}

func (tfc *TextFilterConcrete[T, Query]) GetSingleValue() string {
	return ""
}

func (tfc *TextFilterConcrete[T, Query]) GetDescription() string {
	return tfc.FilterField.DescriptionStr
}

func (tfc *TextFilterConcrete[T, Query]) GetInline() bool {
	return tfc.InlineBool
}

func (tfc *TextFilterConcrete[T, Query]) GetNumericStep() float64 {
	return tfc.NumericStepFlt
}

func (tfc *TextFilterConcrete[T, Query]) IsAutocompleted() bool {
	return tfc.AutocompleteBool
}

func (tfc *TextFilterConcrete[T, Query]) IsDisabled() bool {
	return tfc.DisabledBool
}
func (tfc *TextFilterConcrete[T, Query]) GetPlaceholderStr() string {
	return tfc.PlaceholderStr
}

func (tfc *TextFilterConcrete[T, Query]) Component() templ.Component {
	if tfc.HiddenBool {
		return templ.NopComponent
	}
	tfc.AttributesMap = map[string]any{
		"@input.debounce": "setFilter('" + tfc.Key + "', $event.target.value)",
		"x-model":         "filters." + tfc.Key,
	}
	return tfc.TextInputBlock.BlockComponent(tfc)
}

// GENERATED METHODS - DO NOT EDIT MANUALLY
// Generated by: go run tools/generate_builders/main.go
// To regenerate: go generate ./...

// Label specifies the label of the filter element
func (swc *TextFilterConcrete[T, Query]) Label(label string) *TextFilterConcrete[T, Query] {
	swc.LabelStr = label
	return swc
}

// Inline specifies if the label should be placed inline with the filter component
func (swc *TextFilterConcrete[T, Query]) Inline() *TextFilterConcrete[T, Query] {
	swc.InlineBool = true
	return swc
}

// Description specifics the filter component's description (if applicable)
func (swc *TextFilterConcrete[T, Query]) Description(des string) *TextFilterConcrete[T, Query] {
	swc.DescriptionStr = des
	return swc
}

// Tooltip specifies the tooltip of the filter component
func (swc *TextFilterConcrete[T, Query]) Tooltip(tip string) *TextFilterConcrete[T, Query] {
	swc.TooltipStr = tip
	return swc
}

// Disabled determines if the filter component should remain visible, yet disabled from user input
func (swc *TextFilterConcrete[T, Query]) Disabled() *TextFilterConcrete[T, Query] {
	swc.DisabledBool = true
	return swc
}

// Attributes allows you to supply custom HTML attributes to this filter
func (swc *TextFilterConcrete[T, Query]) Attributes(attrs map[string]any) *TextFilterConcrete[T, Query] {
	swc.AttributesMap = attrs
	return swc
}

// DefaultValue specifies the default value for this filter element
func (swc *TextFilterConcrete[T, Query]) DefaultValue(value string) *TextFilterConcrete[T, Query] {
	swc.DefaultValueArr = []string{value}
	return swc
}

func (swc *TextFilterConcrete[T, Query]) DefaultArrValue(value []string) *TextFilterConcrete[T, Query] {
	swc.DefaultValueArr = value
	return swc
}

func (swc *TextFilterConcrete[T, Query]) Query(fn Query) *TextFilterConcrete[T, Query] {
	swc.QueryCallback = fn
	swc.UsingCustomQueryCallbackBool = true
	return swc
}

// HideFromActiveFilters keeps this filter out of the active-filters bar and Clear All.
func (swc *TextFilterConcrete[T, Query]) HideFromActiveFilters() *TextFilterConcrete[T, Query] {
	swc.HideFromActiveFiltersBool = true
	return swc
}

// Pinned places this filter to the right of the filter modal inline with your search bar.
func (swc *TextFilterConcrete[T, Query]) Pinned() *TextFilterConcrete[T, Query] {
	swc.PositionSet.Add(config.Pinned)
	return swc
}

// AboveTable places this filter above the table.
func (swc *TextFilterConcrete[T, Query]) AboveTable() *TextFilterConcrete[T, Query] {
	swc.PositionSet.Add(config.AboveTable)
	return swc
}

// InFilterModal places this filter in the filter modal.
func (swc *TextFilterConcrete[T, Query]) InFilterModal() *TextFilterConcrete[T, Query] {
	swc.PositionSet.Add(config.Modal)
	return swc
}

// END GENERATED METHODS
