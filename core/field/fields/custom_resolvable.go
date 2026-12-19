package fields

import (
	"time"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/fieldutil"
	"github.com/goiridium/iridium/core/ref"
	"github.com/goiridium/iridium/core/rules"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/internal/registry"
)

type CustomResolvable[T core.Model] struct {
	*field.BaseFormFieldResolvable[T]
	TemplComponent        tools.Resolvable[*ctxform.Field[T], templ.Component]
	ClearsWhenOmittedBool bool
}

func NewCustom[T core.Model, K ref.Key](key K) *CustomResolvable[T] {
	name := string(key)
	RegisterCustomResolvers[T]()
	return &CustomResolvable[T]{
		BaseFormFieldResolvable: field.NewBaseFormFieldResolvable[T](name),
	}
}

// Local Setters

func (cr *CustomResolvable[T]) Component(templ templ.Component) *CustomResolvable[T] {
	tools.SetFieldValue(&cr.TemplComponent, templ)
	return cr
}

func (cr *CustomResolvable[T]) ComponentFn(fn func(ctx *ctxform.Field[T]) (templ.Component, error)) *CustomResolvable[T] {
	tools.SetFieldValue(&cr.TemplComponent, fn)
	return cr
}

// ClearWhenOmitted empties the field's value when a submission carries no
// value under its name, as a browser sends for an unchecked checkbox or a
// radio group with nothing picked. Without it the stored value is kept, so a
// component that renders no control (display-only markup) leaves it alone. A
// checkbox can also save false when unchecked without this: render a hidden
// input with the field's name and the value false before it.
func (cr *CustomResolvable[T]) ClearWhenOmitted(on ...bool) *CustomResolvable[T] {
	cr.ClearsWhenOmittedBool = len(on) == 0 || on[0]
	return cr
}

// Form hooks

// MutateStateBeforeFill modifies the field's state before it is filled from the model.
func (ir *CustomResolvable[T]) MutateStateBeforeFill(fn func(state []string, ctx *ctxform.Field[T]) ([]string, error)) *CustomResolvable[T] {
	ir.MutateStateBeforeFillFn = fn
	return ir
}

// FormatStateUsing formats this field's rendered state each time it resolves.
// It is presentation-only and does not mutate the form's submitted data.
func (ir *CustomResolvable[T]) FormatStateUsing(fn func(state []string, ctx *ctxform.Field[T]) ([]string, error)) *CustomResolvable[T] {
	ir.FormatStateUsingFn = fn
	return ir
}

func (ir *CustomResolvable[T]) AfterStateUpdated(fn func(state []string, ctx *ctxform.Field[T]) ([]string, error)) *CustomResolvable[T] {
	ir.AfterStateUpdatedFn = fn
	return ir
}

func (ir *CustomResolvable[T]) GetAfterStateUpdated() func(state []string, ctx *ctxform.Field[T]) ([]string, error) {
	return ir.AfterStateUpdatedFn
}

// Shared field builders. CustomResolvable is single-parameter (it has no
// typed value), so it cannot use the generated [T] builder set; these
// mirror the generated leaf-field surface for the common cases.

// Label sets a custom label for this field.
func (cr *CustomResolvable[T]) Label(label string) *CustomResolvable[T] {
	tools.SetFieldValue(&cr.LabelStr, label)
	return cr
}

// LabelFn is the callback variant of Label.
func (cr *CustomResolvable[T]) LabelFn(label func(ctx *ctxform.Field[T]) (string, error)) *CustomResolvable[T] {
	tools.SetFieldValue(&cr.LabelStr, label)
	return cr
}

// Tooltip sets the tooltip for this field.
func (cr *CustomResolvable[T]) Tooltip(tip string) *CustomResolvable[T] {
	tools.SetFieldValue(&cr.TooltipStr, tip)
	return cr
}

// TooltipFn is the callback variant of Tooltip.
func (cr *CustomResolvable[T]) TooltipFn(fn func(ctx *ctxform.Field[T]) (string, error)) *CustomResolvable[T] {
	tools.SetFieldValue(&cr.TooltipStr, fn)
	return cr
}

// Description sets the description for this field.
func (cr *CustomResolvable[T]) Description(description string) *CustomResolvable[T] {
	tools.SetFieldValue(&cr.DescriptionStr, description)
	return cr
}

// DescriptionFn is the callback variant of Description.
func (cr *CustomResolvable[T]) DescriptionFn(fn func(ctx *ctxform.Field[T]) (string, error)) *CustomResolvable[T] {
	tools.SetFieldValue(&cr.DescriptionStr, fn)
	return cr
}

// HideRequired hides the required indicator without changing validation.
func (cr *CustomResolvable[T]) HideRequired(on ...bool) *CustomResolvable[T] {
	tools.SetFieldValue(&cr.HideRequiredBool, len(on) == 0 || on[0])
	return cr
}

// HideRequiredFn is the callback variant of HideRequired.
func (cr *CustomResolvable[T]) HideRequiredFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *CustomResolvable[T] {
	tools.SetFieldValue(&cr.HideRequiredBool, fn)
	return cr
}

// Disabled disables this field.
func (cr *CustomResolvable[T]) Disabled(on ...bool) *CustomResolvable[T] {
	tools.SetFieldValue(&cr.DisabledBool, len(on) == 0 || on[0])
	return cr
}

// DisabledFn is the callback variant of Disabled.
func (cr *CustomResolvable[T]) DisabledFn(value func(ctx *ctxform.Field[T]) (bool, error)) *CustomResolvable[T] {
	tools.SetFieldValue(&cr.DisabledBool, value)
	return cr
}

// ReadOnly keeps the field in the form state while preventing normal browser edits.
func (cr *CustomResolvable[T]) ReadOnly(on ...bool) *CustomResolvable[T] {
	tools.SetFieldValue(&cr.ReadOnlyBool, len(on) == 0 || on[0])
	return cr
}

// ReadOnlyFn is the callback variant of ReadOnly.
func (cr *CustomResolvable[T]) ReadOnlyFn(value func(ctx *ctxform.Field[T]) (bool, error)) *CustomResolvable[T] {
	tools.SetFieldValue(&cr.ReadOnlyBool, value)
	return cr
}

// Dehydrated allows a readonly field to write its current form-state value back into the model.
// Its rules still run while it is read-only, since that value is saved.
func (cr *CustomResolvable[T]) Dehydrated(on ...bool) *CustomResolvable[T] {
	tools.SetFieldValue(&cr.DehydratedBool, len(on) == 0 || on[0])
	return cr
}

// DehydratedFn is the callback variant of Dehydrated.
func (cr *CustomResolvable[T]) DehydratedFn(value func(ctx *ctxform.Field[T]) (bool, error)) *CustomResolvable[T] {
	tools.SetFieldValue(&cr.DehydratedBool, value)
	return cr
}

// Inline makes the label sit inline with the field input instead of above it.
func (cr *CustomResolvable[T]) Inline(on ...bool) *CustomResolvable[T] {
	tools.SetFieldValue(&cr.InlineBool, len(on) == 0 || on[0])
	return cr
}

// InlineFn is the callback variant of Inline.
func (cr *CustomResolvable[T]) InlineFn(value func(ctx *ctxform.Field[T]) (bool, error)) *CustomResolvable[T] {
	tools.SetFieldValue(&cr.InlineBool, value)
	return cr
}

// Hidden hides the field from the form. See Visible for the inverse.
func (cr *CustomResolvable[T]) Hidden(on ...bool) *CustomResolvable[T] {
	tools.SetFieldValue(&cr.HiddenBool, len(on) == 0 || on[0])
	return cr
}

// HiddenFn is the callback variant of Hidden.
func (cr *CustomResolvable[T]) HiddenFn(value func(ctx *ctxform.Field[T]) (bool, error)) *CustomResolvable[T] {
	tools.SetFieldValue(&cr.HiddenBool, value)
	return cr
}

// Visible makes the field visible. By default, all fields are visible. See Hidden for the inverse.
func (cr *CustomResolvable[T]) Visible(on ...bool) *CustomResolvable[T] {
	tools.SetFieldValue(&cr.HiddenBool, len(on) > 0 && !on[0])
	return cr
}

// VisibleFn is the callback variant of Visible.
func (cr *CustomResolvable[T]) VisibleFn(value func(ctx *ctxform.Field[T]) (bool, error)) *CustomResolvable[T] {
	tools.SetFieldValue(&cr.HiddenBool, tools.NotFn(value))
	return cr
}

// ColumnSpanFixed sets a fixed column span independent of screen size.
func (cr *CustomResolvable[T]) ColumnSpanFixed(spans int) *CustomResolvable[T] {
	tools.SetFieldValue(&cr.ColumnSpanMap, fieldutil.ColumnSpanFixed(spans))
	return cr
}

// ColumnSpanFixedFn is the callback variant of ColumnSpanFixed.
func (cr *CustomResolvable[T]) ColumnSpanFixedFn(spans func(ctx *ctxform.Field[T]) (int, error)) *CustomResolvable[T] {
	tools.SetFieldValue(&cr.ColumnSpanMap, tools.MapFn(spans, fieldutil.ColumnSpanFixed))
	return cr
}

// ColumnSpan sets column spans for different screen sizes (tailwind breakpoints).
func (cr *CustomResolvable[T]) ColumnSpan(spans map[string]int) *CustomResolvable[T] {
	tools.SetFieldValue(&cr.ColumnSpanMap, spans)
	return cr
}

// ColumnSpanFn is the callback variant of ColumnSpan.
func (cr *CustomResolvable[T]) ColumnSpanFn(spans func(ctx *ctxform.Field[T]) (map[string]int, error)) *CustomResolvable[T] {
	tools.SetFieldValue(&cr.ColumnSpanMap, spans)
	return cr
}

// ColumnSpanFull sets this field's column span to the maximum allowed.
func (cr *CustomResolvable[T]) ColumnSpanFull(on ...bool) *CustomResolvable[T] {
	if len(on) > 0 && !on[0] {
		tools.SetFieldValue(&cr.ColumnSpanMap, map[string]int(nil))
		return cr
	}
	tools.SetFieldValue(&cr.ColumnSpanMap, map[string]int{})
	return cr
}

// ColumnSpanFullFn is a callback wrapper for ColumnSpanFull: the field spans
// the whole grid when it returns true, and one column otherwise.
func (cr *CustomResolvable[T]) ColumnSpanFullFn(full func(ctx *ctxform.Field[T]) (bool, error)) *CustomResolvable[T] {
	tools.SetFieldValue(&cr.ColumnSpanMap, fieldutil.ColumnSpanFullWhen(full))
	return cr
}

// Attributes provides custom attributes applied inline to the field wrapper.
func (cr *CustomResolvable[T]) Attributes(attributes templ.Attributes) *CustomResolvable[T] {
	tools.SetFieldValue(&cr.AttributesMap, attributes)
	return cr
}

// AttributesFn is the callback variant of Attributes.
func (cr *CustomResolvable[T]) AttributesFn(attributes func(ctx *ctxform.Field[T]) (templ.Attributes, error)) *CustomResolvable[T] {
	tools.SetFieldValue(&cr.AttributesMap, attributes)
	return cr
}

// Live makes changes to this field trigger a server request to run validation and AfterStateUpdated.
func (cr *CustomResolvable[T]) Live(on ...bool) *CustomResolvable[T] {
	tools.SetFieldValue(&cr.LiveBool, len(on) == 0 || on[0])
	return cr
}

// LiveFn is the callback variant of Live.
func (cr *CustomResolvable[T]) LiveFn(value func(ctx *ctxform.Field[T]) (bool, error)) *CustomResolvable[T] {
	tools.SetFieldValue(&cr.LiveBool, value)
	return cr
}

// ValidationMessages words this field's validation messages itself, by the catalogue key of the message each
// replaces ("validation.required", ...), as InputResolvable.ValidationMessages does. Calling it again replaces the
// map.
func (cr *CustomResolvable[T]) ValidationMessages(messages map[string]string) *CustomResolvable[T] {
	tools.SetFieldValue(&cr.ValidationMessagesMap, messages)
	return cr
}

// ValidationMessagesFn is the callback variant of ValidationMessages. Its messages are used as they are.
func (cr *CustomResolvable[T]) ValidationMessagesFn(messages func(ctx *ctxform.Field[T]) (map[string]string, error)) *CustomResolvable[T] {
	tools.SetFieldValue(&cr.ValidationMessagesMap, messages)
	return cr
}

// Broadcast emits client-side field-change events for this field.
func (cr *CustomResolvable[T]) Broadcast(on ...bool) *CustomResolvable[T] {
	tools.SetFieldValue(&cr.BroadcastBool, len(on) == 0 || on[0])
	return cr
}

// BroadcastFn is the callback variant of Broadcast.
func (cr *CustomResolvable[T]) BroadcastFn(value func(ctx *ctxform.Field[T]) (bool, error)) *CustomResolvable[T] {
	tools.SetFieldValue(&cr.BroadcastBool, value)
	return cr
}

// Debounce waits d after the last change before a Live field sends it.
func (cr *CustomResolvable[T]) Debounce(d time.Duration) *CustomResolvable[T] {
	tools.SetFieldValue(&cr.DebounceMsInt, uint(max(tools.Milliseconds(d), 0)))
	return cr
}

// DebounceFn is a callback wrapper for Debounce.
func (cr *CustomResolvable[T]) DebounceFn(fn func(ctx *ctxform.Field[T]) (time.Duration, error)) *CustomResolvable[T] {
	tools.SetFieldValue(&cr.DebounceMsInt, func(ctx *ctxform.Field[T]) (uint, error) {
		d, err := fn(ctx)
		return uint(max(tools.Milliseconds(d), 0)), err
	})
	return cr
}

// Required marks this field as required. Required(false) leaves it optional,
// dropping the rule an earlier Required added.
func (cr *CustomResolvable[T]) Required(on ...bool) *CustomResolvable[T] {
	if len(on) > 0 && !on[0] {
		tools.SetFieldValue(&cr.RequiredBool, false)
		cr.ValidationRulesArr = rules.WithoutRequired(cr.ValidationRulesArr)
		return cr
	}
	tools.SetFieldValue(&cr.RequiredBool, true)
	cr.ValidationRulesArr = append(cr.ValidationRulesArr, rules.Required())
	return cr
}

// RequiredFn conditionally marks this field required based on the callback's return value.
func (cr *CustomResolvable[T]) RequiredFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *CustomResolvable[T] {
	tools.SetFieldValue(&cr.RequiredBool, fn)
	cr.ValidationRulesArr = append(cr.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("RequiredFn", fn), rules.Required()))
	return cr
}

// NoImplicitRules disables any automatically-applied validation rules for this field.
func (cr *CustomResolvable[T]) NoImplicitRules(on ...bool) *CustomResolvable[T] {
	cr.ImplicitRulesBool = len(on) > 0 && !on[0]
	return cr
}

// Rules adds validation rules to run against this field's value, after the
// rules set so far (Required, earlier Rules calls, ...).
func (cr *CustomResolvable[T]) Rules(fns ...*rules.Rule) *CustomResolvable[T] {
	cr.ValidationRulesArr = append(cr.ValidationRulesArr, fns...)
	return cr
}

// RulesFn adds rules computed for each request, run alongside the field's other rules (Required, Rules, ...); it replaces none of them. The dynamic counterpart of Rules(...).
func (cr *CustomResolvable[T]) RulesFn(fn func(ctx *ctxform.Field[T]) ([]*rules.Rule, error)) *CustomResolvable[T] {
	cr.ValidationRulesArr = append(cr.ValidationRulesArr, rules.Dynamic(field.AdaptRuleCtx[T, []*rules.Rule]("RulesFn", fn)))
	return cr
}

// ValidateFn adds a custom validator to this field. The text of the error it
// returns is shown to the user under the field, as it is, so log an internal
// failure and return rules.NewValidationError with a message written for the
// user.
func (cr *CustomResolvable[T]) ValidateFn(fn rules.CustomValidationCallback[T]) *CustomResolvable[T] {
	cr.CustomValidationRulesArr = append(cr.CustomValidationRulesArr, rules.Custom[T](fn))
	return cr
}

// Copy

func (ir *CustomResolvable[T]) Copy() field.IFormFieldResolvable[T] {
	return &CustomResolvable[T]{
		BaseFormFieldResolvable: ir.BaseFormFieldResolvable.Copy(),
		TemplComponent:          ir.TemplComponent,
		ClearsWhenOmittedBool:   ir.ClearsWhenOmittedBool,
	}
}

func (ir *CustomResolvable[T]) Resolve(ctx *ctxform.Field[T]) field.IField {
	return registry.MustResolveConcreteWithContext[*CustomResolvable[T], *CustomConcrete, *ctxform.Field[T]](
		ctx, resolvers.CustomResolver, ir,
	)
}
