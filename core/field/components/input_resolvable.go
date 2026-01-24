package components

import (
	"time"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/blocks/field/constants"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	"github.com/iridiumgo/iridium/core/field/fieldUtil"
	"github.com/iridiumgo/iridium/view/icon"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components/config"
	"github.com/iridiumgo/iridium/core/rules"
	"github.com/iridiumgo/iridium/core/util"
)

type InputResolvable[T core.Model] struct {
	*field.BaseFormFieldResolvable[T]
	TypeStr          util.Resolvable[*ctxPage.Field[T], string]
	ModeStr          util.Resolvable[*ctxPage.Field[T], string]
	NumericStepFlt   util.Resolvable[*ctxPage.Field[T], float64]
	AutoCompleteBool util.Resolvable[*ctxPage.Field[T], bool]
	TextStr          util.Resolvable[*ctxPage.Field[T], string]
	DescriptionStr   util.Resolvable[*ctxPage.Field[T], string]
	PostfixIconObj   util.Resolvable[*ctxPage.Field[T], *icon.Icon]
	PrefixIconObj    util.Resolvable[*ctxPage.Field[T], *icon.Icon]
	MaxValueFlt      util.Resolvable[*ctxPage.Field[T], float64]
	MinValueFlt      util.Resolvable[*ctxPage.Field[T], float64]
	MinLengthInt     util.Resolvable[*ctxPage.Field[T], int]
	MaxLengthInt     util.Resolvable[*ctxPage.Field[T], int]
	PlaceholderStr   util.Resolvable[*ctxPage.Field[T], string]
}

func NewInputResolvable[T core.Model](name string) *InputResolvable[T] {
	return &InputResolvable[T]{
		BaseFormFieldResolvable: field.NewBaseFormFieldResolvable[T](name),
		NumericStepFlt:          util.Resolvable[*ctxPage.Field[T], float64]{StaticValue: constants.TextNumericStep, IsStatic: true},
		TypeStr:                 util.Resolvable[*ctxPage.Field[T], string]{StaticValue: constants.TextType, IsStatic: true},
		ModeStr:                 util.Resolvable[*ctxPage.Field[T], string]{StaticValue: config.NoneInputMode.String(), IsStatic: true},
		MaxLengthInt:            util.Resolvable[*ctxPage.Field[T], int]{StaticValue: constants.TextMaxLength, IsStatic: true},
		MinLengthInt:            util.Resolvable[*ctxPage.Field[T], int]{StaticValue: constants.TextMinLength, IsStatic: true},
		MaxValueFlt:             util.Resolvable[*ctxPage.Field[T], float64]{StaticValue: constants.TextMaxValue, IsStatic: true},
		MinValueFlt:             util.Resolvable[*ctxPage.Field[T], float64]{StaticValue: constants.TextMinValue, IsStatic: true},
	}
}

// PostfixIcon accepts a *icon.Icon to be rendered before the text within a text input.
func (ir *InputResolvable[T]) PostfixIcon(icon *icon.Icon) *InputResolvable[T] {
	util.SetFieldValue(&ir.PostfixIconObj, icon)
	return ir
}

// PostfixIconFn is a callback alias for PostfixIcon
func (ir *InputResolvable[T]) PostfixIconFn(icon func(ctx *ctxPage.Field[T]) string) *InputResolvable[T] {
	util.SetFieldValue(&ir.PostfixIconObj, icon)
	return ir
}

// PrefixIcon accepts a *icon.Icon to be rendered after the text within a text input.
func (ir *InputResolvable[T]) PrefixIcon(icon *icon.Icon) *InputResolvable[T] {
	util.SetFieldValue(&ir.PrefixIconObj, icon)
	return ir
}

// PrefixIconFn is a callback alias for PrefixIcon
func (ir *InputResolvable[T]) PrefixIconFn(icon func(ctx *ctxPage.Field[T]) string) *InputResolvable[T] {
	util.SetFieldValue(&ir.PrefixIconObj, icon)
	return ir
}

// Email sets the html input type to 'email'
func (ir *InputResolvable[T]) Email() *InputResolvable[T] {
	util.SetFieldValue(&ir.TypeStr, config.EmailInputType.String())
	if ir.ImplicitRulesBool {
		ir.AddRule(rules.Email())
	}
	return ir
}

// Password sets the html input type to 'password'. It also adds an eye icon that allows the password to be revealed by users.
func (ir *InputResolvable[T]) Password() *InputResolvable[T] {
	util.SetFieldValue(&ir.TypeStr, config.PasswordInputType.String())
	return ir
}

// Text set the html input type to 'text'. This is the default input type.
func (ir *InputResolvable[T]) Text() *InputResolvable[T] {
	util.SetFieldValue(&ir.TypeStr, config.TextInputType.String())
	return ir
}

// Number sets the html input type to 'number'.
func (ir *InputResolvable[T]) Number() *InputResolvable[T] {
	util.SetFieldValue(&ir.TypeStr, config.NumberInputType.String())
	if ir.ImplicitRulesBool {
		ir.AddRule(rules.Numeric())
	}
	return ir
}

// NumericStep sets the step attribute on numeric type inputs. You should apply Number when in use as well.
func (ir *InputResolvable[T]) NumericStep(step float64) *InputResolvable[T] {
	util.SetFieldValue(&ir.NumericStepFlt, step)
	return ir
}

// NumbericStepFn is a callback alias for NumericStep
func (ir *InputResolvable[T]) NumericStepFn(step func(ctx *ctxPage.Field[T]) int) *InputResolvable[T] {
	util.SetFieldValue(&ir.NumericStepFlt, step)
	return ir
}

// AutoComplete includes the html 'autocomplete' attribute to the input element.
func (ir *InputResolvable[T]) AutoComplete() *InputResolvable[T] {
	util.SetFieldValue(&ir.AutoCompleteBool, true)
	return ir
}

// AutoCompleteFn is a callback alias for AutoComplete
func (ir *InputResolvable[T]) AutoCompleteFn(value func(ctx *ctxPage.Field[T]) bool) *InputResolvable[T] {
	util.SetFieldValue(&ir.AutoCompleteBool, value)
	return ir
}

// Telephone sets the html input type to 'tel'
func (ir *InputResolvable[T]) Telephone() *InputResolvable[T] {
	util.SetFieldValue(&ir.TypeStr, config.TelephoneInputType.String())
	return ir
}

// URL sets the html input type to 'url'
func (ir *InputResolvable[T]) URL() *InputResolvable[T] {
	util.SetFieldValue(&ir.TypeStr, config.URLInputType.String())
	return ir
}

// TypeFn is a callback that allows you to programtically set the html input's type. It accepts any string, but it should match a valid type option for your input.
// This method overides any of the preset type methods like Email(), Password(), Text(), Number(), Telephone(), and URL().
func (ir *InputResolvable[T]) TypeFn(fn func(ctx *ctxPage.Field[T]) string) *InputResolvable[T] {
	util.SetFieldValue(&ir.TypeStr, fn)
	return ir
}

// ModeNone sets the html input type's mode to 'none'
func (ir *InputResolvable[T]) ModeNone() *InputResolvable[T] {
	util.SetFieldValue(&ir.ModeStr, config.NoneInputMode.String())
	return ir
}

// ModeText sets the html input type's mode to 'text'
func (ir *InputResolvable[T]) ModeText() *InputResolvable[T] {
	util.SetFieldValue(&ir.ModeStr, config.TextInputMode.String())
	return ir
}

// ModeDecimal sets the html input type's mode to 'decimal'
func (ir *InputResolvable[T]) ModeDecimal() *InputResolvable[T] {
	util.SetFieldValue(&ir.ModeStr, config.DecimalInputMode.String())
	return ir
}

// ModeNumeric sets the html input type's mode to 'numeric'
func (ir *InputResolvable[T]) ModeNumeric() *InputResolvable[T] {
	util.SetFieldValue(&ir.ModeStr, config.NumericInputMode.String())
	return ir
}

// ModeTelephone sets the html input type's mode to 'tel'
func (ir *InputResolvable[T]) ModeTelephone() *InputResolvable[T] {
	util.SetFieldValue(&ir.ModeStr, config.TelephoneInputMode.String())
	return ir
}

// ModeSearch sets the html input type's mode to 'search'
func (ir *InputResolvable[T]) ModeSearch() *InputResolvable[T] {
	util.SetFieldValue(&ir.ModeStr, config.SearchInputMode.String())
	return ir
}

// ModeEmail sets the html input type's mode to 'email'
func (ir *InputResolvable[T]) ModeEmail() *InputResolvable[T] {
	util.SetFieldValue(&ir.ModeStr, config.EmailInputMode.String())
	return ir
}

// ModeURL sets the html input type's mode to 'url'
func (ir *InputResolvable[T]) ModeURL() *InputResolvable[T] {
	util.SetFieldValue(&ir.ModeStr, config.URLInputMode.String())
	return ir
}

// ModeFn is a callback that allows the developer to set any string value as the mode attribute for their input.
func (ir *InputResolvable[T]) ModeFn(fn func(ctx *ctxPage.Field[T]) string) *InputResolvable[T] {
	util.SetFieldValue(&ir.ModeStr, fn)
	return ir
}

func (ir *InputResolvable[T]) MaxValue(val float64) *InputResolvable[T] {
	util.SetFieldValue(&ir.MaxValueFlt, val)
	return ir
}

func (ir *InputResolvable[T]) MaxValueFn(val func(ctx *ctxPage.Field[T]) float64) *InputResolvable[T] {
	util.SetFieldValue(&ir.MaxValueFlt, val)
	return ir
}

func (ir *InputResolvable[T]) MinValue(val float64) *InputResolvable[T] {
	util.SetFieldValue(&ir.MinValueFlt, val)
	return ir
}

func (ir *InputResolvable[T]) MinValueFn(val func(ctx *ctxPage.Field[T]) float64) *InputResolvable[T] {
	util.SetFieldValue(&ir.MinValueFlt, val)
	return ir
}

func (ir *InputResolvable[T]) Length(length int) *InputResolvable[T] {
	util.SetFieldValue(&ir.MaxLengthInt, length)
	util.SetFieldValue(&ir.MinLengthInt, length)
	return ir
}

func (ir *InputResolvable[T]) LengthFn(length func(ctx *ctxPage.Field[T]) int) *InputResolvable[T] {
	util.SetFieldValue(&ir.MaxLengthInt, length)
	util.SetFieldValue(&ir.MinLengthInt, length)
	return ir
}

func (ir *InputResolvable[T]) MinLength(length int) *InputResolvable[T] {
	util.SetFieldValue(&ir.MinLengthInt, length)
	return ir
}

func (ir *InputResolvable[T]) MinLengthFn(length func(ctx *ctxPage.Field[T]) int) *InputResolvable[T] {
	util.SetFieldValue(&ir.MinLengthInt, length)
	return ir
}

func (ir *InputResolvable[T]) MaxLength(length int) *InputResolvable[T] {
	util.SetFieldValue(&ir.MaxLengthInt, length)
	return ir
}

func (ir *InputResolvable[T]) MaxLengthFn(length func(ctx *ctxPage.Field[T]) int) *InputResolvable[T] {
	util.SetFieldValue(&ir.MaxLengthInt, length)
	return ir
}

func (ir *InputResolvable[T]) Placeholder(placeholder string) *InputResolvable[T] {
	util.SetFieldValue(&ir.PlaceholderStr, placeholder)
	return ir
}

func (ir *InputResolvable[T]) PlaceholderFn(placeholder func(ctx *ctxPage.Field[T]) string) *InputResolvable[T] {
	util.SetFieldValue(&ir.PlaceholderStr, placeholder)
	return ir
}

func (ir *InputResolvable[T]) Resolve(ctx *ctxPage.Field[T]) field.IFormField {
	return bootstrap.MustResolveConcreteWithContext[*InputResolvable[T], *InputConcrete, *ctxPage.Field[T]](
		ctx, resolvers.InputResolver, ir,
	)
}

func (ir *InputResolvable[T]) Copy() field.IFormFieldResolvable[T] {
	return &InputResolvable[T]{
		BaseFormFieldResolvable: ir.BaseFormFieldResolvable.Copy(),
		TextStr:                 ir.TextStr,
		DescriptionStr:          ir.DescriptionStr,
		PostfixIconObj:          ir.PostfixIconObj,
		PrefixIconObj:           ir.PrefixIconObj,
		TypeStr:                 ir.TypeStr,
		ModeStr:                 ir.ModeStr,
		NumericStepFlt:          ir.NumericStepFlt,
		AutoCompleteBool:        ir.AutoCompleteBool,
		MaxValueFlt:             ir.MaxValueFlt,
		MinValueFlt:             ir.MinValueFlt,
		MaxLengthInt:            ir.MaxLengthInt,
		MinLengthInt:            ir.MinLengthInt,
		PlaceholderStr:          ir.PlaceholderStr,
	}
}

// GENERATED METHODS - DO NOT EDIT MANUALLY
// Generated by: go run tools/generate_builders/main.go
// To regenerate: go generate ./...

// Live make changes to this field trigger a server request to run your field's validation and AfterStateUpdated functions.
func (r *InputResolvable[T]) Live() *InputResolvable[T] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, true)
	return r
}

// LiveFn is a callback wrapper for Live
func (r *InputResolvable[T]) LiveFn(value func(ctx *ctxPage.Field[T]) bool) *InputResolvable[T] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, value)
	return r
}

// DebounceMs will apply a millisecond debounce rate to your field to prevent excessive server requests.
func (r *InputResolvable[T]) DebounceMs(debounce uint) *InputResolvable[T] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.DebounceMsInt, debounce)
	return r
}

// DebounceMsFn is a callback wrapper for DebounceMs
func (r *InputResolvable[T]) DebounceMsFn(debounce func(ctx *ctxPage.Field[T]) uint) *InputResolvable[T] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.DebounceMsInt, debounce)
	return r
}

// Label allows you to set a custom label for your field.
func (r *InputResolvable[T]) Label(label string) *InputResolvable[T] {
	util.SetFieldValue(&r.LabelStr, label)
	return r
}

// LabelFn is a callback wrapper for Label
func (r *InputResolvable[T]) LabelFn(label func(ctx *ctxPage.Field[T]) string) *InputResolvable[T] {
	util.SetFieldValue(&r.LabelStr, label)
	return r
}

// DefaultValue allows you to set a default value for your field.
func (r *InputResolvable[T]) DefaultValue(value string) *InputResolvable[T] {
	util.SetFieldValue(&r.DefaultValueArr, []string{value})
	return r
}

// DefaultValueFn is a callback wrapper for DefaultValue
func (r *InputResolvable[T]) DefaultValueFn(value func(ctx *ctxPage.Field[T]) string) *InputResolvable[T] {
	util.SetFieldValue(&r.DefaultValueArr, func(ctx *ctxPage.Field[T]) []string {
		return []string{value(ctx)}
	})
	return r
}

// DefaultArrValue allows you to set a default value for your field. This is for multi-value fields like checkboxes and selects.
func (r *InputResolvable[T]) DefaultArrValue(value []string) *InputResolvable[T] {
	util.SetFieldValue(&r.DefaultValueArr, value)
	return r
}

// DefaultArrValueFn is a callback wrapper for DefaultArrValue
func (r *InputResolvable[T]) DefaultArrValueFn(value func(ctx *ctxPage.Field[T]) []string) *InputResolvable[T] {
	util.SetFieldValue(&r.DefaultValueArr, value)
	return r
}

// Disabled allows you to disable your field. When a field is disabled, users can not interact with it and it will not be submitted with the form.
// If you want to disable users from interacting with a field but still include it as part of the form submission, use the ReadOnly method instead.
func (r *InputResolvable[T]) Disabled() *InputResolvable[T] {
	util.SetFieldValue(&r.DisabledBool, true)
	return r
}

// DisabledFn is a callback wrapper for Disabled
func (r *InputResolvable[T]) DisabledFn(value func(ctx *ctxPage.Field[T]) bool) *InputResolvable[T] {
	util.SetFieldValue(&r.DisabledBool, value)
	return r
}

// ReadOnly allows you to make your field read only. When a field is read only, users can not interact with it but it will be submitted with the form.
// If you want to disable a field and not include it apart of the form submission, use the Disabled method instead.
func (r *InputResolvable[T]) ReadOnly() *InputResolvable[T] {
	util.SetFieldValue(&r.ReadOnlyBool, true)
	return r
}

// ReadOnlyFn is a callback wrapper for ReadOnly
func (r *InputResolvable[T]) ReadOnlyFn(value func(ctx *ctxPage.Field[T]) bool) *InputResolvable[T] {
	util.SetFieldValue(&r.ReadOnlyBool, value)
	return r
}

// ColumnSpanFixed allows you to set a fixed column span for your field independent of the screen size.
func (r *InputResolvable[T]) ColumnSpanFixed(spans int) *InputResolvable[T] {
	util.SetFieldValue(&r.ColumnSpanMap, map[string]int{"xs": spans})
	return r
}

// ColumnSpanFixedFn is a callback wrapper for ColumnSpanFixed
func (i *InputResolvable[T]) ColumnSpanFixedFn(spans func(ctx *ctxPage.Field[T]) int) *InputResolvable[T] {
	util.SetFieldValue(&i.ColumnSpanMap, func(ctx *ctxPage.Field[T]) map[string]int {
		return map[string]int{"xs": spans(ctx)}
	})
	return i
}

// ColumnSpan allows you to provide a map of column spans for different screen sizes. This is based on tailwind breakpoints.
// Example: ColumnSpan(map[string]int{"xs": 2, "sm": 4, "md": 6 "lg": 8, "xl": 10})
func (r *InputResolvable[T]) ColumnSpan(spans map[string]int) *InputResolvable[T] {
	util.SetFieldValue(&r.ColumnSpanMap, spans)
	return r
}

// ColumnSpanFn is a callback wrapper for ColumnSpan
func (r *InputResolvable[T]) ColumnSpanFn(spans func(ctx *ctxPage.Field[T]) map[string]int) *InputResolvable[T] {
	util.SetFieldValue(&r.ColumnSpanMap, spans)
	return r
}

// ColumnSpanFull will set this field's column span to the maximum allowed by the surrounding grid / form.
func (r *InputResolvable[T]) ColumnSpanFull() *InputResolvable[T] {
	util.SetFieldValue(&r.ColumnSpanMap, map[string]int{})
	return r
}

// Attributes allows you to provide custom attributes applied inline to your field's <input/> element.
func (r *InputResolvable[T]) Attributes(attributes templ.Attributes) *InputResolvable[T] {
	util.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

// AttributesFn is a callback wrapper for Attributes
func (r *InputResolvable[T]) AttributesFn(attributes func(ctx *ctxPage.Field[T]) templ.Attributes) *InputResolvable[T] {
	util.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

// MutateStateBeforeValidate is a convenience wrapper for MutateStateBeforeFillArr for using with single value fields like text inputs or switches.
func (r *InputResolvable[T]) MutateStateBeforeFill(fn func(state string, ctx *ctxPage.Field[T]) (string, error)) *InputResolvable[T] {
	r.MutateStateBeforeFillFn = fieldUtil.LiftFirstString(fn)
	return r
}

// MutateStateBeforeFillArr is a callback that allows you to change your fields value before it is filled from the current request.
func (r *InputResolvable[T]) MutateStateBeforeFillArr(fn func(state []string, ctx *ctxPage.Field[T]) ([]string, error)) *InputResolvable[T] {
	r.MutateStateBeforeFillFn = fn
	return r
}

// MutateStateBeforeValidate is a convenience wrapper for MutateStateBeforeValidateArr for using with single value fields like text inputs or switches.
func (r *InputResolvable[T]) MutateStateBeforeValidate(fn func(state string, ctx *ctxPage.Field[T]) (string, error)) *InputResolvable[T] {
	r.MutateStateBeforeValidateFn = fieldUtil.LiftFirstString(fn)
	return r
}

// MutateStateBeforeValidateArr is a callback that allows you to change your fields value before it is validated.
func (r *InputResolvable[T]) MutateStateBeforeValidateArr(fn func(state []string, ctx *ctxPage.Field[T]) ([]string, error)) *InputResolvable[T] {
	r.MutateStateBeforeValidateFn = fn
	return r
}

// AfterStateUpdated is a convenience wrapper for AfterStateUpdatedArr for using with single value fields like text inputs or switches.
func (r *InputResolvable[T]) AfterStateUpdated(fn func(state string, ctx *ctxPage.Field[T]) (string, error)) *InputResolvable[T] {
	r.AfterStateUpdatedFn = fieldUtil.LiftFirstString(fn)
	return r
}

// AfterStateUpdatedArr is a callback that runs after the field's state has been updated. This will run directly if a user
// changes the field value if you applied the Live callback. Updating another field's value using the field context's ctx.Set() or
// ctx.SetArr() methods will run the updated fields AfterStateUpdated callback. This can chain infinitely (please be cautious).
func (r *InputResolvable[T]) AfterStateUpdatedArr(fn func(state []string, ctx *ctxPage.Field[T]) ([]string, error)) *InputResolvable[T] {
	r.AfterStateUpdatedFn = fn
	return r
}

// Inline will make your label sit inline with the field input instead of above it.
func (ir *InputResolvable[T]) Inline() *InputResolvable[T] {
	util.SetFieldValue(&ir.InlineBool, true)
	return ir
}

// InlineFn is a callback wrapper for Inline
func (ir *InputResolvable[T]) InlineFn(value func(ctx *ctxPage.Field[T]) bool) *InputResolvable[T] {
	util.SetFieldValue(&ir.InlineBool, value)
	return ir
}

// Hidden hides the field from the form. When enabled, no content will be rendered for this field.
func (ir *InputResolvable[T]) Hidden() *InputResolvable[T] {
	util.SetFieldValue(&ir.HiddenBool, true)
	return ir
}

// HiddenFn is a callback wrapper for Hidden
func (ir *InputResolvable[T]) HiddenFn(value func(ctx *ctxPage.Field[T]) bool) *InputResolvable[T] {
	util.SetFieldValue(&ir.HiddenBool, value)
	return ir
}

// Rules //
// Rules allows you to provide a list of validation rules to run on your field.
func (r *InputResolvable[T]) Rules(fns ...*rules.Rule) *InputResolvable[T] {
	r.ValidationRulesArr = fns
	return r
}

func (ir *InputResolvable[T]) CustomRules(rs ...rules.CustomValidationCallback[T]) *InputResolvable[T] {
	var customRules []*rules.CustomRule[T]
	for _, r := range rs {
		customRules = append(customRules, rules.Custom[T](r))
	}
	ir.CustomValidationRulesArr = customRules
	return ir
}
func (ir *InputResolvable[T]) CustomArrRules(rs ...rules.CustomArrValidationCallback[T]) *InputResolvable[T] {
	var customRules []*rules.CustomRule[T]
	for _, r := range rs {
		customRules = append(customRules, rules.CustomArr[T](r))
	}
	ir.CustomValidationRulesArr = customRules
	return ir
}

// Required is an alias for the Required Rule (RuleRequired). This will make your field required and mark it with a red asterisk.
func (r *InputResolvable[T]) Required() *InputResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Required())
	return r
}

func (r *InputResolvable[T]) RequiredIf(field, equals string) *InputResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.RequiredIf(field, equals))
	return r
}

func (r *InputResolvable[T]) RequiredWith(fields ...string) *InputResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.RequiredWith(fields))
	return r
}

func (r *InputResolvable[T]) Filled() *InputResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Filled())
	return r
}

func (r *InputResolvable[T]) Prohibited() *InputResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Prohibited())
	return r
}

func (r *InputResolvable[T]) Prohibits(other string) *InputResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Prohibits(other))
	return r
}

func (ir *InputResolvable[T]) ArrayContains(needle string) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayContains(needle))
	return ir
}
func (ir *InputResolvable[T]) ArrayDoesntContain(needle string) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayDoesntContain(needle))
	return ir
}
func (ir *InputResolvable[T]) ArrayDistinct() *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayDistinct())
	return ir
}
func (ir *InputResolvable[T]) ArrayMinCount(min int) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayMinCount(min))
	return ir
}
func (ir *InputResolvable[T]) ArrayMaxCount(max int) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayMaxCount(max))
	return ir
}
func (ir *InputResolvable[T]) ArrayCountBetween(min, max int) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayCountBetween(min, max))
	return ir
}

func (ir *InputResolvable[T]) Accepted() *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Accepted())
	return ir
}
func (ir *InputResolvable[T]) AcceptedIf(field string, equals string) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.AcceptedIf(field, equals))
	return ir
}
func (ir *InputResolvable[T]) Boolean() *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Boolean())
	return ir
}
func (ir *InputResolvable[T]) Declined() *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Declined())
	return ir
}
func (ir *InputResolvable[T]) DeclinedIf(field string, equals string) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DeclinedIf(field, equals))
	return ir
}

func (ir *InputResolvable[T]) DateAfter(min time.Time) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DateAfter(min))
	return ir
}
func (ir *InputResolvable[T]) DateAfterOrEqual(min time.Time) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DateAfterOrEqual(min))
	return ir
}
func (ir *InputResolvable[T]) DateBefore(max time.Time) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DateBefore(max))
	return ir
}
func (ir *InputResolvable[T]) DateBeforeOrEqual(max time.Time) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DateBeforeOrEqual(max))
	return ir
}
func (ir *InputResolvable[T]) DateEquals(exact time.Time) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DateEquals(exact))
	return ir
}

func (ir *InputResolvable[T]) Numeric() *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Numeric())
	return ir
}
func (ir *InputResolvable[T]) Decimals(maxPlaces int) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Decimals(maxPlaces))
	return ir
}
func (ir *InputResolvable[T]) Integer() *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Integer())
	return ir
}
func (ir *InputResolvable[T]) NumberBetween(min, max float64) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NumberBetween(min, max))
	return ir
}
func (ir *InputResolvable[T]) Digits(length int) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Digits(length))
	return ir
}
func (ir *InputResolvable[T]) EqualsInteger(target int64) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.EqualsInteger(target))
	return ir
}
func (ir *InputResolvable[T]) Equals(target float64, epsilon ...float64) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Equals(target, epsilon...))
	return ir
}
func (ir *InputResolvable[T]) GreaterThan(target float64) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.GreaterThan(target))
	return ir
}
func (ir *InputResolvable[T]) GreaterThanOrEqual(target float64, epsilon ...float64) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.GreaterThanOrEqual(target, epsilon...))
	return ir
}
func (ir *InputResolvable[T]) LessThan(target float64) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LessThan(target))
	return ir
}
func (ir *InputResolvable[T]) LessThanOrEqual(target float64, epsilon ...float64) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LessThanOrEqual(target, epsilon...))
	return ir
}

func (ir *InputResolvable[T]) Alpha() *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Alpha())
	return ir
}
func (ir *InputResolvable[T]) AlphaNumeric() *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.AlphaNumeric())
	return ir
}
func (ir *InputResolvable[T]) AlphaDash() *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.AlphaDash())
	return ir
}
func (ir *InputResolvable[T]) Ascii() *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Ascii())
	return ir
}
func (ir *InputResolvable[T]) DoesntEndWith(suffixes ...string) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DoesntEndWith(suffixes...))
	return ir
}
func (ir *InputResolvable[T]) EndsWith(suffixes ...string) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.EndsWith(suffixes...))
	return ir
}
func (ir *InputResolvable[T]) Lowercase() *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Lowercase())
	return ir
}
func (ir *InputResolvable[T]) Uppercase() *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Uppercase())
	return ir
}
func (ir *InputResolvable[T]) Same(other string) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Same(other))
	return ir
}
func (ir *InputResolvable[T]) StartsWith(prefixes ...string) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.StartsWith(prefixes...))
	return ir
}
func (ir *InputResolvable[T]) In(allowed ...string) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.In(allowed))
	return ir
}
func (ir *InputResolvable[T]) IPAddress() *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.IPAddress())
	return ir
}
func (ir *InputResolvable[T]) Json() *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Json())
	return ir
}

func (ir *InputResolvable[T]) NoImplicitRules() *InputResolvable[T] {
	ir.ImplicitRulesBool = false
	return ir
}

// END GENERATED METHODS
