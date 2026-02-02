package components

import (
	"time"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/blocks/field/constants"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	"github.com/iridiumgo/iridium/core/field/fieldUtil"
	"github.com/iridiumgo/iridium/core/types"
	"github.com/iridiumgo/iridium/view/icon"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components/config"
	"github.com/iridiumgo/iridium/core/rules"
	"github.com/iridiumgo/iridium/core/util"
)

type InputResolvable[T core.Model, Val types.Value] struct {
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

func NewInputResolvable[T core.Model](name string) *InputResolvable[T, string] {
	return &InputResolvable[T, string]{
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
func (ir *InputResolvable[T, Val]) PostfixIcon(icon *icon.Icon) *InputResolvable[T, Val] {
	util.SetFieldValue(&ir.PostfixIconObj, icon)
	return ir
}

// PostfixIconFn is a callback alias for PostfixIcon
func (ir *InputResolvable[T, Val]) PostfixIconFn(icon func(ctx *ctxPage.Field[T]) string) *InputResolvable[T, Val] {
	util.SetFieldValue(&ir.PostfixIconObj, icon)
	return ir
}

// PrefixIcon accepts a *icon.Icon to be rendered after the text within a text input.
func (ir *InputResolvable[T, Val]) PrefixIcon(icon *icon.Icon) *InputResolvable[T, Val] {
	util.SetFieldValue(&ir.PrefixIconObj, icon)
	return ir
}

// PrefixIconFn is a callback alias for PrefixIcon
func (ir *InputResolvable[T, Val]) PrefixIconFn(icon func(ctx *ctxPage.Field[T]) string) *InputResolvable[T, Val] {
	util.SetFieldValue(&ir.PrefixIconObj, icon)
	return ir
}

// Email sets the html input type to 'email'
func (ir *InputResolvable[T, Val]) Email() *InputResolvable[T, Val] {
	util.SetFieldValue(&ir.TypeStr, config.EmailInputType.String())
	if ir.ImplicitRulesBool {
		ir.AddRule(rules.Email())
	}
	return ir
}

// Password sets the html input type to 'password'. It also adds an eye icon that allows the password to be revealed by users.
func (ir *InputResolvable[T, Val]) Password() *InputResolvable[T, Val] {
	util.SetFieldValue(&ir.TypeStr, config.PasswordInputType.String())
	return ir
}

// Text set the html input type to 'text'. This is the default input type.
func (ir *InputResolvable[T, Val]) Text() *InputResolvable[T, Val] {
	util.SetFieldValue(&ir.TypeStr, config.TextInputType.String())
	return ir
}

// Number sets the html input type to 'number'.
func (ir *InputResolvable[T, Val]) Number() *InputResolvable[T, int] {
	util.SetFieldValue(&ir.TypeStr, config.NumberInputType.String())
	if ir.ImplicitRulesBool {
		ir.AddRule(rules.Numeric())
	}
	return cloneInputResolvable[T, Val, int](ir)
}

func (ir *InputResolvable[T, Val]) Integer() *InputResolvable[T, int] {
	util.SetFieldValue(&ir.TypeStr, config.NumberInputType.String())
	if ir.ImplicitRulesBool {
		ir.AddRule(rules.Numeric(), rules.Integer())
	}
	return cloneInputResolvable[T, Val, int](ir)
}

func (ir *InputResolvable[T, Val]) Float() *InputResolvable[T, float32] {
	util.SetFieldValue(&ir.TypeStr, config.NumberInputType.String())
	if ir.ImplicitRulesBool {
		ir.AddRule(rules.Numeric(), rules.Integer())
	}
	return cloneInputResolvable[T, Val, float32](ir)
}

// NumericStep sets the step attribute on numeric type inputs. You should apply Number when in use as well.
func (ir *InputResolvable[T, Val]) NumericStep(step float64) *InputResolvable[T, Val] {
	util.SetFieldValue(&ir.NumericStepFlt, step)
	return ir
}

// NumbericStepFn is a callback alias for NumericStep
func (ir *InputResolvable[T, Val]) NumericStepFn(step func(ctx *ctxPage.Field[T]) int) *InputResolvable[T, Val] {
	util.SetFieldValue(&ir.NumericStepFlt, step)
	return ir
}

// AutoComplete includes the html 'autocomplete' attribute to the input element.
func (ir *InputResolvable[T, Val]) AutoComplete() *InputResolvable[T, Val] {
	util.SetFieldValue(&ir.AutoCompleteBool, true)
	return ir
}

// AutoCompleteFn is a callback alias for AutoComplete
func (ir *InputResolvable[T, Val]) AutoCompleteFn(value func(ctx *ctxPage.Field[T]) bool) *InputResolvable[T, Val] {
	util.SetFieldValue(&ir.AutoCompleteBool, value)
	return ir
}

// Telephone sets the html input type to 'tel'
func (ir *InputResolvable[T, Val]) Telephone() *InputResolvable[T, Val] {
	util.SetFieldValue(&ir.TypeStr, config.TelephoneInputType.String())
	return ir
}

// URL sets the html input type to 'url'
func (ir *InputResolvable[T, Val]) URL() *InputResolvable[T, Val] {
	util.SetFieldValue(&ir.TypeStr, config.URLInputType.String())
	return ir
}

// TypeFn is a callback that allows you to programtically set the html input's type. It accepts any string, but it should match a valid type option for your input.
// This method overides any of the preset type methods like Email(), Password(), Text(), Number(), Telephone(), and URL().
func (ir *InputResolvable[T, Val]) TypeFn(fn func(ctx *ctxPage.Field[T]) string) *InputResolvable[T, Val] {
	util.SetFieldValue(&ir.TypeStr, fn)
	return ir
}

// ModeNone sets the html input type's mode to 'none'
func (ir *InputResolvable[T, Val]) ModeNone() *InputResolvable[T, Val] {
	util.SetFieldValue(&ir.ModeStr, config.NoneInputMode.String())
	return ir
}

// ModeText sets the html input type's mode to 'text'
func (ir *InputResolvable[T, Val]) ModeText() *InputResolvable[T, Val] {
	util.SetFieldValue(&ir.ModeStr, config.TextInputMode.String())
	return ir
}

// ModeDecimal sets the html input type's mode to 'decimal'
func (ir *InputResolvable[T, Val]) ModeDecimal() *InputResolvable[T, Val] {
	util.SetFieldValue(&ir.ModeStr, config.DecimalInputMode.String())
	return ir
}

// ModeNumeric sets the html input type's mode to 'numeric'
func (ir *InputResolvable[T, Val]) ModeNumeric() *InputResolvable[T, Val] {
	util.SetFieldValue(&ir.ModeStr, config.NumericInputMode.String())
	return ir
}

// ModeTelephone sets the html input type's mode to 'tel'
func (ir *InputResolvable[T, Val]) ModeTelephone() *InputResolvable[T, Val] {
	util.SetFieldValue(&ir.ModeStr, config.TelephoneInputMode.String())
	return ir
}

// ModeSearch sets the html input type's mode to 'search'
func (ir *InputResolvable[T, Val]) ModeSearch() *InputResolvable[T, Val] {
	util.SetFieldValue(&ir.ModeStr, config.SearchInputMode.String())
	return ir
}

// ModeEmail sets the html input type's mode to 'email'
func (ir *InputResolvable[T, Val]) ModeEmail() *InputResolvable[T, Val] {
	util.SetFieldValue(&ir.ModeStr, config.EmailInputMode.String())
	return ir
}

// ModeURL sets the html input type's mode to 'url'
func (ir *InputResolvable[T, Val]) ModeURL() *InputResolvable[T, Val] {
	util.SetFieldValue(&ir.ModeStr, config.URLInputMode.String())
	return ir
}

// ModeFn is a callback that allows the developer to set any string value as the mode attribute for their input.
func (ir *InputResolvable[T, Val]) ModeFn(fn func(ctx *ctxPage.Field[T]) string) *InputResolvable[T, Val] {
	util.SetFieldValue(&ir.ModeStr, fn)
	return ir
}

func (ir *InputResolvable[T, Val]) MaxValue(val float64) *InputResolvable[T, Val] {
	util.SetFieldValue(&ir.MaxValueFlt, val)
	return ir
}

func (ir *InputResolvable[T, Val]) MaxValueFn(val func(ctx *ctxPage.Field[T]) float64) *InputResolvable[T, Val] {
	util.SetFieldValue(&ir.MaxValueFlt, val)
	return ir
}

func (ir *InputResolvable[T, Val]) MinValue(val float64) *InputResolvable[T, Val] {
	util.SetFieldValue(&ir.MinValueFlt, val)
	return ir
}

func (ir *InputResolvable[T, Val]) MinValueFn(val func(ctx *ctxPage.Field[T]) float64) *InputResolvable[T, Val] {
	util.SetFieldValue(&ir.MinValueFlt, val)
	return ir
}

func (ir *InputResolvable[T, Val]) Length(length int) *InputResolvable[T, Val] {
	util.SetFieldValue(&ir.MaxLengthInt, length)
	util.SetFieldValue(&ir.MinLengthInt, length)
	return ir
}

func (ir *InputResolvable[T, Val]) LengthFn(length func(ctx *ctxPage.Field[T]) int) *InputResolvable[T, Val] {
	util.SetFieldValue(&ir.MaxLengthInt, length)
	util.SetFieldValue(&ir.MinLengthInt, length)
	return ir
}

func (ir *InputResolvable[T, Val]) MinLength(length int) *InputResolvable[T, Val] {
	util.SetFieldValue(&ir.MinLengthInt, length)
	return ir
}

func (ir *InputResolvable[T, Val]) MinLengthFn(length func(ctx *ctxPage.Field[T]) int) *InputResolvable[T, Val] {
	util.SetFieldValue(&ir.MinLengthInt, length)
	return ir
}

func (ir *InputResolvable[T, Val]) MaxLength(length int) *InputResolvable[T, Val] {
	util.SetFieldValue(&ir.MaxLengthInt, length)
	return ir
}

func (ir *InputResolvable[T, Val]) MaxLengthFn(length func(ctx *ctxPage.Field[T]) int) *InputResolvable[T, Val] {
	util.SetFieldValue(&ir.MaxLengthInt, length)
	return ir
}

func (ir *InputResolvable[T, Val]) Placeholder(placeholder string) *InputResolvable[T, Val] {
	util.SetFieldValue(&ir.PlaceholderStr, placeholder)
	return ir
}

func (ir *InputResolvable[T, Val]) PlaceholderFn(placeholder func(ctx *ctxPage.Field[T]) string) *InputResolvable[T, Val] {
	util.SetFieldValue(&ir.PlaceholderStr, placeholder)
	return ir
}

func (ir *InputResolvable[T, Val]) Resolve(ctx *ctxPage.Field[T]) field.IFormField {
	return bootstrap.MustResolveConcreteWithContext[*InputResolvable[T, Val], *InputConcrete, *ctxPage.Field[T]](
		ctx, resolvers.InputResolver, ir,
	)
}

func (ir *InputResolvable[T, Val]) Copy() field.IFormFieldResolvable[T] {
	return cloneInputResolvable[T, Val, Val](ir)
}

func cloneInputResolvable[T core.Model, From types.Value, To types.Value](ir *InputResolvable[T, From]) *InputResolvable[T, To] {
	return &InputResolvable[T, To]{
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
func (r *InputResolvable[T, Val]) Live() *InputResolvable[T, Val] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, true)
	return r
}

// LiveFn is a callback wrapper for Live
func (r *InputResolvable[T, Val]) LiveFn(value func(ctx *ctxPage.Field[T]) bool) *InputResolvable[T, Val] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, value)
	return r
}

// DebounceMs will apply a millisecond debounce rate to your field to prevent excessive server requests.
func (r *InputResolvable[T, Val]) DebounceMs(debounce uint) *InputResolvable[T, Val] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.DebounceMsInt, debounce)
	return r
}

// DebounceMsFn is a callback wrapper for DebounceMs
func (r *InputResolvable[T, Val]) DebounceMsFn(debounce func(ctx *ctxPage.Field[T]) uint) *InputResolvable[T, Val] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.DebounceMsInt, debounce)
	return r
}

// Label allows you to set a custom label for your field.
func (r *InputResolvable[T, Val]) Label(label string) *InputResolvable[T, Val] {
	util.SetFieldValue(&r.LabelStr, label)
	return r
}

// LabelFn is a callback wrapper for Label
func (r *InputResolvable[T, Val]) LabelFn(label func(ctx *ctxPage.Field[T]) string) *InputResolvable[T, Val] {
	util.SetFieldValue(&r.LabelStr, label)
	return r
}

// DefaultValue allows you to set a default value for your field.
func (r *InputResolvable[T, Val]) DefaultValue(value Val) *InputResolvable[T, Val] {
	util.SetFieldValue(&r.DefaultValueArr, types.ToStringArr(value))
	return r
}

// DefaultValueFn is a callback wrapper for DefaultValue
func (r *InputResolvable[T, Val]) DefaultValueFn(fn func(ctx *ctxPage.Field[T]) Val) *InputResolvable[T, Val] {
	util.SetFieldValue(&r.DefaultValueArr, fieldUtil.DefaultValueFnTypeConverter(fn))
	return r
}

// Disabled allows you to disable your field. When a field is disabled, users can not interact with it and it will not be submitted with the form.
// If you want to disable users from interacting with a field but still include it as part of the form submission, use the ReadOnly method instead.
func (r *InputResolvable[T, Val]) Disabled() *InputResolvable[T, Val] {
	util.SetFieldValue(&r.DisabledBool, true)
	return r
}

// DisabledFn is a callback wrapper for Disabled
func (r *InputResolvable[T, Val]) DisabledFn(value func(ctx *ctxPage.Field[T]) bool) *InputResolvable[T, Val] {
	util.SetFieldValue(&r.DisabledBool, value)
	return r
}

// ReadOnly allows you to make your field read only. When a field is read only, users can not interact with it but it will be submitted with the form.
// If you want to disable a field and not include it apart of the form submission, use the Disabled method instead.
func (r *InputResolvable[T, Val]) ReadOnly() *InputResolvable[T, Val] {
	util.SetFieldValue(&r.ReadOnlyBool, true)
	return r
}

// ReadOnlyFn is a callback wrapper for ReadOnly
func (r *InputResolvable[T, Val]) ReadOnlyFn(value func(ctx *ctxPage.Field[T]) bool) *InputResolvable[T, Val] {
	util.SetFieldValue(&r.ReadOnlyBool, value)
	return r
}

// ColumnSpanFixed allows you to set a fixed column span for your field independent of the screen size.
func (r *InputResolvable[T, Val]) ColumnSpanFixed(spans int) *InputResolvable[T, Val] {
	util.SetFieldValue(&r.ColumnSpanMap, map[string]int{"xs": spans})
	return r
}

// ColumnSpanFixedFn is a callback wrapper for ColumnSpanFixed
func (i *InputResolvable[T, Val]) ColumnSpanFixedFn(spans func(ctx *ctxPage.Field[T]) int) *InputResolvable[T, Val] {
	util.SetFieldValue(&i.ColumnSpanMap, func(ctx *ctxPage.Field[T]) map[string]int {
		return map[string]int{"xs": spans(ctx)}
	})
	return i
}

// ColumnSpan allows you to provide a map of column spans for different screen sizes. This is based on tailwind breakpoints.
// Example: ColumnSpan(map[string]int{"xs": 2, "sm": 4, "md": 6 "lg": 8, "xl": 10})
func (r *InputResolvable[T, Val]) ColumnSpan(spans map[string]int) *InputResolvable[T, Val] {
	util.SetFieldValue(&r.ColumnSpanMap, spans)
	return r
}

// ColumnSpanFn is a callback wrapper for ColumnSpan
func (r *InputResolvable[T, Val]) ColumnSpanFn(spans func(ctx *ctxPage.Field[T]) map[string]int) *InputResolvable[T, Val] {
	util.SetFieldValue(&r.ColumnSpanMap, spans)
	return r
}

// ColumnSpanFull will set this field's column span to the maximum allowed by the surrounding grid / form.
func (r *InputResolvable[T, Val]) ColumnSpanFull() *InputResolvable[T, Val] {
	util.SetFieldValue(&r.ColumnSpanMap, map[string]int{})
	return r
}

// Attributes allows you to provide custom attributes applied inline to your field's <input/> element.
func (r *InputResolvable[T, Val]) Attributes(attributes templ.Attributes) *InputResolvable[T, Val] {
	util.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

// AttributesFn is a callback wrapper for Attributes
func (r *InputResolvable[T, Val]) AttributesFn(attributes func(ctx *ctxPage.Field[T]) templ.Attributes) *InputResolvable[T, Val] {
	util.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

// MutateStateBeforeValidate is a convenience wrapper for MutateStateBeforeFillArr for using with single value fields like text inputs or switches.
func (r *InputResolvable[T, Val]) MutateStateBeforeFill(fn func(state Val, ctx *ctxPage.Field[T]) (Val, error)) *InputResolvable[T, Val] {
	r.MutateStateBeforeFillFn = fieldUtil.FieldStateTypeConverter(fn)
	return r
}

// MutateStateBeforeValidate is a convenience wrapper for MutateStateBeforeValidateArr for using with single value fields like text inputs or switches.
func (r *InputResolvable[T, Val]) MutateStateBeforeValidate(fn func(state Val, ctx *ctxPage.Field[T]) (Val, error)) *InputResolvable[T, Val] {
	r.MutateStateBeforeValidateFn = fieldUtil.FieldStateTypeConverter(fn)
	return r
}

// AfterStateUpdated is a convenience wrapper for AfterStateUpdatedArr for using with single value fields like text inputs or switches.
func (r *InputResolvable[T, Val]) AfterStateUpdated(fn func(state Val, ctx *ctxPage.Field[T]) (Val, error)) *InputResolvable[T, Val] {
	r.AfterStateUpdatedFn = fieldUtil.FieldStateTypeConverter(fn)
	return r
}

// AfterStateUpdatedArr is a callback that runs after the field's state has been updated. This will run directly if a user
// changes the field value if you applied the Live callback. Updating another field's value using the field context's ctx.Set() or
// ctx.SetArr() methods will run the updated fields AfterStateUpdated callback. This can chain infinitely (please be cautious).
func (r *InputResolvable[T, Val]) AfterStateUpdatedArr(fn func(state []string, ctx *ctxPage.Field[T]) ([]string, error)) *InputResolvable[T, Val] {
	r.AfterStateUpdatedFn = fn
	return r
}

// Inline will make your label sit inline with the field input instead of above it.
func (ir *InputResolvable[T, Val]) Inline() *InputResolvable[T, Val] {
	util.SetFieldValue(&ir.InlineBool, true)
	return ir
}

// InlineFn is a callback wrapper for Inline
func (ir *InputResolvable[T, Val]) InlineFn(value func(ctx *ctxPage.Field[T]) bool) *InputResolvable[T, Val] {
	util.SetFieldValue(&ir.InlineBool, value)
	return ir
}

// Hidden hides the field from the form. When enabled, no content will be rendered for this field.
func (ir *InputResolvable[T, Val]) Hidden() *InputResolvable[T, Val] {
	util.SetFieldValue(&ir.HiddenBool, true)
	return ir
}

// HiddenFn is a callback wrapper for Hidden
func (ir *InputResolvable[T, Val]) HiddenFn(value func(ctx *ctxPage.Field[T]) bool) *InputResolvable[T, Val] {
	util.SetFieldValue(&ir.HiddenBool, value)
	return ir
}

// Rules //
// Rules allows you to provide a list of validation rules to run on your field.
func (r *InputResolvable[T, Val]) Rules(fns ...*rules.Rule) *InputResolvable[T, Val] {
	r.ValidationRulesArr = fns
	return r
}

func (ir *InputResolvable[T, Val]) CustomRules(rs ...rules.CustomValidationCallback[T]) *InputResolvable[T, Val] {
	var customRules []*rules.CustomRule[T]
	for _, r := range rs {
		customRules = append(customRules, rules.Custom[T](r))
	}
	ir.CustomValidationRulesArr = customRules
	return ir
}
func (ir *InputResolvable[T, Val]) CustomArrRules(rs ...rules.CustomArrValidationCallback[T]) *InputResolvable[T, Val] {
	var customRules []*rules.CustomRule[T]
	for _, r := range rs {
		customRules = append(customRules, rules.CustomArr[T](r))
	}
	ir.CustomValidationRulesArr = customRules
	return ir
}

// Required is an alias for the Required Rule (RuleRequired). This will make your field required and mark it with a red asterisk.
func (r *InputResolvable[T, Val]) Required() *InputResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Required())
	return r
}

func (r *InputResolvable[T, Val]) RequiredIf(field, equals string) *InputResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.RequiredIf(field, equals))
	return r
}

func (r *InputResolvable[T, Val]) RequiredWith(fields ...string) *InputResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.RequiredWith(fields))
	return r
}

func (r *InputResolvable[T, Val]) Filled() *InputResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Filled())
	return r
}

func (r *InputResolvable[T, Val]) Prohibited() *InputResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Prohibited())
	return r
}

func (r *InputResolvable[T, Val]) Prohibits(other string) *InputResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Prohibits(other))
	return r
}

func (ir *InputResolvable[T, Val]) ArrayContains(needle string) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayContains(needle))
	return ir
}
func (ir *InputResolvable[T, Val]) ArrayDoesntContain(needle string) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayDoesntContain(needle))
	return ir
}
func (ir *InputResolvable[T, Val]) ArrayDistinct() *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayDistinct())
	return ir
}
func (ir *InputResolvable[T, Val]) ArrayMinCount(min int) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayMinCount(min))
	return ir
}
func (ir *InputResolvable[T, Val]) ArrayMaxCount(max int) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayMaxCount(max))
	return ir
}
func (ir *InputResolvable[T, Val]) ArrayCountBetween(min, max int) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayCountBetween(min, max))
	return ir
}

func (ir *InputResolvable[T, Val]) Accepted() *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Accepted())
	return ir
}
func (ir *InputResolvable[T, Val]) AcceptedIf(field string, equals string) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.AcceptedIf(field, equals))
	return ir
}
func (ir *InputResolvable[T, Val]) Boolean() *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Boolean())
	return ir
}
func (ir *InputResolvable[T, Val]) Declined() *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Declined())
	return ir
}
func (ir *InputResolvable[T, Val]) DeclinedIf(field string, equals string) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DeclinedIf(field, equals))
	return ir
}

func (ir *InputResolvable[T, Val]) DateAfter(min time.Time) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DateAfter(min))
	return ir
}
func (ir *InputResolvable[T, Val]) DateAfterOrEqual(min time.Time) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DateAfterOrEqual(min))
	return ir
}
func (ir *InputResolvable[T, Val]) DateBefore(max time.Time) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DateBefore(max))
	return ir
}
func (ir *InputResolvable[T, Val]) DateBeforeOrEqual(max time.Time) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DateBeforeOrEqual(max))
	return ir
}
func (ir *InputResolvable[T, Val]) DateEquals(exact time.Time) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DateEquals(exact))
	return ir
}

func (ir *InputResolvable[T, Val]) Numeric() *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Numeric())
	return ir
}
func (ir *InputResolvable[T, Val]) Decimals(maxPlaces int) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Decimals(maxPlaces))
	return ir
}
func (ir *InputResolvable[T, Val]) Integer() *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Integer())
	return ir
}
func (ir *InputResolvable[T, Val]) NumberBetween(min, max float64) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NumberBetween(min, max))
	return ir
}
func (ir *InputResolvable[T, Val]) Digits(length int) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Digits(length))
	return ir
}
func (ir *InputResolvable[T, Val]) EqualsInteger(target int64) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.EqualsInteger(target))
	return ir
}
func (ir *InputResolvable[T, Val]) Equals(target float64, epsilon ...float64) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Equals(target, epsilon...))
	return ir
}
func (ir *InputResolvable[T, Val]) GreaterThan(target float64) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.GreaterThan(target))
	return ir
}
func (ir *InputResolvable[T, Val]) GreaterThanOrEqual(target float64, epsilon ...float64) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.GreaterThanOrEqual(target, epsilon...))
	return ir
}
func (ir *InputResolvable[T, Val]) LessThan(target float64) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LessThan(target))
	return ir
}
func (ir *InputResolvable[T, Val]) LessThanOrEqual(target float64, epsilon ...float64) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LessThanOrEqual(target, epsilon...))
	return ir
}

func (ir *InputResolvable[T, Val]) Alpha() *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Alpha())
	return ir
}
func (ir *InputResolvable[T, Val]) AlphaNumeric() *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.AlphaNumeric())
	return ir
}
func (ir *InputResolvable[T, Val]) AlphaDash() *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.AlphaDash())
	return ir
}
func (ir *InputResolvable[T, Val]) Ascii() *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Ascii())
	return ir
}
func (ir *InputResolvable[T, Val]) DoesntEndWith(suffixes ...string) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DoesntEndWith(suffixes...))
	return ir
}
func (ir *InputResolvable[T, Val]) EndsWith(suffixes ...string) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.EndsWith(suffixes...))
	return ir
}
func (ir *InputResolvable[T, Val]) Lowercase() *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Lowercase())
	return ir
}
func (ir *InputResolvable[T, Val]) Uppercase() *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Uppercase())
	return ir
}
func (ir *InputResolvable[T, Val]) Same(other string) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Same(other))
	return ir
}
func (ir *InputResolvable[T, Val]) StartsWith(prefixes ...string) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.StartsWith(prefixes...))
	return ir
}
func (ir *InputResolvable[T, Val]) Email() *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Email())
	return ir
}
func (ir *InputResolvable[T, Val]) In(allowed ...string) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.In(allowed))
	return ir
}
func (ir *InputResolvable[T, Val]) IPAddress() *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.IPAddress())
	return ir
}
func (ir *InputResolvable[T, Val]) Json() *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Json())
	return ir
}

func (ir *InputResolvable[T, Val]) NoImplicitRules() *InputResolvable[T, Val] {
	ir.ImplicitRulesBool = false
	return ir
}

// END GENERATED METHODS
