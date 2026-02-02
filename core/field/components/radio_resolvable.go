package components

import (
	"time"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	"github.com/iridiumgo/iridium/core/field/fieldUtil"
	"github.com/iridiumgo/iridium/core/types"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/rules"
	"github.com/iridiumgo/iridium/core/util"
)

type RadioResolvable[T core.Model, Val types.Value] struct {
	*field.BaseFormFieldResolvable[T]
	OptionsArr       util.Resolvable[*ctxPage.Field[T], collections.IOrderedMap[string, string]]
	OptionAttributes util.Resolvable[*ctxPage.Field[T], map[string]templ.Attributes]
	DescriptionsArr  util.Resolvable[*ctxPage.Field[T], map[string]string]
	GroupedBool      util.Resolvable[*ctxPage.Field[T], bool]
}

func NewRadioResolvable[T core.Model](name string) *RadioResolvable[T, string] {
	return &RadioResolvable[T, string]{
		BaseFormFieldResolvable: field.NewBaseFormFieldResolvable[T](name),
		OptionsArr:              util.Resolvable[*ctxPage.Field[T], collections.IOrderedMap[string, string]]{StaticValue: collections.NewOrderedMap[string, string]()},
		OptionAttributes:        util.Resolvable[*ctxPage.Field[T], map[string]templ.Attributes]{},
	}
}

// Grouped applies a visual grouping to each radio option (places it inside a bordered area). It is a purely cosmetic change.
func (r *RadioResolvable[T, Val]) Grouped() *RadioResolvable[T, Val] {
	util.SetFieldValue(&r.GroupedBool, true)
	return r
}

// GroupedFn is a callback alias for Grouped
func (r *RadioResolvable[T, Val]) GroupedFn(fn func(ctx *ctxPage.Field[T]) bool) *RadioResolvable[T, Val] {
	util.SetFieldValue(&r.GroupedBool, fn)
	return r
}

// Descriptions accepts a string -> string map used to provide per-option descriptions for each radio option. The key of the map
// must match the key of the option.
func (r *RadioResolvable[T, Val]) Descriptions(descriptions map[string]string) *RadioResolvable[T, Val] {
	util.SetFieldValue(&r.DescriptionsArr, descriptions)
	return r
}

// DescriptionsFn is a callback alias for Description
func (r *RadioResolvable[T, Val]) DescriptionsFn(fn func(ctx *ctxPage.Field[T]) map[string]string) *RadioResolvable[T, Val] {
	util.SetFieldValue(&r.OptionAttributes, fn)
	return r
}

// Options accepts a list of pairs string -> string, to both specify the options for the radio input and their order.
func (r *RadioResolvable[T, Val]) Options(options []collections.Pair[string, string]) *RadioResolvable[T, Val] {
	col := collections.NewOrderedMapFromPairs(options)
	util.SetFieldValue(&r.OptionsArr, col)
	return r
}

// OptionsFn is a callback alias for Options
func (r *RadioResolvable[T, Val]) OptionsFn(fn func(ctx *ctxPage.Field[T]) []collections.Pair[string, string]) *RadioResolvable[T, Val] {
	util.SetFieldValue(&r.OptionsArr, func(ctx *ctxPage.Field[T]) collections.IOrderedMap[string, string] {
		return collections.NewOrderedMapFromPairs(fn(ctx))
	})
	return r
}

// OptionsUnordered accepts a string -> string map of options for the radio input. The order of options is not guaranteed since the insertion order is not preserved in go maps.
func (r *RadioResolvable[T, Val]) OptionsUnordered(options map[string]string) *RadioResolvable[T, Val] {
	util.SetFieldValue(&r.OptionsArr, collections.NewUnorderedMap(options))
	return r
}

// OptionsUnorderedFn is a callback alias for OptionsUnordered
func (r *RadioResolvable[T, Val]) OptionsUnorderedFn(fn func(ctx *ctxPage.Field[T]) map[string]string) *RadioResolvable[T, Val] {
	util.SetFieldValue(
		&r.OptionsArr, func(ctx *ctxPage.Field[T]) collections.IOrderedMap[string, string] {
			return collections.NewUnorderedMap(fn(ctx))
		},
	)
	return r
}

func (r *RadioResolvable[T, Val]) Copy() field.IFormFieldResolvable[T] {
	var options util.Resolvable[*ctxPage.Field[T], collections.IOrderedMap[string, string]]
	var descriptions util.Resolvable[*ctxPage.Field[T], map[string]string]
	if r.OptionsArr.IsStatic {
		options = util.Resolvable[*ctxPage.Field[T], collections.IOrderedMap[string, string]]{StaticValue: r.OptionsArr.StaticValue.DeepCopy(), IsStatic: true}
	} else {
		options = r.OptionsArr
	}
	if r.DescriptionsArr.IsStatic {
		// TODO - write map copy method
		descriptions = util.Resolvable[*ctxPage.Field[T], map[string]string]{StaticValue: r.DescriptionsArr.StaticValue, IsStatic: true}
	} else {
		descriptions = r.DescriptionsArr
	}
	return &RadioResolvable[T, Val]{
		BaseFormFieldResolvable: r.BaseFormFieldResolvable.Copy(),
		OptionsArr:              options,
		OptionAttributes:        r.OptionAttributes,
		DescriptionsArr:         descriptions,
		GroupedBool:             r.GroupedBool,
	}
}

func (r *RadioResolvable[T, Val]) Resolve(ctx *ctxPage.Field[T]) field.IFormField {
	return bootstrap.MustResolveConcreteWithContext[*RadioResolvable[T, Val], *RadioConcrete, *ctxPage.Field[T]](
		ctx, resolvers.RadioResolver, r,
	)
}

// GENERATED METHODS - DO NOT EDIT MANUALLY
// Generated by: go run tools/generate_builders/main.go
// To regenerate: go generate ./...

// Live make changes to this field trigger a server request to run your field's validation and AfterStateUpdated functions.
func (r *RadioResolvable[T, Val]) Live() *RadioResolvable[T, Val] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, true)
	return r
}

// LiveFn is a callback wrapper for Live
func (r *RadioResolvable[T, Val]) LiveFn(value func(ctx *ctxPage.Field[T]) bool) *RadioResolvable[T, Val] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, value)
	return r
}

// DebounceMs will apply a millisecond debounce rate to your field to prevent excessive server requests.
func (r *RadioResolvable[T, Val]) DebounceMs(debounce uint) *RadioResolvable[T, Val] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.DebounceMsInt, debounce)
	return r
}

// DebounceMsFn is a callback wrapper for DebounceMs
func (r *RadioResolvable[T, Val]) DebounceMsFn(debounce func(ctx *ctxPage.Field[T]) uint) *RadioResolvable[T, Val] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.DebounceMsInt, debounce)
	return r
}

// Label allows you to set a custom label for your field.
func (r *RadioResolvable[T, Val]) Label(label string) *RadioResolvable[T, Val] {
	util.SetFieldValue(&r.LabelStr, label)
	return r
}

// LabelFn is a callback wrapper for Label
func (r *RadioResolvable[T, Val]) LabelFn(label func(ctx *ctxPage.Field[T]) string) *RadioResolvable[T, Val] {
	util.SetFieldValue(&r.LabelStr, label)
	return r
}

// DefaultValue allows you to set a default value for your field.
func (r *RadioResolvable[T, Val]) DefaultValue(value Val) *RadioResolvable[T, Val] {
	util.SetFieldValue(&r.DefaultValueArr, types.ToStringArr(value))
	return r
}

// DefaultValueFn is a callback wrapper for DefaultValue
func (r *RadioResolvable[T, Val]) DefaultValueFn(fn func(ctx *ctxPage.Field[T]) string) *RadioResolvable[T, Val] {
	util.SetFieldValue(&r.DefaultValueArr, fieldUtil.DefaultValueFnTypeConverter(fn))
	return r
}

// Disabled allows you to disable your field. When a field is disabled, users can not interact with it and it will not be submitted with the form.
// If you want to disable users from interacting with a field but still include it as part of the form submission, use the ReadOnly method instead.
func (r *RadioResolvable[T, Val]) Disabled() *RadioResolvable[T, Val] {
	util.SetFieldValue(&r.DisabledBool, true)
	return r
}

// DisabledFn is a callback wrapper for Disabled
func (r *RadioResolvable[T, Val]) DisabledFn(value func(ctx *ctxPage.Field[T]) bool) *RadioResolvable[T, Val] {
	util.SetFieldValue(&r.DisabledBool, value)
	return r
}

// ReadOnly allows you to make your field read only. When a field is read only, users can not interact with it but it will be submitted with the form.
// If you want to disable a field and not include it apart of the form submission, use the Disabled method instead.
func (r *RadioResolvable[T, Val]) ReadOnly() *RadioResolvable[T, Val] {
	util.SetFieldValue(&r.ReadOnlyBool, true)
	return r
}

// ReadOnlyFn is a callback wrapper for ReadOnly
func (r *RadioResolvable[T, Val]) ReadOnlyFn(value func(ctx *ctxPage.Field[T]) bool) *RadioResolvable[T, Val] {
	util.SetFieldValue(&r.ReadOnlyBool, value)
	return r
}

// ColumnSpanFixed allows you to set a fixed column span for your field independent of the screen size.
func (r *RadioResolvable[T, Val]) ColumnSpanFixed(spans int) *RadioResolvable[T, Val] {
	util.SetFieldValue(&r.ColumnSpanMap, map[string]int{"xs": spans})
	return r
}

// ColumnSpanFixedFn is a callback wrapper for ColumnSpanFixed
func (i *RadioResolvable[T, Val]) ColumnSpanFixedFn(spans func(ctx *ctxPage.Field[T]) int) *RadioResolvable[T, Val] {
	util.SetFieldValue(&i.ColumnSpanMap, func(ctx *ctxPage.Field[T]) map[string]int {
		return map[string]int{"xs": spans(ctx)}
	})
	return i
}

// ColumnSpan allows you to provide a map of column spans for different screen sizes. This is based on tailwind breakpoints.
// Example: ColumnSpan(map[string]int{"xs": 2, "sm": 4, "md": 6 "lg": 8, "xl": 10})
func (r *RadioResolvable[T, Val]) ColumnSpan(spans map[string]int) *RadioResolvable[T, Val] {
	util.SetFieldValue(&r.ColumnSpanMap, spans)
	return r
}

// ColumnSpanFn is a callback wrapper for ColumnSpan
func (r *RadioResolvable[T, Val]) ColumnSpanFn(spans func(ctx *ctxPage.Field[T]) map[string]int) *RadioResolvable[T, Val] {
	util.SetFieldValue(&r.ColumnSpanMap, spans)
	return r
}

// ColumnSpanFull will set this field's column span to the maximum allowed by the surrounding grid / form.
func (r *RadioResolvable[T, Val]) ColumnSpanFull() *RadioResolvable[T, Val] {
	util.SetFieldValue(&r.ColumnSpanMap, map[string]int{})
	return r
}

// Attributes allows you to provide custom attributes applied inline to your field's <input/> element.
func (r *RadioResolvable[T, Val]) Attributes(attributes templ.Attributes) *RadioResolvable[T, Val] {
	util.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

// AttributesFn is a callback wrapper for Attributes
func (r *RadioResolvable[T, Val]) AttributesFn(attributes func(ctx *ctxPage.Field[T]) templ.Attributes) *RadioResolvable[T, Val] {
	util.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

// MutateStateBeforeValidate is a convenience wrapper for MutateStateBeforeFillArr for using with single value fields like text inputs or switches.
func (r *RadioResolvable[T, Val]) MutateStateBeforeFill(fn func(state Val, ctx *ctxPage.Field[T]) (Val, error)) *RadioResolvable[T, Val] {
	r.MutateStateBeforeFillFn = fieldUtil.FieldStateTypeConverter(fn)
	return r
}

// MutateStateBeforeValidate is a convenience wrapper for MutateStateBeforeValidateArr for using with single value fields like text inputs or switches.
func (r *RadioResolvable[T, Val]) MutateStateBeforeValidate(fn func(state Val, ctx *ctxPage.Field[T]) (Val, error)) *RadioResolvable[T, Val] {
	r.MutateStateBeforeValidateFn = fieldUtil.FieldStateTypeConverter(fn)
	return r
}

// AfterStateUpdated is a convenience wrapper for AfterStateUpdatedArr for using with single value fields like text inputs or switches.
func (r *RadioResolvable[T, Val]) AfterStateUpdated(fn func(state Val, ctx *ctxPage.Field[T]) (Val, error)) *RadioResolvable[T, Val] {
	r.AfterStateUpdatedFn = fieldUtil.FieldStateTypeConverter(fn)
	return r
}

// AfterStateUpdatedArr is a callback that runs after the field's state has been updated. This will run directly if a user
// changes the field value if you applied the Live callback. Updating another field's value using the field context's ctx.Set() or
// ctx.SetArr() methods will run the updated fields AfterStateUpdated callback. This can chain infinitely (please be cautious).
func (r *RadioResolvable[T, Val]) AfterStateUpdatedArr(fn func(state []string, ctx *ctxPage.Field[T]) ([]string, error)) *RadioResolvable[T, Val] {
	r.AfterStateUpdatedFn = fn
	return r
}

// Inline will make your label sit inline with the field input instead of above it.
func (ir *RadioResolvable[T, Val]) Inline() *RadioResolvable[T, Val] {
	util.SetFieldValue(&ir.InlineBool, true)
	return ir
}

// InlineFn is a callback wrapper for Inline
func (ir *RadioResolvable[T, Val]) InlineFn(value func(ctx *ctxPage.Field[T]) bool) *RadioResolvable[T, Val] {
	util.SetFieldValue(&ir.InlineBool, value)
	return ir
}

// Hidden hides the field from the form. When enabled, no content will be rendered for this field.
func (ir *RadioResolvable[T, Val]) Hidden() *RadioResolvable[T, Val] {
	util.SetFieldValue(&ir.HiddenBool, true)
	return ir
}

// HiddenFn is a callback wrapper for Hidden
func (ir *RadioResolvable[T, Val]) HiddenFn(value func(ctx *ctxPage.Field[T]) bool) *RadioResolvable[T, Val] {
	util.SetFieldValue(&ir.HiddenBool, value)
	return ir
}

// Rules //
// Rules allows you to provide a list of validation rules to run on your field.
func (r *RadioResolvable[T, Val]) Rules(fns ...*rules.Rule) *RadioResolvable[T, Val] {
	r.ValidationRulesArr = fns
	return r
}

func (ir *RadioResolvable[T, Val]) CustomRules(rs ...rules.CustomValidationCallback[T]) *RadioResolvable[T, Val] {
	var customRules []*rules.CustomRule[T]
	for _, r := range rs {
		customRules = append(customRules, rules.Custom[T](r))
	}
	ir.CustomValidationRulesArr = customRules
	return ir
}
func (ir *RadioResolvable[T, Val]) CustomArrRules(rs ...rules.CustomArrValidationCallback[T]) *RadioResolvable[T, Val] {
	var customRules []*rules.CustomRule[T]
	for _, r := range rs {
		customRules = append(customRules, rules.CustomArr[T](r))
	}
	ir.CustomValidationRulesArr = customRules
	return ir
}

// Required is an alias for the Required Rule (RuleRequired). This will make your field required and mark it with a red asterisk.
func (r *RadioResolvable[T, Val]) Required() *RadioResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Required())
	return r
}

func (r *RadioResolvable[T, Val]) RequiredIf(field, equals string) *RadioResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.RequiredIf(field, equals))
	return r
}

func (r *RadioResolvable[T, Val]) RequiredWith(fields ...string) *RadioResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.RequiredWith(fields))
	return r
}

func (r *RadioResolvable[T, Val]) Filled() *RadioResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Filled())
	return r
}

func (r *RadioResolvable[T, Val]) Prohibited() *RadioResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Prohibited())
	return r
}

func (r *RadioResolvable[T, Val]) Prohibits(other string) *RadioResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Prohibits(other))
	return r
}

func (ir *RadioResolvable[T, Val]) ArrayContains(needle string) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayContains(needle))
	return ir
}
func (ir *RadioResolvable[T, Val]) ArrayDoesntContain(needle string) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayDoesntContain(needle))
	return ir
}
func (ir *RadioResolvable[T, Val]) ArrayDistinct() *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayDistinct())
	return ir
}
func (ir *RadioResolvable[T, Val]) ArrayMinCount(min int) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayMinCount(min))
	return ir
}
func (ir *RadioResolvable[T, Val]) ArrayMaxCount(max int) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayMaxCount(max))
	return ir
}
func (ir *RadioResolvable[T, Val]) ArrayCountBetween(min, max int) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayCountBetween(min, max))
	return ir
}

func (ir *RadioResolvable[T, Val]) Accepted() *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Accepted())
	return ir
}
func (ir *RadioResolvable[T, Val]) AcceptedIf(field string, equals string) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.AcceptedIf(field, equals))
	return ir
}
func (ir *RadioResolvable[T, Val]) Boolean() *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Boolean())
	return ir
}
func (ir *RadioResolvable[T, Val]) Declined() *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Declined())
	return ir
}
func (ir *RadioResolvable[T, Val]) DeclinedIf(field string, equals string) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DeclinedIf(field, equals))
	return ir
}

func (ir *RadioResolvable[T, Val]) DateAfter(min time.Time) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DateAfter(min))
	return ir
}
func (ir *RadioResolvable[T, Val]) DateAfterOrEqual(min time.Time) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DateAfterOrEqual(min))
	return ir
}
func (ir *RadioResolvable[T, Val]) DateBefore(max time.Time) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DateBefore(max))
	return ir
}
func (ir *RadioResolvable[T, Val]) DateBeforeOrEqual(max time.Time) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DateBeforeOrEqual(max))
	return ir
}
func (ir *RadioResolvable[T, Val]) DateEquals(exact time.Time) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DateEquals(exact))
	return ir
}

func (ir *RadioResolvable[T, Val]) Numeric() *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Numeric())
	return ir
}
func (ir *RadioResolvable[T, Val]) Decimals(maxPlaces int) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Decimals(maxPlaces))
	return ir
}
func (ir *RadioResolvable[T, Val]) Integer() *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Integer())
	return ir
}
func (ir *RadioResolvable[T, Val]) NumberBetween(min, max float64) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NumberBetween(min, max))
	return ir
}
func (ir *RadioResolvable[T, Val]) Digits(length int) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Digits(length))
	return ir
}
func (ir *RadioResolvable[T, Val]) EqualsInteger(target int64) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.EqualsInteger(target))
	return ir
}
func (ir *RadioResolvable[T, Val]) Equals(target float64, epsilon ...float64) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Equals(target, epsilon...))
	return ir
}
func (ir *RadioResolvable[T, Val]) GreaterThan(target float64) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.GreaterThan(target))
	return ir
}
func (ir *RadioResolvable[T, Val]) GreaterThanOrEqual(target float64, epsilon ...float64) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.GreaterThanOrEqual(target, epsilon...))
	return ir
}
func (ir *RadioResolvable[T, Val]) LessThan(target float64) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LessThan(target))
	return ir
}
func (ir *RadioResolvable[T, Val]) LessThanOrEqual(target float64, epsilon ...float64) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LessThanOrEqual(target, epsilon...))
	return ir
}

func (ir *RadioResolvable[T, Val]) Alpha() *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Alpha())
	return ir
}
func (ir *RadioResolvable[T, Val]) AlphaNumeric() *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.AlphaNumeric())
	return ir
}
func (ir *RadioResolvable[T, Val]) AlphaDash() *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.AlphaDash())
	return ir
}
func (ir *RadioResolvable[T, Val]) Ascii() *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Ascii())
	return ir
}
func (ir *RadioResolvable[T, Val]) DoesntEndWith(suffixes ...string) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DoesntEndWith(suffixes...))
	return ir
}
func (ir *RadioResolvable[T, Val]) EndsWith(suffixes ...string) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.EndsWith(suffixes...))
	return ir
}
func (ir *RadioResolvable[T, Val]) Lowercase() *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Lowercase())
	return ir
}
func (ir *RadioResolvable[T, Val]) Uppercase() *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Uppercase())
	return ir
}
func (ir *RadioResolvable[T, Val]) Same(other string) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Same(other))
	return ir
}
func (ir *RadioResolvable[T, Val]) StartsWith(prefixes ...string) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.StartsWith(prefixes...))
	return ir
}
func (ir *RadioResolvable[T, Val]) Email() *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Email())
	return ir
}
func (ir *RadioResolvable[T, Val]) In(allowed ...string) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.In(allowed))
	return ir
}
func (ir *RadioResolvable[T, Val]) IPAddress() *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.IPAddress())
	return ir
}
func (ir *RadioResolvable[T, Val]) Json() *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Json())
	return ir
}

func (ir *RadioResolvable[T, Val]) NoImplicitRules() *RadioResolvable[T, Val] {
	ir.ImplicitRulesBool = false
	return ir
}

// END GENERATED METHODS
