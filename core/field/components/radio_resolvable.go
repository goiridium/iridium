package components

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/blocks/bfield"
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/field/fieldUtil"
	"github.com/goiridium/iridium/core/types"

	"github.com/goiridium/iridium/bootstrap"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/rules"
	"github.com/goiridium/iridium/core/tools"
)

type RadioResolvable[T core.Model, Val types.Value] struct {
	*field.BaseFormFieldResolvable[T]
	*bfield.RadioBlockResolvable[*ctxForm.Field[T]]
}

func NewRadioResolvable[T core.Model, Val types.Value](name string) *RadioResolvable[T, Val] {
	registerRadio[T, Val]()
	return &RadioResolvable[T, Val]{
		BaseFormFieldResolvable: field.NewBaseFormFieldResolvable[T](name),
		RadioBlockResolvable:    bfield.NewRadioBlockResolvable[*ctxForm.Field[T]](),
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
	tools.SetFieldValue(&r.DescriptionsArr, fn)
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

// Multiple turns the radio group into a multi-select (rendered as checkboxes).
func (r *RadioResolvable[T, Val]) Multiple() *RadioResolvable[T, []string] {
	tools.SetFieldValue(&r.MultipleBool, true)
	registerRadio[T, []string]()
	return cloneRadioResolvable[T, Val, []string](r)
}

// MultipleFn is the per-request variant of Multiple: the group takes several
// values (rendered as checkboxes) while fn returns true. Its value is a
// []string either way, so typed callbacks (AfterStateUpdated, DefaultValue,
// ctx.Get[T]) see every selection; set them after MultipleFn.
func (r *RadioResolvable[T, Val]) MultipleFn(fn func(ctx *ctxForm.Field[T]) bool) *RadioResolvable[T, []string] {
	tools.SetFieldValue(&r.MultipleBool, fn)
	registerRadio[T, []string]()
	return cloneRadioResolvable[T, Val, []string](r)
}

func cloneRadioResolvable[T core.Model, From types.Value, To types.Value](r *RadioResolvable[T, From]) *RadioResolvable[T, To] {
	return &RadioResolvable[T, To]{
		BaseFormFieldResolvable: r.BaseFormFieldResolvable.Copy(),
		RadioBlockResolvable:    r.RadioBlockResolvable.Clone(),
	}
}

func (r *RadioResolvable[T, Val]) Copy() field.IFormFieldResolvable[T] {
	return &RadioResolvable[T, Val]{
		BaseFormFieldResolvable: r.BaseFormFieldResolvable.Copy(),
		RadioBlockResolvable:    r.RadioBlockResolvable.Clone(),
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

// LiveOnBlur makes this field live, as Live does, but a text field sends its change once, when the user leaves it,
// instead of while they type. A toggle, select or picker sends each change as it is made either way.
func (r *RadioResolvable[T, Val]) LiveOnBlur() *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, true)
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveOnBlurBool, true)
	return r
}

// LiveOnBlurFn is a callback wrapper for LiveOnBlur: the field is live on blur when it returns true, and not live
// otherwise.
func (r *RadioResolvable[T, Val]) LiveOnBlurFn(value func(ctx *ctxForm.Field[T]) bool) *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, value)
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveOnBlurBool, value)
	return r
}

// Broadcast emits client-side field-change events for this field.
func (r *RadioResolvable[T, Val]) Broadcast() *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.BroadcastBool, true)
	return r
}

// BroadcastFn is a callback wrapper for Broadcast.
func (r *RadioResolvable[T, Val]) BroadcastFn(value func(ctx *ctxForm.Field[T]) bool) *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.BroadcastBool, value)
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

// HideRequired hides the required indicator without changing validation.
func (r *RadioResolvable[T, Val]) HideRequired() *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.HideRequiredBool, true)
	return r
}

// HideRequiredFn is a callback wrapper for HideRequired.
func (r *RadioResolvable[T, Val]) HideRequiredFn(fn func(ctx *ctxForm.Field[T]) bool) *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.HideRequiredBool, fn)
	return r
}

// DefaultValue allows you to set a default value for your field.
func (r *RadioResolvable[T, Val]) DefaultValue(value Val) *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.DefaultValueArr, fieldUtil.DefaultValueFnTypeConverter(func(ctx *ctxForm.Field[T]) Val {
		return value
	}))
	return r
}

// DefaultValueFn is a callback wrapper for DefaultValue
func (r *RadioResolvable[T, Val]) DefaultValueFn(fn func(ctx *ctxForm.Field[T]) Val) *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.DefaultValueArr, fieldUtil.DefaultValueFnTypeConverter(fn))
	return r
}

// Disabled allows you to disable your field. Disabled fields still travel with
// the form state during HTMX requests, but they skip validation and are not
// dehydrated into the model.
func (r *RadioResolvable[T, Val]) Disabled() *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.DisabledBool, true)
	return r
}

// DisabledFn is a callback wrapper for Disabled
func (r *RadioResolvable[T, Val]) DisabledFn(value func(ctx *ctxForm.Field[T]) bool) *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.DisabledBool, value)
	return r
}

// ReadOnly keeps the field in the form state while preventing normal browser
// edits. Readonly fields skip validation and only update the model when
// Dehydrated is also enabled.
func (r *RadioResolvable[T, Val]) ReadOnly() *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.ReadOnlyBool, true)
	return r
}

// ReadOnlyFn is a callback wrapper for ReadOnly
func (r *RadioResolvable[T, Val]) ReadOnlyFn(value func(ctx *ctxForm.Field[T]) bool) *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.ReadOnlyBool, value)
	return r
}

// Dehydrated allows a readonly field to write its current form-state value
// back into the model. Its rules still run while it is read-only, since that
// value is saved.
func (r *RadioResolvable[T, Val]) Dehydrated() *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.DehydratedBool, true)
	return r
}

// DehydratedFn is a callback wrapper for Dehydrated.
func (r *RadioResolvable[T, Val]) DehydratedFn(value func(ctx *ctxForm.Field[T]) bool) *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.DehydratedBool, value)
	return r
}

// ColumnSpanFixed allows you to set a fixed column span for your field independent of the screen size.
func (r *RadioResolvable[T, Val]) ColumnSpanFixed(spans int) *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.ColumnSpanMap, fieldUtil.ColumnSpanFixed(spans))
	return r
}

// ColumnSpanFixedFn is a callback wrapper for ColumnSpanFixed
func (i *RadioResolvable[T, Val]) ColumnSpanFixedFn(spans func(ctx *ctxForm.Field[T]) int) *RadioResolvable[T, Val] {
	tools.SetFieldValue(&i.ColumnSpanMap, func(ctx *ctxForm.Field[T]) map[string]int {
		return fieldUtil.ColumnSpanFixed(spans(ctx))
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

// ColumnSpanFullFn is a callback wrapper for ColumnSpanFull: the field spans the whole grid when it returns true, and
// one column otherwise.
func (r *RadioResolvable[T, Val]) ColumnSpanFullFn(full func(ctx *ctxForm.Field[T]) bool) *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.ColumnSpanMap, fieldUtil.ColumnSpanFullWhen(full))
	return r
}

// Attributes allows you to provide custom attributes applied inline to your field's <input/> element. On a Live
// field they win over the live attributes Iridium adds (hx-trigger, say), so you can change how it refreshes. A
// class joins the element's own classes.
func (r *RadioResolvable[T, Val]) Attributes(attributes templ.Attributes) *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

// AttributesFn is a callback wrapper for Attributes
func (r *RadioResolvable[T, Val]) AttributesFn(attributes func(ctx *ctxForm.Field[T]) templ.Attributes) *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

// FormatStateUsing formats this field's rendered state each time it resolves.
// It is presentation-only and does not mutate the form's submitted data.
func (r *RadioResolvable[T, Val]) FormatStateUsing(fn func(state Val, ctx *ctxForm.Field[T]) (Val, error)) *RadioResolvable[T, Val] {
	r.FormatStateUsingFn = fieldUtil.FieldStateTypeConverter(fn)
	return r
}

// FormatStateUsingArr works like FormatStateUsing without type casting.
func (r *RadioResolvable[T, Val]) FormatStateUsingArr(fn func(state []string, ctx *ctxForm.Field[T]) ([]string, error)) *RadioResolvable[T, Val] {
	r.FormatStateUsingFn = fn
	return r
}

// MutateStateBeforeValidate allows you to modify the field's state on inital form load.
func (r *RadioResolvable[T, Val]) MutateStateBeforeFill(fn func(state Val, ctx *ctxForm.Field[T]) (Val, error)) *RadioResolvable[T, Val] {
	r.MutateStateBeforeFillFn = fieldUtil.FieldStateTypeConverter(fn)
	return r
}

// MutateStateBeforeValidate allows you to modify the field's state prior to running validation Rules.
func (r *RadioResolvable[T, Val]) MutateStateBeforeValidate(fn func(state Val, ctx *ctxForm.Field[T]) (Val, error)) *RadioResolvable[T, Val] {
	r.MutateStateBeforeValidateFn = fieldUtil.FieldStateTypeConverter(fn)
	return r
}

// AfterStateUpdated is a callback that runs after the field's state has been updated. This will run directly if a user
// changes the field value if you applied the Live callback. Updating another field's value using the field 'Set'
// method will run the updated fields AfterStateUpdated callback, but not its rules: they run when the form is
// validated.
func (r *RadioResolvable[T, Val]) AfterStateUpdated(fn func(state Val, ctx *ctxForm.Field[T]) (Val, error)) *RadioResolvable[T, Val] {
	r.AfterStateUpdatedFn = fieldUtil.FieldStateTypeConverter(fn)
	return r
}

// CheckValueState returns an error when state can't be read as the field's value type (Val); ctx.Set refuses
// such a value.
func (r *RadioResolvable[T, Val]) CheckValueState(state []string, ctx *ctxForm.Field[T]) error {
	_, err := ctxForm.ParseState[Val](ctx, state)
	return err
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

// ExactLength fails if any non-empty value is not exactly length runes.
func (ir *RadioResolvable[T, Val]) ExactLength(length int) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ExactLength(length))
	return ir
}

// ExactLengthFn is the dynamic variant of ExactLength; resolves the required length per request.
func (ir *RadioResolvable[T, Val]) ExactLengthFn(fn func(ctx *ctxForm.Field[T]) (length int, run bool)) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ExactLengthFn(field.AdaptRuleArgs2[T, int, bool](fn)))
	return ir
}

// In fails if any non-empty value is not in the allowed set.
func (ir *RadioResolvable[T, Val]) In(allowed ...string) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.In(allowed))
	return ir
}

// InFn is the dynamic variant of In; resolves the allowed set and run flag per request.
func (ir *RadioResolvable[T, Val]) InFn(fn func(ctx *ctxForm.Field[T]) (allowed []string, run bool)) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.InFn(field.AdaptRuleArgs2[T, []string, bool](fn)))
	return ir
}

// Is fails if the submitted values differ from expected — useful for asserting a readonly field was not tampered with.
func (ir *RadioResolvable[T, Val]) Is(expected []string) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Is(expected))
	return ir
}

// IsFn is the dynamic variant of Is; resolves the expected values per request.
func (ir *RadioResolvable[T, Val]) IsFn(fn func(ctx *ctxForm.Field[T]) (expected []string, run bool)) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.IsFn(field.AdaptRuleArgs2[T, []string, bool](fn)))
	return ir
}

// LengthBetween fails if any non-empty value's rune count is outside [min, max].
func (ir *RadioResolvable[T, Val]) LengthBetween(min, max int) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LengthBetween(min, max))
	return ir
}

// LengthBetweenFn is the dynamic variant of LengthBetween; resolves min and max per request.
func (ir *RadioResolvable[T, Val]) LengthBetweenFn(fn func(ctx *ctxForm.Field[T]) (min, max int, run bool)) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LengthBetweenFn(field.AdaptRuleArgs3[T, int, int, bool](fn)))
	return ir
}

// MaxLength fails if any non-empty value exceeds length runes.
func (ir *RadioResolvable[T, Val]) MaxLength(length int) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.MaxLength(length))
	return ir
}

// MaxLengthFn is the dynamic variant of MaxLength; resolves the limit per request.
func (ir *RadioResolvable[T, Val]) MaxLengthFn(fn func(ctx *ctxForm.Field[T]) (length int, run bool)) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.MaxLengthFn(field.AdaptRuleArgs2[T, int, bool](fn)))
	return ir
}

// MinLength fails if any non-empty value is shorter than length runes.
func (ir *RadioResolvable[T, Val]) MinLength(length int) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.MinLength(length))
	return ir
}

// MinLengthFn is the dynamic variant of MinLength; resolves the minimum per request.
func (ir *RadioResolvable[T, Val]) MinLengthFn(fn func(ctx *ctxForm.Field[T]) (length int, run bool)) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.MinLengthFn(field.AdaptRuleArgs2[T, int, bool](fn)))
	return ir
}

// NoImplicitRules disables the validation rules this field adds on its own
// (its type's, such as an email input's, and those of limits such as
// MaxLength), wherever it is called in the chain.
func (ir *RadioResolvable[T, Val]) NoImplicitRules() *RadioResolvable[T, Val] {
	ir.ImplicitRulesBool = false
	return ir
}

// NotIn fails if any non-empty value appears in the disallowed set.
func (ir *RadioResolvable[T, Val]) NotIn(disallowed ...string) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NotIn(disallowed))
	return ir
}

// NotInFn is the dynamic variant of NotIn; resolves the disallowed set and run flag per request.
func (ir *RadioResolvable[T, Val]) NotInFn(fn func(ctx *ctxForm.Field[T]) (disallowed []string, run bool)) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NotInFn(field.AdaptRuleArgs2[T, []string, bool](fn)))
	return ir
}

// Prohibited fails if any non-empty value is submitted for this field.
func (r *RadioResolvable[T, Val]) Prohibited() *RadioResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Prohibited())
	return r
}

// ProhibitedFn runs Prohibited only when the callback returns true.
func (r *RadioResolvable[T, Val]) ProhibitedFn(fn func(ctx *ctxForm.Field[T]) bool) *RadioResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Prohibited()))
	return r
}

// Prohibits fails if this field has a value and the named other field also has a value.
func (r *RadioResolvable[T, Val]) Prohibits(other string) *RadioResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Prohibits(other))
	return r
}

// ProhibitsFn is the dynamic variant of Prohibits; resolves the other field name per request.
func (r *RadioResolvable[T, Val]) ProhibitsFn(fn func(ctx *ctxForm.Field[T]) (other string, run bool)) *RadioResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.ProhibitsFn(field.AdaptRuleArgs2[T, string, bool](fn)))
	return r
}

// Required marks this field as required and fails if no non-blank value is submitted.
// Also shows a red asterisk indicator on the field label.
func (r *RadioResolvable[T, Val]) Required() *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.RequiredBool, true)
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Required())
	return r
}

// RequiredFn conditionally marks the field required based on the callback's return value.
// Drives both the asterisk indicator and the validation rule per request.
func (r *RadioResolvable[T, Val]) RequiredFn(fn func(ctx *ctxForm.Field[T]) bool) *RadioResolvable[T, Val] {
	tools.SetFieldValue(&r.RequiredBool, fn)
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Required()))
	return r
}

// Rules adds validation rules to run against this field's value, after the
// rules set so far (Required, Email, earlier Rules calls, ...).
func (r *RadioResolvable[T, Val]) Rules(fns ...*rules.Rule) *RadioResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, fns...)
	return r
}

// RulesFn computes this field's full rule set per request — the dynamic counterpart of Rules(...).
func (r *RadioResolvable[T, Val]) RulesFn(fn func(ctx *ctxForm.Field[T]) []*rules.Rule) *RadioResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Dynamic(field.AdaptRuleCtx[T, []*rules.Rule](fn)))
	return r
}

// Same fails if this field's values do not exactly match the values of the named other field.
func (ir *RadioResolvable[T, Val]) Same(other string) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Same(other))
	return ir
}

// SameFn is the dynamic variant of Same; resolves the other field name per request.
func (ir *RadioResolvable[T, Val]) SameFn(fn func(ctx *ctxForm.Field[T]) (other string, run bool)) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.SameFn(field.AdaptRuleArgs2[T, string, bool](fn)))
	return ir
}

// Single fails if more than one value is provided.
func (ir *RadioResolvable[T, Val]) Single() *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Single())
	return ir
}

// SingleFn runs Single only when the callback returns true.
func (ir *RadioResolvable[T, Val]) SingleFn(fn func(ctx *ctxForm.Field[T]) bool) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Single()))
	return ir
}

// ValidateFn adds a custom validator to this field. The text of the error it
// returns is shown to the user under the field, as it is, so log an internal
// failure and return rules.NewValidationError with a message written for the
// user (docs/forms.md, "A rule's error text is shown to the user").
func (ir *RadioResolvable[T, Val]) ValidateFn(fn rules.CustomValidationCallback[T]) *RadioResolvable[T, Val] {
	ir.CustomValidationRulesArr = append(ir.CustomValidationRulesArr, rules.Custom[T](fn))
	return ir
}

// ArrayContains fails if the value slice does not contain needle at least once.
func (ir *RadioResolvable[T, Val]) ArrayContains(needle string) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayContains(needle))
	return ir
}

// ArrayContainsFn is the dynamic variant of ArrayContains; resolves the needle per request.
func (ir *RadioResolvable[T, Val]) ArrayContainsFn(fn func(ctx *ctxForm.Field[T]) (needle string, run bool)) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayContainsFn(field.AdaptRuleArgs2[T, string, bool](fn)))
	return ir
}

// ArrayCount fails if the number of items in the slice is not exactly count.
func (ir *RadioResolvable[T, Val]) ArrayCount(count int) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayCount(count))
	return ir
}

// ArrayCountFn is the dynamic variant of ArrayCount; resolves the required count per request.
func (ir *RadioResolvable[T, Val]) ArrayCountFn(fn func(ctx *ctxForm.Field[T]) (count int, run bool)) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayCountFn(field.AdaptRuleArgs2[T, int, bool](fn)))
	return ir
}

// ArrayCountBetween fails if the number of non-empty items is outside [min, max].
func (ir *RadioResolvable[T, Val]) ArrayCountBetween(min, max int) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayCountBetween(min, max))
	return ir
}

// ArrayCountBetweenFn is the dynamic variant of ArrayCountBetween; resolves min and max per request.
func (ir *RadioResolvable[T, Val]) ArrayCountBetweenFn(fn func(ctx *ctxForm.Field[T]) (min, max int, run bool)) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayCountBetweenFn(field.AdaptRuleArgs3[T, int, int, bool](fn)))
	return ir
}

// ArrayDistinct fails if any two non-empty items in the slice are equal after trimming.
func (ir *RadioResolvable[T, Val]) ArrayDistinct() *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayDistinct())
	return ir
}

// ArrayDistinctFn runs ArrayDistinct only when the callback returns true.
func (ir *RadioResolvable[T, Val]) ArrayDistinctFn(fn func(ctx *ctxForm.Field[T]) bool) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.ArrayDistinct()))
	return ir
}

// ArrayDoesntContain fails if the value slice contains needle anywhere.
func (ir *RadioResolvable[T, Val]) ArrayDoesntContain(needle string) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayDoesntContain(needle))
	return ir
}

// ArrayDoesntContainFn is the dynamic variant of ArrayDoesntContain; resolves the needle per request.
func (ir *RadioResolvable[T, Val]) ArrayDoesntContainFn(fn func(ctx *ctxForm.Field[T]) (needle string, run bool)) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayDoesntContainFn(field.AdaptRuleArgs2[T, string, bool](fn)))
	return ir
}

// ArrayMaxCount fails if more than max non-empty items are present.
func (ir *RadioResolvable[T, Val]) ArrayMaxCount(max int) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayMaxCount(max))
	return ir
}

// ArrayMaxCountFn is the dynamic variant of ArrayMaxCount; resolves the maximum per request.
func (ir *RadioResolvable[T, Val]) ArrayMaxCountFn(fn func(ctx *ctxForm.Field[T]) (max int, run bool)) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayMaxCountFn(field.AdaptRuleArgs2[T, int, bool](fn)))
	return ir
}

// ArrayMinCount fails if fewer than min non-empty items are present.
func (ir *RadioResolvable[T, Val]) ArrayMinCount(min int) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayMinCount(min))
	return ir
}

// ArrayMinCountFn is the dynamic variant of ArrayMinCount; resolves the minimum per request.
func (ir *RadioResolvable[T, Val]) ArrayMinCountFn(fn func(ctx *ctxForm.Field[T]) (min int, run bool)) *RadioResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayMinCountFn(field.AdaptRuleArgs2[T, int, bool](fn)))
	return ir
}

// END GENERATED METHODS
