package fields

import (
	"github.com/goiridium/iridium/core/tools"
	"time"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/blocks/bfield"
	"github.com/goiridium/iridium/core/context/ctxrules"
	"github.com/goiridium/iridium/core/field/fields/config"
	"github.com/goiridium/iridium/core/rules"

	"github.com/goiridium/iridium-icons/icon"

	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
)

type InputConcrete struct {
	*field.BaseFormFieldConcrete
	*bfield.TextInputBlock
	// IntegerBool marks a number input whose value is an integer.
	IntegerBool bool
	// PatternRule is the server rule mirroring PatternStr.
	PatternRule rules.IRule
	// KeepSpacesBool saves the spaces around the text as typed.
	KeepSpacesBool bool
}

func NewInputConcrete(name string) *InputConcrete {
	return &InputConcrete{
		BaseFormFieldConcrete: field.NewBaseFormFieldConcrete(name),
		TextInputBlock:        bfield.NewTextInputBlock(),
	}
}

func (i *InputConcrete) GetName() string {
	return i.DataPathStr
}

func (i *InputConcrete) IsInline() bool {
	return i.InlineBool
}

func (i *InputConcrete) PostfixIcon(icon *icon.Icon) *InputConcrete {
	i.PostfixIconObj = icon
	return i
}

func (i *InputConcrete) PrefixIcon(icon *icon.Icon) *InputConcrete {
	i.PrefixIconObj = icon
	return i
}

func (i *InputConcrete) Placeholder(placeholder string) *InputConcrete {
	i.PlaceholderStr = placeholder
	return i
}

// Clearable renders a clear (X) control at the input's far right that empties
// the input via Alpine when clicked.
func (i *InputConcrete) Clearable(on ...bool) *InputConcrete {
	i.ClearableBool = len(on) == 0 || on[0]
	return i
}

// Email sets the html input type to 'email'
func (i *InputConcrete) Email() *InputConcrete {
	i.TypeStr = config.EmailInputType.String()
	return i
}

// Password sets the html input type to 'password'. It also adds an eye icon that allows the password to be revealed by users.
func (i *InputConcrete) Password() *InputConcrete {
	i.TypeStr = config.PasswordInputType.String()
	return i
}

// RetainsState prevents credential input from being copied into a later
// checkpoint, including through browser comparison metadata.
func (i *InputConcrete) RetainsState() bool {
	return i.BaseFormFieldConcrete.RetainsState() && i.GetType() != config.PasswordInputType.String()
}

// VisualPassword masks the input and adds a reveal control without changing
// its HTML type or identifying it to the browser as a credential field.
func (i *InputConcrete) VisualPassword(on ...bool) *InputConcrete {
	i.VisualPasswordBool = len(on) == 0 || on[0]
	return i
}

// KeepSpaces saves the spaces around the text as they were typed. By default
// a text input drops them.
func (i *InputConcrete) KeepSpaces(on ...bool) *InputConcrete {
	i.KeepSpacesBool = len(on) == 0 || on[0]
	return i
}

// KeepsSpaces reports whether the field saves the spaces around its text.
// Text that is masked keeps them, as nobody could see them go.
func (i *InputConcrete) KeepsSpaces() bool {
	return i.KeepSpacesBool || i.VisualPasswordBool || i.GetType() == config.PasswordInputType.String()
}

// TakesWholeNumbers reports whether the field is a number input for whole
// numbers alone.
func (i *InputConcrete) TakesWholeNumbers() bool {
	return i.IntegerBool && i.GetType() == config.NumberInputType.String()
}

// Text set the html input type to 'text'. This is the default input type.
func (i *InputConcrete) Text() *InputConcrete {
	i.TypeStr = config.TextInputType.String()
	return i
}

// Number sets the html input type to 'number'.
func (i *InputConcrete) Number() *InputConcrete {
	i.TypeStr = config.NumberInputType.String()
	return i
}

// Integer sets the html input type to 'number' with whole-number steps.
func (i *InputConcrete) Integer() *InputConcrete {
	i.TypeStr = config.NumberInputType.String()
	i.NumericStepFlt = 1.0
	return i
}

// Float sets the html input type to 'number' and allows decimal values.
func (i *InputConcrete) Float() *InputConcrete {
	i.TypeStr = config.NumberInputType.String()
	return i
}

// NumericStep sets the step attribute on numeric type inputs. You should apply Number when in use as well.
func (i *InputConcrete) NumericStep(step float64) *InputConcrete {
	i.NumericStepFlt = step
	return i
}

// Autocomplete tells browsers and password managers what the input holds, in the autofill tokens of its
// autocomplete attribute: Autocomplete("username"), Autocomplete("shipping", "street-address"). Without tokens
// it lets the browser fill the input in as it sees fit ("on"); Autocomplete("off"), the default, asks it not to.
// An autocomplete of your own in Attributes takes its place.
func (i *InputConcrete) Autocomplete(tokens ...string) *InputConcrete {
	i.AutocompleteStr = bfield.Autocomplete(tokens...)
	return i
}

// Telephone sets the html input type to 'tel'
func (i *InputConcrete) Telephone() *InputConcrete {
	i.TypeStr = config.TelephoneInputType.String()
	return i
}

// URL sets the html input type to 'url'
func (i *InputConcrete) URL() *InputConcrete {
	i.TypeStr = config.URLInputType.String()
	return i
}

// Type allows you to programmatically set the html input's type.
func (i *InputConcrete) Type(t config.InputType) *InputConcrete {
	i.TypeStr = t.String()
	return i
}

// Mode sets the html input's mode attribute.
func (i *InputConcrete) Mode(mode config.InputMode) *InputConcrete {
	i.ModeStr = mode.String()
	return i
}

// ModeNone sets the html input type's mode to 'none'
func (i *InputConcrete) ModeNone() *InputConcrete {
	i.ModeStr = config.NoneInputMode.String()
	return i
}

// ModeText sets the html input type's mode to 'text'
func (i *InputConcrete) ModeText() *InputConcrete {
	i.ModeStr = config.TextInputMode.String()
	return i
}

// ModeDecimal sets the html input type's mode to 'decimal'
func (i *InputConcrete) ModeDecimal() *InputConcrete {
	i.ModeStr = config.DecimalInputMode.String()
	return i
}

// ModeNumeric sets the html input type's mode to 'numeric'
func (i *InputConcrete) ModeNumeric() *InputConcrete {
	i.ModeStr = config.NumericInputMode.String()
	return i
}

// ModeTelephone sets the html input type's mode to 'tel'
func (i *InputConcrete) ModeTelephone() *InputConcrete {
	i.ModeStr = config.TelephoneInputMode.String()
	return i
}

// ModeSearch sets the html input type's mode to 'search'
func (i *InputConcrete) ModeSearch() *InputConcrete {
	i.ModeStr = config.SearchInputMode.String()
	return i
}

// ModeEmail sets the html input type's mode to 'email'
func (i *InputConcrete) ModeEmail() *InputConcrete {
	i.ModeStr = config.EmailInputMode.String()
	return i
}

// ModeURL sets the html input type's mode to 'url'
func (i *InputConcrete) ModeURL() *InputConcrete {
	i.ModeStr = config.URLInputMode.String()
	return i
}

func (i *InputConcrete) MaxValue(val float64) *InputConcrete {
	i.MaxValueFlt = val
	i.MaxValueSetBool = true
	return i
}

func (i *InputConcrete) MinValue(val float64) *InputConcrete {
	i.MinValueFlt = val
	i.MinValueSetBool = true
	return i
}

func (i *InputConcrete) Length(length int) *InputConcrete {
	i.MaxLengthInt = length
	i.MinLengthInt = length
	return i
}

func (i *InputConcrete) MinLength(length int) *InputConcrete {
	i.MinLengthInt = length
	return i
}

func (i *InputConcrete) MaxLength(length int) *InputConcrete {
	i.MaxLengthInt = length
	return i
}

func (i *InputConcrete) GenerateImplicitRules() []rules.IRule {
	if i.ImplicitRulesBool == false {
		return []rules.IRule{}
	}
	outRules := i.BaseFormFieldConcrete.GenerateImplicitRules()

	switch i.TypeStr {
	case config.NumberInputType.String():
		// The browser counts steps from min when the input renders one.
		base := 0.0
		if i.HasMinValue() {
			base = i.MinValueFlt
		}
		between := rules.NumberBetween(i.MinValueFlt, i.MaxValueFlt)
		if i.TakesWholeNumbers() {
			outRules = append(outRules, rules.Integer(), ofWholeNumbers(between))
			if i.NumericStepFlt > 0 {
				outRules = append(outRules, ofWholeNumbers(rules.StepFrom(base, i.NumericStepFlt)))
			}
			break
		}
		outRules = append(outRules, rules.Numeric(), between)
		if i.NumericStepFlt > 0 {
			outRules = append(outRules, rules.StepFrom(base, i.NumericStepFlt))

			// Its steps carry the minimum's decimals as well as the step's.
			precision := max(rules.GetDecimalPlaces(i.NumericStepFlt), rules.GetDecimalPlaces(base))
			outRules = append(outRules, rules.Decimals(precision))
		}
	default:
		// A length of 0 is no limit.
		switch {
		case i.MinLengthInt > 0 && i.MaxLengthInt > 0:
			outRules = append(outRules, rules.LengthBetween(i.MinLengthInt, i.MaxLengthInt))
		case i.MaxLengthInt > 0:
			outRules = append(outRules, rules.MaxLength(i.MaxLengthInt))
		case i.MinLengthInt > 0:
			outRules = append(outRules, rules.MinLength(i.MinLengthInt))
		}
		if i.TypeStr == config.URLInputType.String() {
			// The browser's url type accepts javascript: and data: URLs.
			outRules = append(outRules, rules.URL())
		}
		if i.TypeStr == config.EmailInputType.String() {
			outRules = append(outRules, rules.Email())
		}
	}
	if i.PatternRule != nil {
		outRules = append(outRules, i.PatternRule)
	}

	return outRules
}

// ofWholeNumbers runs rule on whole numbers only. Any other text in a field of
// them is told "Must be an integer", which says all there is to correct.
func ofWholeNumbers(rule *rules.Rule) *rules.Rule {
	integer := rules.Integer()
	return &rules.Rule{ValidationCallback: func(ctx ctxrules.ICtxRule, value []string) error {
		if integer.Validate(ctx, value) != nil {
			return nil
		}
		return rule.Validate(ctx, value)
	}}
}

func (i *InputConcrete) Component() templ.Component {
	if i.HiddenBool {
		return templ.NopComponent
	}
	return registry.MustResolveTypedView(viewname.FormInput, i)
}

// GENERATED METHODS - DO NOT EDIT MANUALLY
// Generated by: go run internal/cmd/genbuilders/main.go
// To regenerate: go generate ./...

// Label allows you to set a custom label for your field.
func (c *InputConcrete) Label(label string) *InputConcrete {
	c.LabelStr = label
	return c
}

// Tooltip is a method to set the tooltip for a particular field
func (c *InputConcrete) Tooltip(tip string) *InputConcrete {
	c.TooltipStr = tip
	return c
}

// Description is a method to set the description for a particular field
func (c *InputConcrete) Description(description string) *InputConcrete {
	c.DescriptionStr = description
	return c
}

// Required marks this field as required and fails if no non-blank value is submitted.
// Also shows a red asterisk indicator on the field label.
func (c *InputConcrete) Required(on ...bool) *InputConcrete {
	c.RequiredBool = len(on) == 0 || on[0]
	return c
}

// HideRequired hides the required indicator without changing validation.
func (c *InputConcrete) HideRequired(on ...bool) *InputConcrete {
	c.HideRequiredBool = len(on) == 0 || on[0]
	return c
}

// Disabled allows you to disable your field. Disabled fields still travel with
// the form state during HTMX requests, but they skip validation and are not
// dehydrated into the model.
func (c *InputConcrete) Disabled(on ...bool) *InputConcrete {
	c.DisabledBool = len(on) == 0 || on[0]
	return c
}

// ReadOnly keeps the field in the form state while preventing normal browser
// edits. Readonly fields skip validation and only update the model when
// Dehydrated is also enabled.
func (c *InputConcrete) ReadOnly(on ...bool) *InputConcrete {
	c.ReadOnlyBool = len(on) == 0 || on[0]
	return c
}

// Dehydrated allows a readonly field to write its current form-state value
// back into the model. Its rules still run while it is read-only, since that
// value is saved.
func (c *InputConcrete) Dehydrated(on ...bool) *InputConcrete {
	c.DehydratedBool = len(on) == 0 || on[0]
	return c
}

// DefaultValue allows you to set a default value for your field.
func (c *InputConcrete) DefaultValue(value string) *InputConcrete {
	c.DefaultValueArr = []string{value}
	return c
}

// Live make changes to this field trigger a server request to run your field's validation and AfterStateUpdated functions.
func (c *InputConcrete) Live(on ...bool) *InputConcrete {
	c.LiveBool = len(on) == 0 || on[0]
	return c
}

// Debounce waits d after the last change before a Live field sends it.
func (c *InputConcrete) Debounce(d time.Duration) *InputConcrete {
	c.DebounceMsInt = uint(max(tools.Milliseconds(d), 0))
	return c
}

// ColumnSpan allows you to provide a map of column spans for different screen sizes. This is based on tailwind breakpoints.
// Example: ColumnSpan(map[string]int{"xs": 2, "sm": 4, "md": 6 "lg": 8, "xl": 10})
func (c *InputConcrete) ColumnSpan(spans any) *InputConcrete {
	c.BaseFieldConcrete.ColumnSpan(spans)
	return c
}

// ColumnSpanFixed allows you to set a fixed column span for your field independent of the screen size.
func (c *InputConcrete) ColumnSpanFixed(spans int) *InputConcrete {
	c.ColumnSpanMap = map[string]int{"xs": spans}
	return c
}

// ColumnSpanFull will set this field's column span to the maximum allowed by the surrounding grid / form.
func (c *InputConcrete) ColumnSpanFull(on ...bool) *InputConcrete {
	if len(on) > 0 && !on[0] {
		c.ColumnSpanMap = nil
		return c
	}
	c.ColumnSpanMap = map[string]int{}
	return c
}

// Attributes allows you to provide custom attributes applied inline to your field's element.
func (c *InputConcrete) Attributes(attributes templ.Attributes) *InputConcrete {
	c.AttributesMap = attributes
	return c
}

// Inline will make your label sit inline with the field input instead of above it.
func (c *InputConcrete) Inline(on ...bool) *InputConcrete {
	c.InlineBool = len(on) == 0 || on[0]
	return c
}

// Hidden hides the field from the form. When enabled, no content will be rendered for this field. See Visible for the inverse.
func (c *InputConcrete) Hidden(on ...bool) *InputConcrete {
	c.HiddenBool = len(on) == 0 || on[0]
	return c
}

// Visible makes the field visible. By default, all fields are visible. See Hidden for the inverse.
func (c *InputConcrete) Visible(on ...bool) *InputConcrete {
	c.HiddenBool = len(on) > 0 && !on[0]
	return c
}

// NoImplicitRules disables any automatically-applied validation rules for this field.
func (c *InputConcrete) NoImplicitRules(on ...bool) *InputConcrete {
	c.ImplicitRulesBool = len(on) > 0 && !on[0]
	return c
}

// END GENERATED METHODS
