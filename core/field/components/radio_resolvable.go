package components

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field/fieldUtil"
	"github.com/iridiumgo/iridium/core/types"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/rules"
	"github.com/iridiumgo/iridium/core/tools"
)

type RadioResolvable[T core.Model, Val types.Value] struct {
	*field.BaseFormFieldResolvable[T]
	OptionsArr       tools.Resolvable[*ctxForm.Field[T], collections.IOrderedMap[string, string]]
	OptionAttributes tools.Resolvable[*ctxForm.Field[T], map[string]templ.Attributes]
	DescriptionsArr  tools.Resolvable[*ctxForm.Field[T], map[string]string]
	GroupedBool      tools.Resolvable[*ctxForm.Field[T], bool]
}

func NewRadioResolvable[T core.Model, Val types.Value](name string) *RadioResolvable[T, Val] {
	return &RadioResolvable[T, Val]{
		BaseFormFieldResolvable: field.NewBaseFormFieldResolvable[T](name),
		OptionsArr:              tools.Resolvable[*ctxForm.Field[T], collections.IOrderedMap[string, string]]{StaticValue: collections.NewOrderedMap[string, string]()},
		OptionAttributes:        tools.Resolvable[*ctxForm.Field[T], map[string]templ.Attributes]{},
	}
}

// Grouped applies a visual grouping to each radio option (places it inside a bordered area). It is a purely cosmetic change.
func (r *RadioResolvable[T, Val]) Grouped() *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.GroupedBool, true)
	return r
}

// GroupedFn is a callback alias for Grouped
func (r *RadioResolvable[T, Val]) GroupedFn(fn func(ctx *ctxForm.Field[T]) bool) *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.GroupedBool, fn)
	return r
}

// Descriptions accepts a string -> string map used to provide per-option descriptions for each radio option. The key of the map
// must match the key of the option.
func (r *RadioResolvable[T, Val]) Descriptions(descriptions map[string]string) *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.DescriptionsArr, descriptions)
	return r
}

// DescriptionsFn is a callback alias for Description
func (r *RadioResolvable[T, Val]) DescriptionsFn(fn func(ctx *ctxForm.Field[T]) map[string]string) *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.OptionAttributes, fn)
	return r
}

// Options accepts a list of pairs string -> string, to both specify the options for the radio input and their order.
func (r *RadioResolvable[T, Val]) Options(options []collections.Pair[string, string]) *RadioResolvable[T, Val] {
	col := collections.NewOrderedMapFromPairs(options)
	tools.SetFieldValue(&r.OptionsArr, col)
	return r
}

// OptionsFn is a callback alias for Options
func (r *RadioResolvable[T, Val]) OptionsFn(fn func(ctx *ctxForm.Field[T]) []collections.Pair[string, string]) *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.OptionsArr, func(ctx *ctxForm.Field[T]) collections.IOrderedMap[string, string] {
		return collections.NewOrderedMapFromPairs(fn(ctx))
	})
	return r
}

// OptionsUnordered accepts a string -> string map of options for the radio input. The order of options is not guaranteed since the insertion order is not preserved in go maps.
func (r *RadioResolvable[T, Val]) OptionsUnordered(options map[string]string) *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.OptionsArr, collections.NewUnorderedMap(options))
	return r
}

// OptionsUnorderedFn is a callback alias for OptionsUnordered
func (r *RadioResolvable[T, Val]) OptionsUnorderedFn(fn func(ctx *ctxForm.Field[T]) map[string]string) *RadioResolvable[T, Val] {
	tools.SetFieldValue(
		&r.OptionsArr, func(ctx *ctxForm.Field[T]) collections.IOrderedMap[string, string] {
			return collections.NewUnorderedMap(fn(ctx))
		},
	)
	return r
}

func (r *RadioResolvable[T, Val]) Copy() field.IFormFieldResolvable[T] {
	var options tools.Resolvable[*ctxForm.Field[T], collections.IOrderedMap[string, string]]
	var descriptions tools.Resolvable[*ctxForm.Field[T], map[string]string]
	if r.OptionsArr.IsStatic {
		options = tools.Resolvable[*ctxForm.Field[T], collections.IOrderedMap[string, string]]{StaticValue: r.OptionsArr.StaticValue.DeepCopy(), IsStatic: true}
	} else {
		options = r.OptionsArr
	}
	if r.DescriptionsArr.IsStatic {
		// TODO - write map copy method
		descriptions = tools.Resolvable[*ctxForm.Field[T], map[string]string]{StaticValue: r.DescriptionsArr.StaticValue, IsStatic: true}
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

func (r *RadioResolvable[T, Val]) Resolve(ctx *ctxForm.Field[T]) field.IField {
	return bootstrap.MustResolveConcreteWithContext[*RadioResolvable[T, Val], *RadioConcrete, *ctxForm.Field[T]](
		ctx, resolvers.RadioResolver, r,
	)
}

// GENERATED METHODS - DO NOT EDIT MANUALLY
// Generated by: go run tools/generate_builders/main.go
// To regenerate: go generate ./...

func (r *RadioResolvable[T, Val]) Relationship(relation field.Relationship) *RadioResolvable[T, Val] {
	r.RelationshipObj = relation
	return r
}

// Live make changes to this field trigger a server request to run your field's validation and AfterStateUpdated functions.
func (r *RadioResolvable[T, Val]) Live() *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, true)
	return r
}

// LiveFn is a callback wrapper for Live
func (r *RadioResolvable[T, Val]) LiveFn(value func(ctx *ctxForm.Field[T]) bool) *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, value)
	return r
}

// DebounceMs will apply a millisecond debounce rate to your field to prevent excessive server requests.
func (r *RadioResolvable[T, Val]) DebounceMs(debounce uint) *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.DebounceMsInt, debounce)
	return r
}

// DebounceMsFn is a callback wrapper for DebounceMs
func (r *RadioResolvable[T, Val]) DebounceMsFn(debounce func(ctx *ctxForm.Field[T]) uint) *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.DebounceMsInt, debounce)
	return r
}

// Label allows you to set a custom label for your field.
func (r *RadioResolvable[T, Val]) Label(label string) *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.LabelStr, label)
	return r
}

// LabelFn is a callback wrapper for Label
func (r *RadioResolvable[T, Val]) LabelFn(label func(ctx *ctxForm.Field[T]) string) *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.LabelStr, label)
	return r
}

// Tooltip is a method to set the tooltip for a particular field
func (r *RadioResolvable[T, Val]) Tooltip(tip string) *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.TooltipStr, tip)
	return r
}

// TooltipFn is a callback alias for Tooltip
func (r *RadioResolvable[T, Val]) TooltipFn(fn func(ctx *ctxForm.Field[T]) string) *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.TooltipStr, fn)
	return r
}

// Description is a method to set the description for a particular field
func (r *RadioResolvable[T, Val]) Description(description string) *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.DescriptionStr, description)
	return r
}

// DescriptionFn is a callback alias for Description
func (r *RadioResolvable[T, Val]) DescriptionFn(fn func(ctx *ctxForm.Field[T]) string) *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.DescriptionStr, fn)
	return r
}

// DefaultValue allows you to set a default value for your field.
func (r *RadioResolvable[T, Val]) DefaultValue(value Val) *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.DefaultValueArr, types.ToStringArr(value))
	return r
}

// DefaultValueFn is a callback wrapper for DefaultValue
func (r *RadioResolvable[T, Val]) DefaultValueFn(fn func(ctx *ctxForm.Field[T]) Val) *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.DefaultValueArr, fieldUtil.DefaultValueFnTypeConverter(fn))
	return r
}

// Disabled allows you to disable your field. When a field is disabled, users can not interact with it and it will not be submitted with the form.
// If you want to disable users from interacting with a field but still include it as part of the form submission, use the ReadOnly method instead.
func (r *RadioResolvable[T, Val]) Disabled() *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.DisabledBool, true)
	return r
}

// DisabledFn is a callback wrapper for Disabled
func (r *RadioResolvable[T, Val]) DisabledFn(value func(ctx *ctxForm.Field[T]) bool) *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.DisabledBool, value)
	return r
}

// ReadOnly allows you to make your field read only. When a field is read only, users can not interact with it but it will be submitted with the form.
// If you want to disable a field and not include it apart of the form submission, use the Disabled method instead.
func (r *RadioResolvable[T, Val]) ReadOnly() *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.ReadOnlyBool, true)
	return r
}

// ReadOnlyFn is a callback wrapper for ReadOnly
func (r *RadioResolvable[T, Val]) ReadOnlyFn(value func(ctx *ctxForm.Field[T]) bool) *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.ReadOnlyBool, value)
	return r
}

// ColumnSpanFixed allows you to set a fixed column span for your field independent of the screen size.
func (r *RadioResolvable[T, Val]) ColumnSpanFixed(spans int) *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.ColumnSpanMap, map[string]int{"xs": spans})
	return r
}

// ColumnSpanFixedFn is a callback wrapper for ColumnSpanFixed
func (i *RadioResolvable[T, Val]) ColumnSpanFixedFn(spans func(ctx *ctxForm.Field[T]) int) *RadioResolvable[T, Val] {
	tools.SetFieldValue(&i.ColumnSpanMap, func(ctx *ctxForm.Field[T]) map[string]int {
		return map[string]int{"xs": spans(ctx)}
	})
	return i
}

// ColumnSpan allows you to provide a map of column spans for different screen sizes. This is based on tailwind breakpoints.
// Example: ColumnSpan(map[string]int{"xs": 2, "sm": 4, "md": 6 "lg": 8, "xl": 10})
func (r *RadioResolvable[T, Val]) ColumnSpan(spans map[string]int) *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.ColumnSpanMap, spans)
	return r
}

// ColumnSpanFn is a callback wrapper for ColumnSpan
func (r *RadioResolvable[T, Val]) ColumnSpanFn(spans func(ctx *ctxForm.Field[T]) map[string]int) *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.ColumnSpanMap, spans)
	return r
}

// ColumnSpanFull will set this field's column span to the maximum allowed by the surrounding grid / form.
func (r *RadioResolvable[T, Val]) ColumnSpanFull() *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.ColumnSpanMap, map[string]int{})
	return r
}

// Attributes allows you to provide custom attributes applied inline to your field's <input/> element.
func (r *RadioResolvable[T, Val]) Attributes(attributes templ.Attributes) *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

// AttributesFn is a callback wrapper for Attributes
func (r *RadioResolvable[T, Val]) AttributesFn(attributes func(ctx *ctxForm.Field[T]) templ.Attributes) *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

// MutateStateBeforeValidate allows you to modify the field's state on inital form load.
func (r *RadioResolvable[T, Val]) MutateStateBeforeFill(fn func(state Val, ctx *ctxForm.Field[T]) (Val, error)) *RadioResolvable[T, Val] {
	r.MutateStateBeforeFillFn = fieldUtil.FieldStateTypeConverter(fn, false)
	return r
}

// MutateStateBeforeValidate allows you to modify the field's state prior to running validation Rules.
func (r *RadioResolvable[T, Val]) MutateStateBeforeValidate(fn func(state Val, ctx *ctxForm.Field[T]) (Val, error)) *RadioResolvable[T, Val] {
	r.MutateStateBeforeValidateFn = fieldUtil.FieldStateTypeConverter(fn, false)
	return r
}

// AfterStateUpdated is a callback that runs after the field's state has been updated. This will run directly if a user
// changes the field value if you applied the Live callback. Updating another field's value using the field 'Set'
// method will run the updated fields AfterStateUpdated callback.
func (r *RadioResolvable[T, Val]) AfterStateUpdated(fn func(state Val, ctx *ctxForm.Field[T]) (Val, error), skipEmptyValues ...bool) *RadioResolvable[T, Val] {
	r.AfterStateUpdatedFn = fieldUtil.FieldStateTypeConverter(fn, skipEmptyValues...)
	return r
}

// AfterStateUpdatedArr functions the same as AfterStateUpdated it does NO type casting on your behalf. You handle the underlying
// value of the field directly.
func (r *RadioResolvable[T, Val]) AfterStateUpdatedArr(fn func(state []string, ctx *ctxForm.Field[T]) ([]string, error)) *RadioResolvable[T, Val] {
	r.AfterStateUpdatedFn = fn
	return r
}

// Inline will make your label sit inline with the field input instead of above it.
func (ir *RadioResolvable[T, Val]) Inline() *RadioResolvable[T, Val] {
	tools.SetFieldValue(&ir.InlineBool, true)
	return ir
}

// InlineFn is a callback wrapper for Inline
func (ir *RadioResolvable[T, Val]) InlineFn(value func(ctx *ctxForm.Field[T]) bool) *RadioResolvable[T, Val] {
	tools.SetFieldValue(&ir.InlineBool, value)
	return ir
}

// Hidden hides the field from the form. When enabled, no content will be rendered for this field. See Visible for the inverse.
func (ir *RadioResolvable[T, Val]) Hidden() *RadioResolvable[T, Val] {
	tools.SetFieldValue(&ir.HiddenBool, true)
	return ir
}

// HiddenFn is a callback wrapper for Hidden
func (ir *RadioResolvable[T, Val]) HiddenFn(value func(ctx *ctxForm.Field[T]) bool) *RadioResolvable[T, Val] {
	tools.SetFieldValue(&ir.HiddenBool, value)
	return ir
}

// Visible makes the field visible. By default, all fields are visible. See Hidden for the inverse.
func (ir *RadioResolvable[T, Val]) Visible(con ...bool) *RadioResolvable[T, Val] {
	if len(con) > 0 {
		tools.SetFieldValue(&ir.HiddenBool, !con[0])
		return ir
	}
	tools.SetFieldValue(&ir.HiddenBool, false)
	return ir
}

// VisibleFn is a callback wrapper for Visible
func (ir *RadioResolvable[T, Val]) VisibleFn(value func(ctx *ctxForm.Field[T]) bool) *RadioResolvable[T, Val] {
	tools.SetFieldValue(&ir.HiddenBool, func(ctx *ctxForm.Field[T]) bool {
		return !value(ctx)
	})
	return ir
}

// ExactLength validates that the field value is exactly the given length.
func (ir *RadioResolvable[T, Val]) ExactLength(length int) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ExactLength(length))
	return ir
}

// LengthBetween validates that the field value length is between min and max (inclusive).
func (ir *RadioResolvable[T, Val]) LengthBetween(min, max int) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LengthBetween(min, max))
	return ir
}

func (ir *RadioResolvable[T, Val]) NoImplicitRules() *RadioResolvable[T, Val] {
	ir.ImplicitRulesBool = false
	return ir
}

func (r *RadioResolvable[T, Val]) RequiredWith(fields ...string) *RadioResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.RequiredWith(fields))
	return r
}

// TODO - update with typing conversions!
func (ir *RadioResolvable[T, Val]) In(allowed ...string) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.In(allowed))
	return ir
}

// MinLength validates that the field value is at least the given length.
func (ir *RadioResolvable[T, Val]) MinLength(length int) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.MinLength(length))
	return ir
}

// Rules //
// Rules allows you to provide a list of validation rules to run on your field.
func (r *RadioResolvable[T, Val]) Rules(fns ...*rules.Rule) *RadioResolvable[T, Val] {
	r.ValidationRulesArr = fns
	return r
}

func (ir *RadioResolvable[T, Val]) CustomArrRules(rs ...rules.CustomArrValidationCallback[T]) *RadioResolvable[T, Val] {
	var customRules []*rules.CustomRule[T]
	for _, r := range rs {
		customRules = append(customRules, rules.CustomArr[T](r))
	}
	ir.CustomValidationRulesArr = customRules
	return ir
}

// MaxLength validates that the field value does not exceed the given length.
func (ir *RadioResolvable[T, Val]) MaxLength(length int) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.MaxLength(length))
	return ir
}

func (ir *RadioResolvable[T, Val]) CustomRules(rs ...rules.CustomValidationCallback[T]) *RadioResolvable[T, Val] {
	var customRules []*rules.CustomRule[T]
	for _, r := range rs {
		customRules = append(customRules, rules.Custom[T](r))
	}
	ir.CustomValidationRulesArr = customRules
	return ir
}

// Required is an alias for the Required Rule (RuleRequired). This will make your field required and mark it with a red asterisk.
func (r *RadioResolvable[T, Val]) Required() *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.RequiredBool, true)
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Required())
	return r
}

func (r *RadioResolvable[T, Val]) RequiredIf(field string, equals []string) *RadioResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.RequiredIf(field, equals))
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

func (ir *RadioResolvable[T, Val]) Same(other string) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Same(other))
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

// ArrayCount validates that the array has exactly the given number of elements.
func (ir *RadioResolvable[T, Val]) ArrayCount(count int) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayCount(count))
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

func (ir *RadioResolvable[T, Val]) ArrayContains(needle string) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayContains(needle))
	return ir
}

// END GENERATED METHODS
