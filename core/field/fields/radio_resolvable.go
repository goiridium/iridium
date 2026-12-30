package fields

import (
	"time"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/blocks/bfield"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/field/fieldutil"
	"github.com/goiridium/iridium/core/types"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/rules"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/internal/registry"
)

type RadioResolvable[T core.Model] struct {
	*field.BaseFormFieldResolvable[T]
	*bfield.RadioBlockResolvable[*ctxform.Field[T]]
}

func NewRadio[T core.Model](name string) *RadioResolvable[T] {
	registerRadio[T]()
	return &RadioResolvable[T]{
		BaseFormFieldResolvable: field.NewBaseFormFieldResolvable[T](name),
		RadioBlockResolvable:    bfield.NewRadioBlockResolvable[*ctxform.Field[T]](),
	}
}

// Grouped applies a visual grouping to each radio option (places it inside a bordered area). It is a purely cosmetic change.
func (r *RadioResolvable[T]) Grouped(on ...bool) *RadioResolvable[T] {
	tools.SetFieldValue(&r.GroupedBool, len(on) == 0 || on[0])
	return r
}

// GroupedFn is a callback alias for Grouped
func (r *RadioResolvable[T]) GroupedFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *RadioResolvable[T] {
	tools.SetFieldValue(&r.GroupedBool, fn)
	return r
}

// Descriptions accepts a string -> string map used to provide per-option descriptions for each radio option. The key of the map
// must match the key of the option.
func (r *RadioResolvable[T]) Descriptions(descriptions map[string]string) *RadioResolvable[T] {
	tools.SetFieldValue(&r.DescriptionsArr, descriptions)
	return r
}

// DescriptionsFn is a callback alias for Description
func (r *RadioResolvable[T]) DescriptionsFn(fn func(ctx *ctxform.Field[T]) (map[string]string, error)) *RadioResolvable[T] {
	tools.SetFieldValue(&r.DescriptionsArr, fn)
	return r
}

// Options accepts a list of pairs string -> string, to both specify the options for the radio input and their order.
func (r *RadioResolvable[T]) Options(options []collections.Pair[string, string]) *RadioResolvable[T] {
	col := collections.NewOrderedMapFromPairs(options)
	tools.SetFieldValue(&r.OptionsArr, col)
	return r
}

// OptionsFn is a callback alias for Options
func (r *RadioResolvable[T]) OptionsFn(fn func(ctx *ctxform.Field[T]) ([]collections.Pair[string, string], error)) *RadioResolvable[T] {
	tools.SetFieldValue(&r.OptionsArr, func(ctx *ctxform.Field[T]) (collections.IOrderedMap[string, string], error) {
		pairs, err := fn(ctx)
		if err != nil {
			return nil, err
		}
		return collections.NewOrderedMapFromPairs(pairs), nil
	})
	return r
}

// OptionsUnordered accepts a string -> string map of options for the radio input. The order of options is not guaranteed since the insertion order is not preserved in go maps.
func (r *RadioResolvable[T]) OptionsUnordered(options map[string]string) *RadioResolvable[T] {
	tools.SetFieldValue(&r.OptionsArr, collections.NewUnorderedMap(options))
	return r
}

// OptionsUnorderedFn is a callback alias for OptionsUnordered
func (r *RadioResolvable[T]) OptionsUnorderedFn(fn func(ctx *ctxform.Field[T]) (map[string]string, error)) *RadioResolvable[T] {
	tools.SetFieldValue(&r.OptionsArr, func(ctx *ctxform.Field[T]) (collections.IOrderedMap[string, string], error) {
		options, err := fn(ctx)
		if err != nil {
			return nil, err
		}
		return collections.NewUnorderedMap(options), nil
	})
	return r
}

// Multiple turns the radio group into a multi-select (rendered as checkboxes).
func (r *RadioResolvable[T]) Multiple() *RadioResolvable[T] {
	tools.SetFieldValue(&r.MultipleBool, true)
	r.FieldNode().HoldsMany()
	return r
}

// MultipleFn is the per-request variant of Multiple: the group takes several
// values (rendered as checkboxes) while fn returns true. An As callback
// (AfterStateUpdatedAs, DefaultValueAs, or ctx.GetAs) that takes a []string sees
// every selection either way.
func (r *RadioResolvable[T]) MultipleFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *RadioResolvable[T] {
	tools.SetFieldValue(&r.MultipleBool, fn)
	r.FieldNode().HoldsMany()
	return r
}

func cloneRadioResolvable[T core.Model](r *RadioResolvable[T]) *RadioResolvable[T] {
	return &RadioResolvable[T]{
		BaseFormFieldResolvable: r.BaseFormFieldResolvable.Copy(),
		RadioBlockResolvable:    r.RadioBlockResolvable.Clone(),
	}
}

func (r *RadioResolvable[T]) Copy() field.IFormFieldResolvable[T] {
	return &RadioResolvable[T]{
		BaseFormFieldResolvable: r.BaseFormFieldResolvable.Copy(),
		RadioBlockResolvable:    r.RadioBlockResolvable.Clone(),
	}
}

func (r *RadioResolvable[T]) Resolve(ctx *ctxform.Field[T]) field.IField {
	return registry.MustResolveConcreteWithContext[*RadioResolvable[T], *RadioConcrete, *ctxform.Field[T]](
		ctx, resolvers.RadioResolver, r,
	)
}

// GENERATED METHODS - DO NOT EDIT MANUALLY
// Generated by: go run internal/cmd/genbuilders/main.go
// To regenerate: go generate ./...

func (r *RadioResolvable[T]) Relationship(relation field.Relationship) *RadioResolvable[T] {
	r.RelationshipObj = relation
	return r
}

// Live make changes to this field trigger a server request to run your field's validation and AfterStateUpdated functions.
func (r *RadioResolvable[T]) Live(on ...bool) *RadioResolvable[T] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, len(on) == 0 || on[0])
	return r
}

// LiveFn is a callback wrapper for Live
func (r *RadioResolvable[T]) LiveFn(value func(ctx *ctxform.Field[T]) (bool, error)) *RadioResolvable[T] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, value)
	return r
}

// LiveOnBlur makes this field live, as Live does, but a text field sends its change once, when the user leaves it,
// instead of while they type. A toggle, select or picker sends each change as it is made either way.
// LiveOnBlur(false) makes the field not live, as LiveOnBlurFn does when it returns false.
func (r *RadioResolvable[T]) LiveOnBlur(on ...bool) *RadioResolvable[T] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, len(on) == 0 || on[0])
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveOnBlurBool, len(on) == 0 || on[0])
	return r
}

// LiveOnBlurFn is a callback wrapper for LiveOnBlur: the field is live on blur when it returns true, and not live
// otherwise.
func (r *RadioResolvable[T]) LiveOnBlurFn(value func(ctx *ctxform.Field[T]) (bool, error)) *RadioResolvable[T] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, value)
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveOnBlurBool, value)
	return r
}

// Broadcast emits client-side field-change events for this field.
func (r *RadioResolvable[T]) Broadcast(on ...bool) *RadioResolvable[T] {
	tools.SetFieldValue(&r.BroadcastBool, len(on) == 0 || on[0])
	return r
}

// BroadcastFn is a callback wrapper for Broadcast.
func (r *RadioResolvable[T]) BroadcastFn(value func(ctx *ctxform.Field[T]) (bool, error)) *RadioResolvable[T] {
	tools.SetFieldValue(&r.BroadcastBool, value)
	return r
}

// Debounce waits d after the last change before a Live field sends it, so a text field doesn't send a request
// per keystroke.
func (r *RadioResolvable[T]) Debounce(d time.Duration) *RadioResolvable[T] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.DebounceMsInt, uint(max(tools.Milliseconds(d), 0)))
	return r
}

// DebounceFn is a callback wrapper for Debounce
func (r *RadioResolvable[T]) DebounceFn(fn func(ctx *ctxform.Field[T]) (time.Duration, error)) *RadioResolvable[T] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.DebounceMsInt, func(ctx *ctxform.Field[T]) (uint, error) {
		d, err := fn(ctx)
		return uint(max(tools.Milliseconds(d), 0)), err
	})
	return r
}

// Label sets the field's label. Without one, the label is the field's name in
// words: "First name" for FirstName, "City" for Address.City.
func (r *RadioResolvable[T]) Label(label string) *RadioResolvable[T] {
	tools.SetFieldValue(&r.LabelStr, label)
	return r
}

// LabelFn is a callback wrapper for Label
func (r *RadioResolvable[T]) LabelFn(label func(ctx *ctxform.Field[T]) (string, error)) *RadioResolvable[T] {
	tools.SetFieldValue(&r.LabelStr, label)
	return r
}

// Tooltip is a method to set the tooltip for a particular field
func (r *RadioResolvable[T]) Tooltip(tip string) *RadioResolvable[T] {
	tools.SetFieldValue(&r.TooltipStr, tip)
	return r
}

// TooltipFn is a callback alias for Tooltip
func (r *RadioResolvable[T]) TooltipFn(fn func(ctx *ctxform.Field[T]) (string, error)) *RadioResolvable[T] {
	tools.SetFieldValue(&r.TooltipStr, fn)
	return r
}

// Description is a method to set the description for a particular field
func (r *RadioResolvable[T]) Description(description string) *RadioResolvable[T] {
	tools.SetFieldValue(&r.DescriptionStr, description)
	return r
}

// DescriptionFn is a callback alias for Description
func (r *RadioResolvable[T]) DescriptionFn(fn func(ctx *ctxform.Field[T]) (string, error)) *RadioResolvable[T] {
	tools.SetFieldValue(&r.DescriptionStr, fn)
	return r
}

// HideRequired hides the required indicator without changing validation.
func (r *RadioResolvable[T]) HideRequired(on ...bool) *RadioResolvable[T] {
	tools.SetFieldValue(&r.HideRequiredBool, len(on) == 0 || on[0])
	return r
}

// HideRequiredFn is a callback wrapper for HideRequired.
func (r *RadioResolvable[T]) HideRequiredFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *RadioResolvable[T] {
	tools.SetFieldValue(&r.HideRequiredBool, fn)
	return r
}

// DefaultValue allows you to set a default value for your field.
func (r *RadioResolvable[T]) DefaultValue(value string) *RadioResolvable[T] {
	field.NoteStateType[T, string](r.FieldNode(), "DefaultValue")
	tools.SetFieldValue(&r.DefaultValueArr, fieldutil.DefaultValueFnTypeConverter(func(ctx *ctxform.Field[T]) (string, error) {
		return value, nil
	}))
	return r
}

// DefaultValueAs is DefaultValue for a state read as another type S, which the argument names: a
// number on an Integer() input, a []string on a Multiple() field. A form's
// Schema refuses a type the field can't hold.
func (r *RadioResolvable[T]) DefaultValueAs[S types.Value](value S) *RadioResolvable[T] {
	field.NoteStateType[T, S](r.FieldNode(), "DefaultValueAs")
	tools.SetFieldValue(&r.DefaultValueArr, fieldutil.DefaultValueFnTypeConverter(func(ctx *ctxform.Field[T]) (S, error) {
		return value, nil
	}))
	return r
}

// DefaultValueFn is a callback wrapper for DefaultValue
func (r *RadioResolvable[T]) DefaultValueFn(fn func(ctx *ctxform.Field[T]) (string, error)) *RadioResolvable[T] {
	field.NoteStateType[T, string](r.FieldNode(), "DefaultValueFn")
	tools.SetFieldValue(&r.DefaultValueArr, fieldutil.DefaultValueFnTypeConverter(fn))
	return r
}

// DefaultValueFnAs is DefaultValueFn for a state read as another type S, which the argument names: a
// number on an Integer() input, a []string on a Multiple() field. A form's
// Schema refuses a type the field can't hold.
func (r *RadioResolvable[T]) DefaultValueFnAs[S types.Value](fn func(ctx *ctxform.Field[T]) (S, error)) *RadioResolvable[T] {
	field.NoteStateType[T, S](r.FieldNode(), "DefaultValueFnAs")
	tools.SetFieldValue(&r.DefaultValueArr, fieldutil.DefaultValueFnTypeConverter(fn))
	return r
}

// Disabled allows you to disable your field. Disabled fields still travel with
// the form state during HTMX requests, but they skip validation and are not
// dehydrated into the model.
func (r *RadioResolvable[T]) Disabled(on ...bool) *RadioResolvable[T] {
	tools.SetFieldValue(&r.DisabledBool, len(on) == 0 || on[0])
	return r
}

// DisabledFn is a callback wrapper for Disabled
func (r *RadioResolvable[T]) DisabledFn(value func(ctx *ctxform.Field[T]) (bool, error)) *RadioResolvable[T] {
	tools.SetFieldValue(&r.DisabledBool, value)
	return r
}

// ReadOnly keeps the field in the form state while preventing normal browser
// edits. Readonly fields skip validation and only update the model when
// Dehydrated is also enabled.
func (r *RadioResolvable[T]) ReadOnly(on ...bool) *RadioResolvable[T] {
	tools.SetFieldValue(&r.ReadOnlyBool, len(on) == 0 || on[0])
	return r
}

// ReadOnlyFn is a callback wrapper for ReadOnly
func (r *RadioResolvable[T]) ReadOnlyFn(value func(ctx *ctxform.Field[T]) (bool, error)) *RadioResolvable[T] {
	tools.SetFieldValue(&r.ReadOnlyBool, value)
	return r
}

// Dehydrated allows a readonly field to write its current form-state value
// back into the model. Its rules still run while it is read-only, since that
// value is saved.
func (r *RadioResolvable[T]) Dehydrated(on ...bool) *RadioResolvable[T] {
	tools.SetFieldValue(&r.DehydratedBool, len(on) == 0 || on[0])
	return r
}

// DehydratedFn is a callback wrapper for Dehydrated.
func (r *RadioResolvable[T]) DehydratedFn(value func(ctx *ctxform.Field[T]) (bool, error)) *RadioResolvable[T] {
	tools.SetFieldValue(&r.DehydratedBool, value)
	return r
}

// ColumnSpanFixed allows you to set a fixed column span for your field independent of the screen size.
func (r *RadioResolvable[T]) ColumnSpanFixed(spans int) *RadioResolvable[T] {
	tools.SetFieldValue(&r.ColumnSpanMap, fieldutil.ColumnSpanFixed(spans))
	return r
}

// ColumnSpanFixedFn is a callback wrapper for ColumnSpanFixed
func (i *RadioResolvable[T]) ColumnSpanFixedFn(spans func(ctx *ctxform.Field[T]) (int, error)) *RadioResolvable[T] {
	tools.SetFieldValue(&i.ColumnSpanMap, tools.MapFn(spans, fieldutil.ColumnSpanFixed))
	return i
}

// ColumnSpan allows you to provide a map of column spans for different screen sizes. This is based on tailwind breakpoints.
// Example: ColumnSpan(map[string]int{"xs": 2, "sm": 4, "md": 6 "lg": 8, "xl": 10})
func (r *RadioResolvable[T]) ColumnSpan(spans map[string]int) *RadioResolvable[T] {
	tools.SetFieldValue(&r.ColumnSpanMap, spans)
	return r
}

// ColumnSpanFn is a callback wrapper for ColumnSpan
func (r *RadioResolvable[T]) ColumnSpanFn(spans func(ctx *ctxform.Field[T]) (map[string]int, error)) *RadioResolvable[T] {
	tools.SetFieldValue(&r.ColumnSpanMap, spans)
	return r
}

// ColumnSpanFull will set this field's column span to the maximum allowed by the surrounding grid / form.
func (r *RadioResolvable[T]) ColumnSpanFull(on ...bool) *RadioResolvable[T] {
	if len(on) > 0 && !on[0] {
		tools.SetFieldValue(&r.ColumnSpanMap, map[string]int(nil))
		return r
	}
	tools.SetFieldValue(&r.ColumnSpanMap, map[string]int{})
	return r
}

// ColumnSpanFullFn is a callback wrapper for ColumnSpanFull: the field spans the whole grid when it returns true, and
// one column otherwise.
func (r *RadioResolvable[T]) ColumnSpanFullFn(full func(ctx *ctxform.Field[T]) (bool, error)) *RadioResolvable[T] {
	tools.SetFieldValue(&r.ColumnSpanMap, fieldutil.ColumnSpanFullWhen(full))
	return r
}

// Attributes allows you to provide custom attributes applied inline to your field's <input/> element. On a Live
// field they win over the live attributes Iridium adds (hx-trigger, say), so you can change how it refreshes. A
// class joins the element's own classes.
func (r *RadioResolvable[T]) Attributes(attributes templ.Attributes) *RadioResolvable[T] {
	tools.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

// AttributesFn is a callback wrapper for Attributes
func (r *RadioResolvable[T]) AttributesFn(attributes func(ctx *ctxform.Field[T]) (templ.Attributes, error)) *RadioResolvable[T] {
	tools.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

// FormatStateUsing formats this field's rendered state each time it resolves.
// It is presentation-only and does not mutate the form's submitted data.
func (r *RadioResolvable[T]) FormatStateUsing(fn func(state string, ctx *ctxform.Field[T]) (string, error)) *RadioResolvable[T] {
	field.NoteStateType[T, string](r.FieldNode(), "FormatStateUsing")
	r.FormatStateUsingFn = fieldutil.FieldStateTypeConverter(fn)
	return r
}

// FormatStateUsingAs is FormatStateUsing for a state read as another type S, which the argument names: a
// number on an Integer() input, a []string on a Multiple() field. A form's
// Schema refuses a type the field can't hold.
func (r *RadioResolvable[T]) FormatStateUsingAs[S types.Value](fn func(state S, ctx *ctxform.Field[T]) (S, error)) *RadioResolvable[T] {
	field.NoteStateType[T, S](r.FieldNode(), "FormatStateUsingAs")
	r.FormatStateUsingFn = fieldutil.FieldStateTypeConverter(fn)
	return r
}

// MutateStateBeforeFill allows you to modify the field's state on initial form load.
func (r *RadioResolvable[T]) MutateStateBeforeFill(fn func(state string, ctx *ctxform.Field[T]) (string, error)) *RadioResolvable[T] {
	field.NoteStateType[T, string](r.FieldNode(), "MutateStateBeforeFill")
	r.MutateStateBeforeFillFn = fieldutil.FieldStateTypeConverter(fn)
	return r
}

// MutateStateBeforeFillAs is MutateStateBeforeFill for a state read as another type S, which the argument names: a
// number on an Integer() input, a []string on a Multiple() field. A form's
// Schema refuses a type the field can't hold.
func (r *RadioResolvable[T]) MutateStateBeforeFillAs[S types.Value](fn func(state S, ctx *ctxform.Field[T]) (S, error)) *RadioResolvable[T] {
	field.NoteStateType[T, S](r.FieldNode(), "MutateStateBeforeFillAs")
	r.MutateStateBeforeFillFn = fieldutil.FieldStateTypeConverter(fn)
	return r
}

// MutateStateBeforeValidation allows you to modify the field's state prior to running validation Rules.
func (r *RadioResolvable[T]) MutateStateBeforeValidation(fn func(state string, ctx *ctxform.Field[T]) (string, error)) *RadioResolvable[T] {
	field.NoteStateType[T, string](r.FieldNode(), "MutateStateBeforeValidation")
	r.MutateStateBeforeValidateFn = fieldutil.FieldStateTypeConverter(fn)
	return r
}

// MutateStateBeforeValidationAs is MutateStateBeforeValidation for a state read as another type S, which the argument names: a
// number on an Integer() input, a []string on a Multiple() field. A form's
// Schema refuses a type the field can't hold.
func (r *RadioResolvable[T]) MutateStateBeforeValidationAs[S types.Value](fn func(state S, ctx *ctxform.Field[T]) (S, error)) *RadioResolvable[T] {
	field.NoteStateType[T, S](r.FieldNode(), "MutateStateBeforeValidationAs")
	r.MutateStateBeforeValidateFn = fieldutil.FieldStateTypeConverter(fn)
	return r
}

// AfterStateUpdated is a callback that runs after the field's state has been updated. This will run directly if a user
// changes the field value if you applied the Live callback. Updating another field's value using the field 'Set'
// method will run the updated fields AfterStateUpdated callback, but not its rules: they run when the form is
// validated.
func (r *RadioResolvable[T]) AfterStateUpdated(fn func(state string, ctx *ctxform.Field[T]) (string, error)) *RadioResolvable[T] {
	field.NoteStateType[T, string](r.FieldNode(), "AfterStateUpdated")
	r.AfterStateUpdatedFn = fieldutil.FieldStateTypeConverter(fn)
	return r
}

// AfterStateUpdatedAs is AfterStateUpdated for a state read as another type S, which the argument names: a
// number on an Integer() input, a []string on a Multiple() field. A form's
// Schema refuses a type the field can't hold.
func (r *RadioResolvable[T]) AfterStateUpdatedAs[S types.Value](fn func(state S, ctx *ctxform.Field[T]) (S, error)) *RadioResolvable[T] {
	field.NoteStateType[T, S](r.FieldNode(), "AfterStateUpdatedAs")
	r.AfterStateUpdatedFn = fieldutil.FieldStateTypeConverter(fn)
	return r
}

// ValidationMessages words this field's validation messages itself. Each key is the catalogue key of the message it
// replaces ("validation.required", "validation.max_length", ...: the keys of translations.En), and each message may
// use the rule's arguments as the catalogue's does (%d, %s, or {0}, {1}), or leave them out. Keys it doesn't list, and
// empty messages, keep the catalogue's wording, and a custom rule's message is its own unless the rule builds it with
// rules.Message. Calling it again replaces the map. With config.TranslateText on, the messages are translated as
// labels are.
//
//	fields.NewInput[Product]("SKU").Required().MaxLength(12).ValidationMessages(map[string]string{
//		"validation.required":   "Every product needs a SKU",
//		"validation.max_length": "A SKU has at most %d characters",
//	})
func (r *RadioResolvable[T]) ValidationMessages(messages map[string]string) *RadioResolvable[T] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.ValidationMessagesMap, messages)
	return r
}

// ValidationMessagesFn is a callback wrapper for ValidationMessages. Its messages are used as they are: translate them
// with i18n.Text if they need it.
func (r *RadioResolvable[T]) ValidationMessagesFn(messages func(ctx *ctxform.Field[T]) (map[string]string, error)) *RadioResolvable[T] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.ValidationMessagesMap, messages)
	return r
}

// Inline will make your label sit inline with the field input instead of above it.
func (ir *RadioResolvable[T]) Inline(on ...bool) *RadioResolvable[T] {
	tools.SetFieldValue(&ir.InlineBool, len(on) == 0 || on[0])
	return ir
}

// InlineFn is a callback wrapper for Inline
func (ir *RadioResolvable[T]) InlineFn(value func(ctx *ctxform.Field[T]) (bool, error)) *RadioResolvable[T] {
	tools.SetFieldValue(&ir.InlineBool, value)
	return ir
}

// Hidden hides the field from the form. When enabled, no content will be rendered for this field. See Visible for the inverse.
func (ir *RadioResolvable[T]) Hidden(on ...bool) *RadioResolvable[T] {
	tools.SetFieldValue(&ir.HiddenBool, len(on) == 0 || on[0])
	return ir
}

// HiddenFn is a callback wrapper for Hidden
func (ir *RadioResolvable[T]) HiddenFn(value func(ctx *ctxform.Field[T]) (bool, error)) *RadioResolvable[T] {
	tools.SetFieldValue(&ir.HiddenBool, value)
	return ir
}

// Visible makes the field visible. By default, all fields are visible. See Hidden for the inverse.
func (ir *RadioResolvable[T]) Visible(on ...bool) *RadioResolvable[T] {
	tools.SetFieldValue(&ir.HiddenBool, len(on) > 0 && !on[0])
	return ir
}

// VisibleFn is a callback wrapper for Visible
func (ir *RadioResolvable[T]) VisibleFn(value func(ctx *ctxform.Field[T]) (bool, error)) *RadioResolvable[T] {
	tools.SetFieldValue(&ir.HiddenBool, tools.NotFn(value))
	return ir
}

// ExactLength fails if any non-empty value is not exactly length runes.
func (ir *RadioResolvable[T]) ExactLength(length int) *RadioResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ExactLength(length))
	return ir
}

// ExactLengthFn is the dynamic variant of ExactLength; resolves the required length per request.
func (ir *RadioResolvable[T]) ExactLengthFn(fn func(ctx *ctxform.Field[T]) (length int, run bool, err error)) *RadioResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ExactLengthFn(field.AdaptRuleArgs2[T, int]("ExactLengthFn", fn)))
	return ir
}

// In fails if any non-empty value is not in the allowed set.
func (ir *RadioResolvable[T]) In(allowed ...string) *RadioResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.In(allowed))
	return ir
}

// InFn is the dynamic variant of In; resolves the allowed set and run flag per request.
func (ir *RadioResolvable[T]) InFn(fn func(ctx *ctxform.Field[T]) (allowed []string, run bool, err error)) *RadioResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.InFn(field.AdaptRuleArgs2[T, []string]("InFn", fn)))
	return ir
}

// Is fails if the submitted values differ from expected — useful for asserting a readonly field was not tampered with.
func (ir *RadioResolvable[T]) Is(expected []string) *RadioResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Is(expected))
	return ir
}

// IsFn is the dynamic variant of Is; resolves the expected values per request.
func (ir *RadioResolvable[T]) IsFn(fn func(ctx *ctxform.Field[T]) (expected []string, run bool, err error)) *RadioResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.IsFn(field.AdaptRuleArgs2[T, []string]("IsFn", fn)))
	return ir
}

// LengthBetween fails if any non-empty value's rune count is outside [min, max].
func (ir *RadioResolvable[T]) LengthBetween(min, max int) *RadioResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LengthBetween(min, max))
	return ir
}

// LengthBetweenFn is the dynamic variant of LengthBetween; resolves min and max per request.
func (ir *RadioResolvable[T]) LengthBetweenFn(fn func(ctx *ctxform.Field[T]) (min, max int, run bool, err error)) *RadioResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LengthBetweenFn(field.AdaptRuleArgs3[T, int, int]("LengthBetweenFn", fn)))
	return ir
}

// MaxLength fails if any non-empty value exceeds length runes.
func (ir *RadioResolvable[T]) MaxLength(length int) *RadioResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.MaxLength(length))
	return ir
}

// MaxLengthFn is the dynamic variant of MaxLength; resolves the limit per request.
func (ir *RadioResolvable[T]) MaxLengthFn(fn func(ctx *ctxform.Field[T]) (length int, run bool, err error)) *RadioResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.MaxLengthFn(field.AdaptRuleArgs2[T, int]("MaxLengthFn", fn)))
	return ir
}

// MinLength fails if any non-empty value is shorter than length runes.
func (ir *RadioResolvable[T]) MinLength(length int) *RadioResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.MinLength(length))
	return ir
}

// MinLengthFn is the dynamic variant of MinLength; resolves the minimum per request.
func (ir *RadioResolvable[T]) MinLengthFn(fn func(ctx *ctxform.Field[T]) (length int, run bool, err error)) *RadioResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.MinLengthFn(field.AdaptRuleArgs2[T, int]("MinLengthFn", fn)))
	return ir
}

// NoImplicitRules disables the validation rules this field adds on its own
// (its type's, such as an email input's, and those of limits such as
// MaxLength), wherever it is called in the chain.
func (ir *RadioResolvable[T]) NoImplicitRules(on ...bool) *RadioResolvable[T] {
	ir.ImplicitRulesBool = len(on) > 0 && !on[0]
	return ir
}

// NotIn fails if any non-empty value appears in the disallowed set.
func (ir *RadioResolvable[T]) NotIn(disallowed ...string) *RadioResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NotIn(disallowed))
	return ir
}

// NotInFn is the dynamic variant of NotIn; resolves the disallowed set and run flag per request.
func (ir *RadioResolvable[T]) NotInFn(fn func(ctx *ctxform.Field[T]) (disallowed []string, run bool, err error)) *RadioResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NotInFn(field.AdaptRuleArgs2[T, []string]("NotInFn", fn)))
	return ir
}

// Prohibited fails if any non-empty value is submitted for this field.
func (r *RadioResolvable[T]) Prohibited() *RadioResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Prohibited())
	return r
}

// ProhibitedFn runs Prohibited only when the callback returns true.
func (r *RadioResolvable[T]) ProhibitedFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *RadioResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("ProhibitedFn", fn), rules.Prohibited()))
	return r
}

// Prohibits fails if this field has a value and the named other field also has a value.
func (r *RadioResolvable[T]) Prohibits(other string) *RadioResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Prohibits(other))
	return r
}

// ProhibitsFn is the dynamic variant of Prohibits; resolves the other field name per request.
func (r *RadioResolvable[T]) ProhibitsFn(fn func(ctx *ctxform.Field[T]) (other string, run bool, err error)) *RadioResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.ProhibitsFn(field.AdaptRuleArgs2[T, string]("ProhibitsFn", fn)))
	return r
}

// Required marks this field as required and fails if no non-blank value is submitted.
// Also shows a red asterisk indicator on the field label. Required(false) leaves the
// field optional, dropping the rule an earlier Required added.
func (r *RadioResolvable[T]) Required(on ...bool) *RadioResolvable[T] {
	if len(on) > 0 && !on[0] {
		tools.SetFieldValue(&r.RequiredBool, false)
		r.ValidationRulesArr = rules.WithoutRequired(r.ValidationRulesArr)
		return r
	}
	tools.SetFieldValue(&r.RequiredBool, true)
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Required())
	return r
}

// RequiredFn conditionally marks the field required based on the callback's return value.
// Drives both the asterisk indicator and the validation rule per request.
func (r *RadioResolvable[T]) RequiredFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *RadioResolvable[T] {
	tools.SetFieldValue(&r.RequiredBool, fn)
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("RequiredFn", fn), rules.Required()))
	return r
}

// Rules adds validation rules to run against this field's value, after the
// rules set so far (Required, Email, earlier Rules calls, ...).
func (r *RadioResolvable[T]) Rules(fns ...*rules.Rule) *RadioResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, fns...)
	return r
}

// RulesFn adds rules computed for each request, run alongside the field's other rules (Required, Rules, ...); it replaces none of them. The dynamic counterpart of Rules(...).
func (r *RadioResolvable[T]) RulesFn(fn func(ctx *ctxform.Field[T]) ([]*rules.Rule, error)) *RadioResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Dynamic(field.AdaptRuleCtx[T, []*rules.Rule]("RulesFn", fn)))
	return r
}

// Same fails if this field's values do not exactly match the values of the named other field.
func (ir *RadioResolvable[T]) Same(other string) *RadioResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Same(other))
	return ir
}

// SameFn is the dynamic variant of Same; resolves the other field name per request.
func (ir *RadioResolvable[T]) SameFn(fn func(ctx *ctxform.Field[T]) (other string, run bool, err error)) *RadioResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.SameFn(field.AdaptRuleArgs2[T, string]("SameFn", fn)))
	return ir
}

// Single fails if more than one value is provided.
func (ir *RadioResolvable[T]) Single() *RadioResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Single())
	return ir
}

// SingleFn runs Single only when the callback returns true.
func (ir *RadioResolvable[T]) SingleFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *RadioResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("SingleFn", fn), rules.Single()))
	return ir
}

// Unique fails when another record has this field's value ("This value is
// already taken"). The form's driver looks for one on every save, and when a
// live update brings a new value. The record being edited and an empty value
// don't count. Text is compared as the driver compares it: SQLite and Postgres
// tell upper and lower case apart, MySQL usually doesn't.
//
// It tells the user, but can't promise: two people may save one value at the
// same time, and a record outside the driver's scope (another tenant's, a
// deleted one) isn't seen. Keep the column's unique index, whose refusal shows
// the general error.
//
// The field must be a column of the form's model holding one text, number or
// bool, and the form needs a driver; otherwise the app doesn't start.
func (r *RadioResolvable[T]) Unique() *RadioResolvable[T] {
	r.FieldNode().SetUnique()
	r.CustomValidationRulesArr = append(r.CustomValidationRulesArr, rules.Unique[T]())
	return r
}

// ValidateFn adds a custom validator to this field. The text of the error it
// returns is shown to the user under the field, as it is, so log an internal
// failure and return rules.NewValidationError with a message written for the
// user.
func (ir *RadioResolvable[T]) ValidateFn(fn rules.CustomValidationCallback[T]) *RadioResolvable[T] {
	ir.CustomValidationRulesArr = append(ir.CustomValidationRulesArr, rules.Custom[T](fn))
	return ir
}

// ArrayContains fails if the value slice does not contain needle at least once.
func (ir *RadioResolvable[T]) ArrayContains(needle string) *RadioResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayContains(needle))
	return ir
}

// ArrayContainsFn is the dynamic variant of ArrayContains; resolves the needle per request.
func (ir *RadioResolvable[T]) ArrayContainsFn(fn func(ctx *ctxform.Field[T]) (needle string, run bool, err error)) *RadioResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayContainsFn(field.AdaptRuleArgs2[T, string]("ArrayContainsFn", fn)))
	return ir
}

// ArrayCount fails if the number of items in the slice is not exactly count.
func (ir *RadioResolvable[T]) ArrayCount(count int) *RadioResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayCount(count))
	return ir
}

// ArrayCountFn is the dynamic variant of ArrayCount; resolves the required count per request.
func (ir *RadioResolvable[T]) ArrayCountFn(fn func(ctx *ctxform.Field[T]) (count int, run bool, err error)) *RadioResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayCountFn(field.AdaptRuleArgs2[T, int]("ArrayCountFn", fn)))
	return ir
}

// ArrayCountBetween fails if the number of non-empty items is outside [min, max].
func (ir *RadioResolvable[T]) ArrayCountBetween(min, max int) *RadioResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayCountBetween(min, max))
	return ir
}

// ArrayCountBetweenFn is the dynamic variant of ArrayCountBetween; resolves min and max per request.
func (ir *RadioResolvable[T]) ArrayCountBetweenFn(fn func(ctx *ctxform.Field[T]) (min, max int, run bool, err error)) *RadioResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayCountBetweenFn(field.AdaptRuleArgs3[T, int, int]("ArrayCountBetweenFn", fn)))
	return ir
}

// ArrayDistinct fails if any two non-empty items in the slice are equal after trimming.
func (ir *RadioResolvable[T]) ArrayDistinct() *RadioResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayDistinct())
	return ir
}

// ArrayDistinctFn runs ArrayDistinct only when the callback returns true.
func (ir *RadioResolvable[T]) ArrayDistinctFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *RadioResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("ArrayDistinctFn", fn), rules.ArrayDistinct()))
	return ir
}

// ArrayDoesntContain fails if the value slice contains needle anywhere.
func (ir *RadioResolvable[T]) ArrayDoesntContain(needle string) *RadioResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayDoesntContain(needle))
	return ir
}

// ArrayDoesntContainFn is the dynamic variant of ArrayDoesntContain; resolves the needle per request.
func (ir *RadioResolvable[T]) ArrayDoesntContainFn(fn func(ctx *ctxform.Field[T]) (needle string, run bool, err error)) *RadioResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayDoesntContainFn(field.AdaptRuleArgs2[T, string]("ArrayDoesntContainFn", fn)))
	return ir
}

// ArrayMaxCount fails if more than max non-empty items are present.
func (ir *RadioResolvable[T]) ArrayMaxCount(max int) *RadioResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayMaxCount(max))
	return ir
}

// ArrayMaxCountFn is the dynamic variant of ArrayMaxCount; resolves the maximum per request.
func (ir *RadioResolvable[T]) ArrayMaxCountFn(fn func(ctx *ctxform.Field[T]) (max int, run bool, err error)) *RadioResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayMaxCountFn(field.AdaptRuleArgs2[T, int]("ArrayMaxCountFn", fn)))
	return ir
}

// ArrayMinCount fails if fewer than min non-empty items are present.
func (ir *RadioResolvable[T]) ArrayMinCount(min int) *RadioResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayMinCount(min))
	return ir
}

// ArrayMinCountFn is the dynamic variant of ArrayMinCount; resolves the minimum per request.
func (ir *RadioResolvable[T]) ArrayMinCountFn(fn func(ctx *ctxform.Field[T]) (min int, run bool, err error)) *RadioResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayMinCountFn(field.AdaptRuleArgs2[T, int]("ArrayMinCountFn", fn)))
	return ir
}

// END GENERATED METHODS
