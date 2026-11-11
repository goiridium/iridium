package components

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/blocks/bfield"
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/field/fieldUtil"
	"github.com/goiridium/iridium/core/types"
	"github.com/iridiumgo/iridium-icons/icon"

	"github.com/goiridium/iridium/bootstrap"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/components/config"
	"github.com/goiridium/iridium/core/rules"
	"github.com/goiridium/iridium/core/tools"
)

type InputResolvable[T core.Model, Val types.Value] struct {
	*field.BaseFormFieldResolvable[T]
	*bfield.InputBlockResolvable[*ctxForm.Field[T]]
	// patternRule is the server rule mirroring the pattern attribute, kept so
	// that a later Pattern or PatternFn call replaces it. It applies while the
	// field's implicit rules do.
	patternRule *rules.Rule
	// integerBool marks a field whose value is an integer: a number input
	// refuses fractions while the field's implicit rules apply.
	integerBool bool
}

func NewInputResolvable[T core.Model, Val types.Value](name string) *InputResolvable[T, Val] {
	registerInput[T, Val]()
	return &InputResolvable[T, Val]{
		BaseFormFieldResolvable: field.NewBaseFormFieldResolvable[T](name),
		InputBlockResolvable:    bfield.NewInputBlockResolvable[*ctxForm.Field[T]](),
	}
}

// PostfixIcon accepts an icon to render after the text within a text input.
func (ir *InputResolvable[T, Val]) PostfixIcon(icon *icon.Icon) *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.PostfixIconObj, icon)
	return ir
}

// PostfixIconFn is the per-request variant of PostfixIcon.
func (ir *InputResolvable[T, Val]) PostfixIconFn(icon func(ctx *ctxForm.Field[T]) *icon.Icon) *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.PostfixIconObj, icon)
	return ir
}

// PrefixIcon accepts an icon to render before the text within a text input.
func (ir *InputResolvable[T, Val]) PrefixIcon(icon *icon.Icon) *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.PrefixIconObj, icon)
	return ir
}

// PrefixIconFn is the per-request variant of PrefixIcon.
func (ir *InputResolvable[T, Val]) PrefixIconFn(icon func(ctx *ctxForm.Field[T]) *icon.Icon) *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.PrefixIconObj, icon)
	return ir
}

// Email sets the html input type to 'email'
func (ir *InputResolvable[T, Val]) Email() *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.TypeStr, config.EmailInputType.String())
	return ir
}

// Password sets the html input type to 'password'. It also adds an eye icon that allows the password to be revealed by users.
func (ir *InputResolvable[T, Val]) Password() *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.TypeStr, config.PasswordInputType.String())
	return ir
}

// VisualPassword masks the input and adds a reveal control without changing
// its HTML type or identifying it to the browser as a credential field.
func (ir *InputResolvable[T, Val]) VisualPassword() *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.VisualPasswordBool, true)
	return ir
}

// VisualPasswordFn resolves the presentation-only password treatment for the
// current request.
func (ir *InputResolvable[T, Val]) VisualPasswordFn(fn func(ctx *ctxForm.Field[T]) bool) *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.VisualPasswordBool, fn)
	return ir
}

// Text set the html input type to 'text'. This is the default input type.
func (ir *InputResolvable[T, Val]) Text() *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.TypeStr, config.TextInputType.String())
	return ir
}

// Number sets the html input type to 'number'. Its typed callbacks take an
// int (Float gives them a float32), but the value is stored in the model
// field's own type: a float field keeps decimals, and on an integer field the
// input steps by 1, unless NumericStep sets another step, and refuses
// fractions.
func (ir *InputResolvable[T, Val]) Number() *InputResolvable[T, int] {
	tools.SetFieldValue(&ir.TypeStr, config.NumberInputType.String())
	registerInput[T, int]()
	return cloneInputResolvable[T, Val, int](ir)
}

func (ir *InputResolvable[T, Val]) Integer() *InputResolvable[T, int] {
	tools.SetFieldValue(&ir.TypeStr, config.NumberInputType.String())
	tools.SetFieldValue(&ir.NumericStepFlt, 1.0)
	ir.integerBool = true
	registerInput[T, int]()
	return cloneInputResolvable[T, Val, int](ir)
}

// NullableInteger casts callback state to *int so an empty value remains nil.
func (ir *InputResolvable[T, Val]) NullableInteger() *InputResolvable[T, *int] {
	tools.SetFieldValue(&ir.TypeStr, config.NumberInputType.String())
	tools.SetFieldValue(&ir.NumericStepFlt, 1.0)
	ir.integerBool = true
	registerInput[T, *int]()
	return cloneInputResolvable[T, Val, *int](ir)
}

func (ir *InputResolvable[T, Val]) Float() *InputResolvable[T, float32] {
	tools.SetFieldValue(&ir.TypeStr, config.NumberInputType.String())
	registerInput[T, float32]()
	return cloneInputResolvable[T, Val, float32](ir)
}

// NullableFloat casts callback state to *float32 so an empty value remains nil.
func (ir *InputResolvable[T, Val]) NullableFloat() *InputResolvable[T, *float32] {
	tools.SetFieldValue(&ir.TypeStr, config.NumberInputType.String())
	registerInput[T, *float32]()
	return cloneInputResolvable[T, Val, *float32](ir)
}

// NumericStep sets the step attribute on numeric type inputs. You should apply Number when in use as well.
func (ir *InputResolvable[T, Val]) NumericStep(step float64) *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.NumericStepFlt, step)
	return ir
}

// NumericStepFn is the per-request variant of NumericStep.
func (ir *InputResolvable[T, Val]) NumericStepFn(step func(ctx *ctxForm.Field[T]) float64) *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.NumericStepFlt, step)
	return ir
}

// Autocomplete includes the html 'autocomplete' attribute to the input element.
func (ir *InputResolvable[T, Val]) Autocomplete() *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.AutocompleteBool, true)
	return ir
}

// AutocompleteFn is a callback alias for Autocomplete
func (ir *InputResolvable[T, Val]) AutocompleteFn(value func(ctx *ctxForm.Field[T]) bool) *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.AutocompleteBool, value)
	return ir
}

// Clearable renders a clear (X) control at the input's far right that empties
// the input via Alpine when clicked.
func (ir *InputResolvable[T, Val]) Clearable() *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.ClearableBool, true)
	return ir
}

// ClearableFn is the per-request variant of Clearable.
func (ir *InputResolvable[T, Val]) ClearableFn(value func(ctx *ctxForm.Field[T]) bool) *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.ClearableBool, value)
	return ir
}

// Telephone sets the html input type to 'tel'
func (ir *InputResolvable[T, Val]) Telephone() *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.TypeStr, config.TelephoneInputType.String())
	return ir
}

// URL sets the html input type to 'url'. The server then accepts only an
// absolute http or https URL with a host (rules.URL), since the browser's
// check lets javascript: and data: URLs through; add rules.URL with other
// schemes through Rules and NoImplicitRules to allow them. The rule follows
// the input's type, so Type and TypeFn set to url add it too.
func (ir *InputResolvable[T, Val]) URL() *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.TypeStr, config.URLInputType.String())
	return ir
}

// Pattern adds the HTML pattern attribute and mirrors the same expression in
// server-side Regex validation. Like the browser, the server matches it
// against the whole value, so [0-9]+ means digits only. Use a
// Go/JavaScript-compatible expression; browsers compile pattern with the v
// flag, so escape any literal hyphen in a character class ([A-Za-z\-]+);
// [A-Za-z-]+ is rejected there even though Go accepts it. An empty pattern
// removes the browser attribute and the server rule. A later Pattern or
// PatternFn call replaces this one on both sides.
func (ir *InputResolvable[T, Val]) Pattern(pattern string) *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.PatternStr, pattern)

	var rule *rules.Rule
	if pattern != "" {
		rule = rules.Regex(wholeValuePattern(pattern))
	}
	ir.setPatternRule(rule)
	return ir
}

// PatternFn resolves the HTML pattern attribute per request and mirrors it in
// server-side validation, matched against the whole value as the browser
// does. Return an empty pattern to omit both constraints for that request.
// Keep the expression compatible with Go and JavaScript regex syntax when the
// browser and server should enforce the same format.
func (ir *InputResolvable[T, Val]) PatternFn(fn func(ctx *ctxForm.Field[T]) string) *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.PatternStr, fn)

	ir.setPatternRule(rules.RegexFn(field.AdaptRuleArgs2[T, string, bool](func(ctx *ctxForm.Field[T]) (string, bool) {
		pattern := fn(ctx)
		return wholeValuePattern(pattern), pattern != ""
	})))
	return ir
}

// wholeValuePattern anchors a pattern as a browser does the pattern
// attribute's.
func wholeValuePattern(pattern string) string {
	return "^(?:" + pattern + ")$"
}

// setPatternRule puts the server rule mirroring the pattern attribute in
// place of the one an earlier Pattern or PatternFn call set; nil removes it.
// The field adds it to its implicit rules when it resolves.
func (ir *InputResolvable[T, Val]) setPatternRule(rule *rules.Rule) {
	ir.patternRule = rule
}

// Type programmatically sets the html input's type.
func (ir *InputResolvable[T, Val]) Type(t config.InputType) *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.TypeStr, t.String())
	return ir
}

// TypeFn is a per-request callback that sets the html input's type.
// This method overrides any of the preset type methods like Email(), Password(), Text(), Number(), Telephone(), and URL().
func (ir *InputResolvable[T, Val]) TypeFn(fn func(ctx *ctxForm.Field[T]) config.InputType) *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.TypeStr, func(ctx *ctxForm.Field[T]) string { return fn(ctx).String() })
	return ir
}

// ModeNone sets the html input type's mode to 'none'
func (ir *InputResolvable[T, Val]) ModeNone() *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.ModeStr, config.NoneInputMode.String())
	return ir
}

// ModeText sets the html input type's mode to 'text'
func (ir *InputResolvable[T, Val]) ModeText() *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.ModeStr, config.TextInputMode.String())
	return ir
}

// ModeDecimal sets the html input type's mode to 'decimal'
func (ir *InputResolvable[T, Val]) ModeDecimal() *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.ModeStr, config.DecimalInputMode.String())
	return ir
}

// ModeNumeric sets the html input type's mode to 'numeric'
func (ir *InputResolvable[T, Val]) ModeNumeric() *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.ModeStr, config.NumericInputMode.String())
	return ir
}

// ModeTelephone sets the html input type's mode to 'tel'
func (ir *InputResolvable[T, Val]) ModeTelephone() *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.ModeStr, config.TelephoneInputMode.String())
	return ir
}

// ModeSearch sets the html input type's mode to 'search'
func (ir *InputResolvable[T, Val]) ModeSearch() *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.ModeStr, config.SearchInputMode.String())
	return ir
}

// ModeEmail sets the html input type's mode to 'email'
func (ir *InputResolvable[T, Val]) ModeEmail() *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.ModeStr, config.EmailInputMode.String())
	return ir
}

// ModeURL sets the html input type's mode to 'url'
func (ir *InputResolvable[T, Val]) ModeURL() *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.ModeStr, config.URLInputMode.String())
	return ir
}

// Mode programmatically sets the html input's mode attribute.
func (ir *InputResolvable[T, Val]) Mode(mode config.InputMode) *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.ModeStr, mode.String())
	return ir
}

// ModeFn is a per-request callback that sets the mode attribute for the input.
func (ir *InputResolvable[T, Val]) ModeFn(fn func(ctx *ctxForm.Field[T]) config.InputMode) *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.ModeStr, func(ctx *ctxForm.Field[T]) string { return fn(ctx).String() })
	return ir
}

func (ir *InputResolvable[T, Val]) MaxValue(val float64) *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.MaxValueFlt, val)
	ir.MaxValueSetBool = true
	return ir
}

func (ir *InputResolvable[T, Val]) MaxValueFn(val func(ctx *ctxForm.Field[T]) float64) *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.MaxValueFlt, val)
	ir.MaxValueSetBool = true
	return ir
}

func (ir *InputResolvable[T, Val]) MinValue(val float64) *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.MinValueFlt, val)
	ir.MinValueSetBool = true
	return ir
}

func (ir *InputResolvable[T, Val]) MinValueFn(val func(ctx *ctxForm.Field[T]) float64) *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.MinValueFlt, val)
	ir.MinValueSetBool = true
	return ir
}

func (ir *InputResolvable[T, Val]) Length(length int) *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.MaxLengthInt, length)
	tools.SetFieldValue(&ir.MinLengthInt, length)
	return ir
}

func (ir *InputResolvable[T, Val]) LengthFn(length func(ctx *ctxForm.Field[T]) int) *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.MaxLengthInt, length)
	tools.SetFieldValue(&ir.MinLengthInt, length)
	return ir
}

func (ir *InputResolvable[T, Val]) MinLength(length int) *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.MinLengthInt, length)
	return ir
}

func (ir *InputResolvable[T, Val]) MinLengthFn(length func(ctx *ctxForm.Field[T]) int) *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.MinLengthInt, length)
	return ir
}

func (ir *InputResolvable[T, Val]) MaxLength(length int) *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.MaxLengthInt, length)
	return ir
}

func (ir *InputResolvable[T, Val]) MaxLengthFn(length func(ctx *ctxForm.Field[T]) int) *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.MaxLengthInt, length)
	return ir
}

func (ir *InputResolvable[T, Val]) Placeholder(placeholder string) *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.PlaceholderStr, placeholder)
	return ir
}

func (ir *InputResolvable[T, Val]) PlaceholderFn(placeholder func(ctx *ctxForm.Field[T]) string) *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.PlaceholderStr, placeholder)
	return ir
}

func (ir *InputResolvable[T, Val]) Resolve(ctx *ctxForm.Field[T]) field.IField {
	return bootstrap.MustResolveConcreteWithContext[*InputResolvable[T, Val], *InputConcrete, *ctxForm.Field[T]](
		ctx, resolvers.InputResolver, ir,
	)
}

func (ir *InputResolvable[T, Val]) Copy() field.IFormFieldResolvable[T] {
	return cloneInputResolvable[T, Val, Val](ir)
}

func cloneInputResolvable[T core.Model, From types.Value, To types.Value](ir *InputResolvable[T, From]) *InputResolvable[T, To] {
	return &InputResolvable[T, To]{
		BaseFormFieldResolvable: ir.BaseFormFieldResolvable.Copy(),
		InputBlockResolvable:    ir.InputBlockResolvable.Clone(),
		patternRule:             ir.patternRule,
		integerBool:             ir.integerBool,
	}
}

// GENERATED METHODS - DO NOT EDIT MANUALLY
// Generated by: go run tools/generate_builders/main.go
// To regenerate: go generate ./...

func (r *InputResolvable[T, Val]) Relationship(relation field.Relationship) *InputResolvable[T, Val] {
	r.RelationshipObj = relation
	return r
}

// Live make changes to this field trigger a server request to run your field's validation and AfterStateUpdated functions.
func (r *InputResolvable[T, Val]) Live() *InputResolvable[T, Val] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, true)
	return r
}

// LiveFn is a callback wrapper for Live
func (r *InputResolvable[T, Val]) LiveFn(value func(ctx *ctxForm.Field[T]) bool) *InputResolvable[T, Val] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, value)
	return r
}

// LiveOnBlur makes this field live, as Live does, but a text field sends its change once, when the user leaves it,
// instead of while they type. A toggle, select or picker sends each change as it is made either way.
func (r *InputResolvable[T, Val]) LiveOnBlur() *InputResolvable[T, Val] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, true)
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveOnBlurBool, true)
	return r
}

// LiveOnBlurFn is a callback wrapper for LiveOnBlur: the field is live on blur when it returns true, and not live
// otherwise.
func (r *InputResolvable[T, Val]) LiveOnBlurFn(value func(ctx *ctxForm.Field[T]) bool) *InputResolvable[T, Val] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, value)
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveOnBlurBool, value)
	return r
}

// Broadcast emits client-side field-change events for this field.
func (r *InputResolvable[T, Val]) Broadcast() *InputResolvable[T, Val] {
	tools.SetFieldValue(&r.BroadcastBool, true)
	return r
}

// BroadcastFn is a callback wrapper for Broadcast.
func (r *InputResolvable[T, Val]) BroadcastFn(value func(ctx *ctxForm.Field[T]) bool) *InputResolvable[T, Val] {
	tools.SetFieldValue(&r.BroadcastBool, value)
	return r
}

// DebounceMs will apply a millisecond debounce rate to your field to prevent excessive server requests.
func (r *InputResolvable[T, Val]) DebounceMs(debounce uint) *InputResolvable[T, Val] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.DebounceMsInt, debounce)
	return r
}

// DebounceMsFn is a callback wrapper for DebounceMs
func (r *InputResolvable[T, Val]) DebounceMsFn(debounce func(ctx *ctxForm.Field[T]) uint) *InputResolvable[T, Val] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.DebounceMsInt, debounce)
	return r
}

// Label allows you to set a custom label for your field.
func (r *InputResolvable[T, Val]) Label(label string) *InputResolvable[T, Val] {
	tools.SetFieldValue(&r.LabelStr, label)
	return r
}

// LabelFn is a callback wrapper for Label
func (r *InputResolvable[T, Val]) LabelFn(label func(ctx *ctxForm.Field[T]) string) *InputResolvable[T, Val] {
	tools.SetFieldValue(&r.LabelStr, label)
	return r
}

// Tooltip is a method to set the tooltip for a particular field
func (r *InputResolvable[T, Val]) Tooltip(tip string) *InputResolvable[T, Val] {
	tools.SetFieldValue(&r.TooltipStr, tip)
	return r
}

// TooltipFn is a callback alias for Tooltip
func (r *InputResolvable[T, Val]) TooltipFn(fn func(ctx *ctxForm.Field[T]) string) *InputResolvable[T, Val] {
	tools.SetFieldValue(&r.TooltipStr, fn)
	return r
}

// Description is a method to set the description for a particular field
func (r *InputResolvable[T, Val]) Description(description string) *InputResolvable[T, Val] {
	tools.SetFieldValue(&r.DescriptionStr, description)
	return r
}

// DescriptionFn is a callback alias for Description
func (r *InputResolvable[T, Val]) DescriptionFn(fn func(ctx *ctxForm.Field[T]) string) *InputResolvable[T, Val] {
	tools.SetFieldValue(&r.DescriptionStr, fn)
	return r
}

// HideRequired hides the required indicator without changing validation.
func (r *InputResolvable[T, Val]) HideRequired() *InputResolvable[T, Val] {
	tools.SetFieldValue(&r.HideRequiredBool, true)
	return r
}

// HideRequiredFn is a callback wrapper for HideRequired.
func (r *InputResolvable[T, Val]) HideRequiredFn(fn func(ctx *ctxForm.Field[T]) bool) *InputResolvable[T, Val] {
	tools.SetFieldValue(&r.HideRequiredBool, fn)
	return r
}

// DefaultValue allows you to set a default value for your field.
func (r *InputResolvable[T, Val]) DefaultValue(value Val) *InputResolvable[T, Val] {
	tools.SetFieldValue(&r.DefaultValueArr, fieldUtil.DefaultValueFnTypeConverter(func(ctx *ctxForm.Field[T]) Val {
		return value
	}))
	return r
}

// DefaultValueFn is a callback wrapper for DefaultValue
func (r *InputResolvable[T, Val]) DefaultValueFn(fn func(ctx *ctxForm.Field[T]) Val) *InputResolvable[T, Val] {
	tools.SetFieldValue(&r.DefaultValueArr, fieldUtil.DefaultValueFnTypeConverter(fn))
	return r
}

// Disabled allows you to disable your field. Disabled fields still travel with
// the form state during HTMX requests, but they skip validation and are not
// dehydrated into the model.
func (r *InputResolvable[T, Val]) Disabled() *InputResolvable[T, Val] {
	tools.SetFieldValue(&r.DisabledBool, true)
	return r
}

// DisabledFn is a callback wrapper for Disabled
func (r *InputResolvable[T, Val]) DisabledFn(value func(ctx *ctxForm.Field[T]) bool) *InputResolvable[T, Val] {
	tools.SetFieldValue(&r.DisabledBool, value)
	return r
}

// ReadOnly keeps the field in the form state while preventing normal browser
// edits. Readonly fields skip validation and only update the model when
// Dehydrated is also enabled.
func (r *InputResolvable[T, Val]) ReadOnly() *InputResolvable[T, Val] {
	tools.SetFieldValue(&r.ReadOnlyBool, true)
	return r
}

// ReadOnlyFn is a callback wrapper for ReadOnly
func (r *InputResolvable[T, Val]) ReadOnlyFn(value func(ctx *ctxForm.Field[T]) bool) *InputResolvable[T, Val] {
	tools.SetFieldValue(&r.ReadOnlyBool, value)
	return r
}

// Dehydrated allows a readonly field to write its current form-state value
// back into the model. Its rules still run while it is read-only, since that
// value is saved.
func (r *InputResolvable[T, Val]) Dehydrated() *InputResolvable[T, Val] {
	tools.SetFieldValue(&r.DehydratedBool, true)
	return r
}

// DehydratedFn is a callback wrapper for Dehydrated.
func (r *InputResolvable[T, Val]) DehydratedFn(value func(ctx *ctxForm.Field[T]) bool) *InputResolvable[T, Val] {
	tools.SetFieldValue(&r.DehydratedBool, value)
	return r
}

// ColumnSpanFixed allows you to set a fixed column span for your field independent of the screen size.
func (r *InputResolvable[T, Val]) ColumnSpanFixed(spans int) *InputResolvable[T, Val] {
	tools.SetFieldValue(&r.ColumnSpanMap, fieldUtil.ColumnSpanFixed(spans))
	return r
}

// ColumnSpanFixedFn is a callback wrapper for ColumnSpanFixed
func (i *InputResolvable[T, Val]) ColumnSpanFixedFn(spans func(ctx *ctxForm.Field[T]) int) *InputResolvable[T, Val] {
	tools.SetFieldValue(&i.ColumnSpanMap, func(ctx *ctxForm.Field[T]) map[string]int {
		return fieldUtil.ColumnSpanFixed(spans(ctx))
	})
	return i
}

// ColumnSpan allows you to provide a map of column spans for different screen sizes. This is based on tailwind breakpoints.
// Example: ColumnSpan(map[string]int{"xs": 2, "sm": 4, "md": 6 "lg": 8, "xl": 10})
func (r *InputResolvable[T, Val]) ColumnSpan(spans map[string]int) *InputResolvable[T, Val] {
	tools.SetFieldValue(&r.ColumnSpanMap, spans)
	return r
}

// ColumnSpanFn is a callback wrapper for ColumnSpan
func (r *InputResolvable[T, Val]) ColumnSpanFn(spans func(ctx *ctxForm.Field[T]) map[string]int) *InputResolvable[T, Val] {
	tools.SetFieldValue(&r.ColumnSpanMap, spans)
	return r
}

// ColumnSpanFull will set this field's column span to the maximum allowed by the surrounding grid / form.
func (r *InputResolvable[T, Val]) ColumnSpanFull() *InputResolvable[T, Val] {
	tools.SetFieldValue(&r.ColumnSpanMap, map[string]int{})
	return r
}

// ColumnSpanFullFn is a callback wrapper for ColumnSpanFull: the field spans the whole grid when it returns true, and
// one column otherwise.
func (r *InputResolvable[T, Val]) ColumnSpanFullFn(full func(ctx *ctxForm.Field[T]) bool) *InputResolvable[T, Val] {
	tools.SetFieldValue(&r.ColumnSpanMap, fieldUtil.ColumnSpanFullWhen(full))
	return r
}

// Attributes allows you to provide custom attributes applied inline to your field's <input/> element. On a Live
// field they win over the live attributes Iridium adds (hx-trigger, say), so you can change how it refreshes. A
// class joins the element's own classes.
func (r *InputResolvable[T, Val]) Attributes(attributes templ.Attributes) *InputResolvable[T, Val] {
	tools.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

// AttributesFn is a callback wrapper for Attributes
func (r *InputResolvable[T, Val]) AttributesFn(attributes func(ctx *ctxForm.Field[T]) templ.Attributes) *InputResolvable[T, Val] {
	tools.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

// FormatStateUsing formats this field's rendered state each time it resolves.
// It is presentation-only and does not mutate the form's submitted data.
func (r *InputResolvable[T, Val]) FormatStateUsing(fn func(state Val, ctx *ctxForm.Field[T]) (Val, error)) *InputResolvable[T, Val] {
	r.FormatStateUsingFn = fieldUtil.FieldStateTypeConverter(fn)
	return r
}

// FormatStateUsingArr works like FormatStateUsing without type casting.
func (r *InputResolvable[T, Val]) FormatStateUsingArr(fn func(state []string, ctx *ctxForm.Field[T]) ([]string, error)) *InputResolvable[T, Val] {
	r.FormatStateUsingFn = fn
	return r
}

// MutateStateBeforeValidate allows you to modify the field's state on inital form load.
func (r *InputResolvable[T, Val]) MutateStateBeforeFill(fn func(state Val, ctx *ctxForm.Field[T]) (Val, error)) *InputResolvable[T, Val] {
	r.MutateStateBeforeFillFn = fieldUtil.FieldStateTypeConverter(fn)
	return r
}

// MutateStateBeforeValidate allows you to modify the field's state prior to running validation Rules.
func (r *InputResolvable[T, Val]) MutateStateBeforeValidate(fn func(state Val, ctx *ctxForm.Field[T]) (Val, error)) *InputResolvable[T, Val] {
	r.MutateStateBeforeValidateFn = fieldUtil.FieldStateTypeConverter(fn)
	return r
}

// AfterStateUpdated is a callback that runs after the field's state has been updated. This will run directly if a user
// changes the field value if you applied the Live callback. Updating another field's value using the field 'Set'
// method will run the updated fields AfterStateUpdated callback, but not its rules: they run when the form is
// validated.
func (r *InputResolvable[T, Val]) AfterStateUpdated(fn func(state Val, ctx *ctxForm.Field[T]) (Val, error)) *InputResolvable[T, Val] {
	r.AfterStateUpdatedFn = fieldUtil.FieldStateTypeConverter(fn)
	return r
}

// CheckValueState returns an error when state can't be read as the field's value type (Val); ctx.Set refuses
// such a value.
func (r *InputResolvable[T, Val]) CheckValueState(state []string, ctx *ctxForm.Field[T]) error {
	_, err := ctxForm.ParseState[Val](ctx, state)
	return err
}

// AfterStateUpdatedArr functions the same as AfterStateUpdated it does NO type casting on your behalf. You handle the underlying
// value of the field directly.
func (r *InputResolvable[T, Val]) AfterStateUpdatedArr(fn func(state []string, ctx *ctxForm.Field[T]) ([]string, error)) *InputResolvable[T, Val] {
	r.AfterStateUpdatedFn = fn
	return r
}

// Inline will make your label sit inline with the field input instead of above it.
func (ir *InputResolvable[T, Val]) Inline() *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.InlineBool, true)
	return ir
}

// InlineFn is a callback wrapper for Inline
func (ir *InputResolvable[T, Val]) InlineFn(value func(ctx *ctxForm.Field[T]) bool) *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.InlineBool, value)
	return ir
}

// Hidden hides the field from the form. When enabled, no content will be rendered for this field. See Visible for the inverse.
func (ir *InputResolvable[T, Val]) Hidden() *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.HiddenBool, true)
	return ir
}

// HiddenFn is a callback wrapper for Hidden
func (ir *InputResolvable[T, Val]) HiddenFn(value func(ctx *ctxForm.Field[T]) bool) *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.HiddenBool, value)
	return ir
}

// Visible makes the field visible. By default, all fields are visible. See Hidden for the inverse.
func (ir *InputResolvable[T, Val]) Visible(con ...bool) *InputResolvable[T, Val] {
	if len(con) > 0 {
		tools.SetFieldValue(&ir.HiddenBool, !con[0])
		return ir
	}
	tools.SetFieldValue(&ir.HiddenBool, false)
	return ir
}

// VisibleFn is a callback wrapper for Visible
func (ir *InputResolvable[T, Val]) VisibleFn(value func(ctx *ctxForm.Field[T]) bool) *InputResolvable[T, Val] {
	tools.SetFieldValue(&ir.HiddenBool, func(ctx *ctxForm.Field[T]) bool {
		return !value(ctx)
	})
	return ir
}

// ExactLength fails if any non-empty value is not exactly length runes.
func (ir *InputResolvable[T, Val]) ExactLength(length int) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ExactLength(length))
	return ir
}

// ExactLengthFn is the dynamic variant of ExactLength; resolves the required length per request.
func (ir *InputResolvable[T, Val]) ExactLengthFn(fn func(ctx *ctxForm.Field[T]) (length int, run bool)) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ExactLengthFn(field.AdaptRuleArgs2[T, int, bool](fn)))
	return ir
}

// In fails if any non-empty value is not in the allowed set.
func (ir *InputResolvable[T, Val]) In(allowed ...string) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.In(allowed))
	return ir
}

// InFn is the dynamic variant of In; resolves the allowed set and run flag per request.
func (ir *InputResolvable[T, Val]) InFn(fn func(ctx *ctxForm.Field[T]) (allowed []string, run bool)) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.InFn(field.AdaptRuleArgs2[T, []string, bool](fn)))
	return ir
}

// Is fails if the submitted values differ from expected — useful for asserting a readonly field was not tampered with.
func (ir *InputResolvable[T, Val]) Is(expected []string) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Is(expected))
	return ir
}

// IsFn is the dynamic variant of Is; resolves the expected values per request.
func (ir *InputResolvable[T, Val]) IsFn(fn func(ctx *ctxForm.Field[T]) (expected []string, run bool)) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.IsFn(field.AdaptRuleArgs2[T, []string, bool](fn)))
	return ir
}

// LengthBetween fails if any non-empty value's rune count is outside [min, max].
func (ir *InputResolvable[T, Val]) LengthBetween(min, max int) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LengthBetween(min, max))
	return ir
}

// LengthBetweenFn is the dynamic variant of LengthBetween; resolves min and max per request.
func (ir *InputResolvable[T, Val]) LengthBetweenFn(fn func(ctx *ctxForm.Field[T]) (min, max int, run bool)) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LengthBetweenFn(field.AdaptRuleArgs3[T, int, int, bool](fn)))
	return ir
}

// NoImplicitRules disables the validation rules this field adds on its own
// (its type's, such as an email input's, and those of limits such as
// MaxLength), wherever it is called in the chain.
func (ir *InputResolvable[T, Val]) NoImplicitRules() *InputResolvable[T, Val] {
	ir.ImplicitRulesBool = false
	return ir
}

// NotIn fails if any non-empty value appears in the disallowed set.
func (ir *InputResolvable[T, Val]) NotIn(disallowed ...string) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NotIn(disallowed))
	return ir
}

// NotInFn is the dynamic variant of NotIn; resolves the disallowed set and run flag per request.
func (ir *InputResolvable[T, Val]) NotInFn(fn func(ctx *ctxForm.Field[T]) (disallowed []string, run bool)) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NotInFn(field.AdaptRuleArgs2[T, []string, bool](fn)))
	return ir
}

// Prohibited fails if any non-empty value is submitted for this field.
func (r *InputResolvable[T, Val]) Prohibited() *InputResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Prohibited())
	return r
}

// ProhibitedFn runs Prohibited only when the callback returns true.
func (r *InputResolvable[T, Val]) ProhibitedFn(fn func(ctx *ctxForm.Field[T]) bool) *InputResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Prohibited()))
	return r
}

// Prohibits fails if this field has a value and the named other field also has a value.
func (r *InputResolvable[T, Val]) Prohibits(other string) *InputResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Prohibits(other))
	return r
}

// ProhibitsFn is the dynamic variant of Prohibits; resolves the other field name per request.
func (r *InputResolvable[T, Val]) ProhibitsFn(fn func(ctx *ctxForm.Field[T]) (other string, run bool)) *InputResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.ProhibitsFn(field.AdaptRuleArgs2[T, string, bool](fn)))
	return r
}

// Required marks this field as required and fails if no non-blank value is submitted.
// Also shows a red asterisk indicator on the field label.
func (r *InputResolvable[T, Val]) Required() *InputResolvable[T, Val] {
	tools.SetFieldValue(&r.RequiredBool, true)
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Required())
	return r
}

// RequiredFn conditionally marks the field required based on the callback's return value.
// Drives both the asterisk indicator and the validation rule per request.
func (r *InputResolvable[T, Val]) RequiredFn(fn func(ctx *ctxForm.Field[T]) bool) *InputResolvable[T, Val] {
	tools.SetFieldValue(&r.RequiredBool, fn)
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Required()))
	return r
}

// Rules adds validation rules to run against this field's value, after the
// rules set so far (Required, Email, earlier Rules calls, ...).
func (r *InputResolvable[T, Val]) Rules(fns ...*rules.Rule) *InputResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, fns...)
	return r
}

// RulesFn computes this field's full rule set per request — the dynamic counterpart of Rules(...).
func (r *InputResolvable[T, Val]) RulesFn(fn func(ctx *ctxForm.Field[T]) []*rules.Rule) *InputResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Dynamic(field.AdaptRuleCtx[T, []*rules.Rule](fn)))
	return r
}

// Same fails if this field's values do not exactly match the values of the named other field.
func (ir *InputResolvable[T, Val]) Same(other string) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Same(other))
	return ir
}

// SameFn is the dynamic variant of Same; resolves the other field name per request.
func (ir *InputResolvable[T, Val]) SameFn(fn func(ctx *ctxForm.Field[T]) (other string, run bool)) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.SameFn(field.AdaptRuleArgs2[T, string, bool](fn)))
	return ir
}

// Single fails if more than one value is provided.
func (ir *InputResolvable[T, Val]) Single() *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Single())
	return ir
}

// SingleFn runs Single only when the callback returns true.
func (ir *InputResolvable[T, Val]) SingleFn(fn func(ctx *ctxForm.Field[T]) bool) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Single()))
	return ir
}

// ValidateFn adds a custom validator to this field. The text of the error it
// returns is shown to the user under the field, as it is, so log an internal
// failure and return rules.NewValidationError with a message written for the
// user (docs/forms.md, "A rule's error text is shown to the user").
func (ir *InputResolvable[T, Val]) ValidateFn(fn rules.CustomValidationCallback[T]) *InputResolvable[T, Val] {
	ir.CustomValidationRulesArr = append(ir.CustomValidationRulesArr, rules.Custom[T](fn))
	return ir
}

// Alpha fails if any non-empty value contains a character that is not a letter (a-z, A-Z).
func (ir *InputResolvable[T, Val]) Alpha() *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Alpha())
	return ir
}

// AlphaFn runs Alpha only when the callback returns true.
func (ir *InputResolvable[T, Val]) AlphaFn(fn func(ctx *ctxForm.Field[T]) bool) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Alpha()))
	return ir
}

// AlphaDash fails if any non-empty value contains a character other than letters, digits, hyphens, or underscores.
func (ir *InputResolvable[T, Val]) AlphaDash() *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.AlphaDash())
	return ir
}

// AlphaDashFn runs AlphaDash only when the callback returns true.
func (ir *InputResolvable[T, Val]) AlphaDashFn(fn func(ctx *ctxForm.Field[T]) bool) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.AlphaDash()))
	return ir
}

// AlphaNumeric fails if any non-empty value contains a character that is not a letter or digit.
func (ir *InputResolvable[T, Val]) AlphaNumeric() *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.AlphaNumeric())
	return ir
}

// AlphaNumericFn runs AlphaNumeric only when the callback returns true.
func (ir *InputResolvable[T, Val]) AlphaNumericFn(fn func(ctx *ctxForm.Field[T]) bool) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.AlphaNumeric()))
	return ir
}

// Ascii fails if any byte in any value exceeds the ASCII range (> 127).
func (ir *InputResolvable[T, Val]) Ascii() *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Ascii())
	return ir
}

// AsciiFn runs Ascii only when the callback returns true.
func (ir *InputResolvable[T, Val]) AsciiFn(fn func(ctx *ctxForm.Field[T]) bool) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Ascii()))
	return ir
}

// DoesntEndWith fails if any non-empty value ends with one of the given suffixes.
func (ir *InputResolvable[T, Val]) DoesntEndWith(suffixes ...string) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DoesntEndWith(suffixes...))
	return ir
}

// DoesntEndWithFn is the dynamic variant of DoesntEndWith; resolves the suffix set per request.
func (ir *InputResolvable[T, Val]) DoesntEndWithFn(fn func(ctx *ctxForm.Field[T]) (suffixes []string, run bool)) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DoesntEndWithFn(field.AdaptRuleArgs2[T, []string, bool](fn)))
	return ir
}

// DoesntStartWith fails if any non-empty value begins with one of the given prefixes.
func (ir *InputResolvable[T, Val]) DoesntStartWith(prefixes ...string) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DoesntStartWith(prefixes...))
	return ir
}

// DoesntStartWithFn is the dynamic variant of DoesntStartWith; resolves the prefix set per request.
func (ir *InputResolvable[T, Val]) DoesntStartWithFn(fn func(ctx *ctxForm.Field[T]) (prefixes []string, run bool)) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DoesntStartWithFn(field.AdaptRuleArgs2[T, []string, bool](fn)))
	return ir
}

// EndsWith fails if any non-empty value does not end with at least one of the given suffixes.
func (ir *InputResolvable[T, Val]) EndsWith(suffixes ...string) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.EndsWith(suffixes...))
	return ir
}

// EndsWithFn is the dynamic variant of EndsWith; resolves the suffix set per request.
func (ir *InputResolvable[T, Val]) EndsWithFn(fn func(ctx *ctxForm.Field[T]) (suffixes []string, run bool)) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.EndsWithFn(field.AdaptRuleArgs2[T, []string, bool](fn)))
	return ir
}

// IPAddress fails if any non-empty value is not a valid IPv4 or IPv6 address.
func (ir *InputResolvable[T, Val]) IPAddress() *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.IPAddress())
	return ir
}

// IPAddressFn runs IPAddress only when the callback returns true.
func (ir *InputResolvable[T, Val]) IPAddressFn(fn func(ctx *ctxForm.Field[T]) bool) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.IPAddress()))
	return ir
}

// IPAddressWithPort fails if any non-empty value is not a valid IP address with a port.
func (ir *InputResolvable[T, Val]) IPAddressWithPort() *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.IPAddressWithPort())
	return ir
}

// IPAddressWithPortFn runs IPAddressWithPort only when the callback returns true.
func (ir *InputResolvable[T, Val]) IPAddressWithPortFn(fn func(ctx *ctxForm.Field[T]) bool) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.IPAddressWithPort()))
	return ir
}

// JSON fails if any non-empty value is not valid JSON.
func (ir *InputResolvable[T, Val]) JSON() *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.JSON())
	return ir
}

// JSONFn runs JSON only when the callback returns true.
func (ir *InputResolvable[T, Val]) JSONFn(fn func(ctx *ctxForm.Field[T]) bool) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.JSON()))
	return ir
}

// Lowercase fails if any value is not entirely lowercase.
func (ir *InputResolvable[T, Val]) Lowercase() *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Lowercase())
	return ir
}

// LowercaseFn runs Lowercase only when the callback returns true.
func (ir *InputResolvable[T, Val]) LowercaseFn(fn func(ctx *ctxForm.Field[T]) bool) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Lowercase()))
	return ir
}

// NotRegex fails if any non-empty value matches the supplied regular expression: the reverse of Regex.
func (ir *InputResolvable[T, Val]) NotRegex(pattern string) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NotRegex(pattern))
	return ir
}

// NotRegexFn is the dynamic variant of NotRegex; resolves the pattern per request.
func (ir *InputResolvable[T, Val]) NotRegexFn(fn func(ctx *ctxForm.Field[T]) (pattern string, run bool)) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NotRegexFn(field.AdaptRuleArgs2[T, string, bool](fn)))
	return ir
}

// Regex fails if any non-empty value does not match the supplied regular expression.
// Use anchors when the entire value must match, such as ^[A-Za-z-]+$.
func (ir *InputResolvable[T, Val]) Regex(pattern string) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Regex(pattern))
	return ir
}

// RegexFn is the dynamic variant of Regex; resolves the pattern per request.
func (ir *InputResolvable[T, Val]) RegexFn(fn func(ctx *ctxForm.Field[T]) (pattern string, run bool)) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.RegexFn(field.AdaptRuleArgs2[T, string, bool](fn)))
	return ir
}

// StartsWith fails if any non-empty value does not begin with at least one of the given prefixes.
func (ir *InputResolvable[T, Val]) StartsWith(prefixes ...string) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.StartsWith(prefixes...))
	return ir
}

// StartsWithFn is the dynamic variant of StartsWith; resolves the prefix set per request.
func (ir *InputResolvable[T, Val]) StartsWithFn(fn func(ctx *ctxForm.Field[T]) (prefixes []string, run bool)) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.StartsWithFn(field.AdaptRuleArgs2[T, []string, bool](fn)))
	return ir
}

// Uppercase fails if any value is not entirely uppercase.
func (ir *InputResolvable[T, Val]) Uppercase() *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Uppercase())
	return ir
}

// UppercaseFn runs Uppercase only when the callback returns true.
func (ir *InputResolvable[T, Val]) UppercaseFn(fn func(ctx *ctxForm.Field[T]) bool) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Uppercase()))
	return ir
}

// Decimals fails if any non-empty value has more than maxPlaces decimal digits.
func (ir *InputResolvable[T, Val]) Decimals(maxPlaces int) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Decimals(maxPlaces))
	return ir
}

// DecimalsFn is the dynamic variant of Decimals; resolves the max decimal places per request.
func (ir *InputResolvable[T, Val]) DecimalsFn(fn func(ctx *ctxForm.Field[T]) (maxPlaces int, run bool)) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DecimalsFn(field.AdaptRuleArgs2[T, int, bool](fn)))
	return ir
}

// Digits fails if any non-empty value is not exactly n numeric digits long.
func (ir *InputResolvable[T, Val]) Digits(length int) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Digits(length))
	return ir
}

// DigitsFn is the dynamic variant of Digits; resolves the required digit count per request.
func (ir *InputResolvable[T, Val]) DigitsFn(fn func(ctx *ctxForm.Field[T]) (n int, run bool)) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DigitsFn(field.AdaptRuleArgs2[T, int, bool](fn)))
	return ir
}

// Equals fails if any non-empty float value differs from target by more than epsilon (default 1e-9).
func (ir *InputResolvable[T, Val]) Equals(target float64, epsilon ...float64) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Equals(target, epsilon...))
	return ir
}

// EqualsFn is the dynamic variant of Equals (uses default epsilon); resolves the target per request.
func (ir *InputResolvable[T, Val]) EqualsFn(fn func(ctx *ctxForm.Field[T]) (target float64, run bool)) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.EqualsFn(field.AdaptRuleArgs2[T, float64, bool](fn)))
	return ir
}

// EqualsInteger fails if any non-empty value does not equal target as an integer.
func (ir *InputResolvable[T, Val]) EqualsInteger(target int64) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.EqualsInteger(target))
	return ir
}

// EqualsIntegerFn is the dynamic variant of EqualsInteger; resolves the target per request.
func (ir *InputResolvable[T, Val]) EqualsIntegerFn(fn func(ctx *ctxForm.Field[T]) (target int64, run bool)) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.EqualsIntegerFn(field.AdaptRuleArgs2[T, int64, bool](fn)))
	return ir
}

// GreaterThan fails if any non-empty float value is not strictly greater than threshold.
func (ir *InputResolvable[T, Val]) GreaterThan(target float64) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.GreaterThan(target))
	return ir
}

// GreaterThanFn is the dynamic variant of GreaterThan; resolves the threshold per request.
func (ir *InputResolvable[T, Val]) GreaterThanFn(fn func(ctx *ctxForm.Field[T]) (threshold float64, run bool)) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.GreaterThanFn(field.AdaptRuleArgs2[T, float64, bool](fn)))
	return ir
}

// GreaterThanOrEqual fails if any non-empty float value is less than threshold (with epsilon tolerance).
func (ir *InputResolvable[T, Val]) GreaterThanOrEqual(target float64, epsilon ...float64) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.GreaterThanOrEqual(target, epsilon...))
	return ir
}

// GreaterThanOrEqualFn is the dynamic variant of GreaterThanOrEqual (uses default epsilon); resolves the threshold per request.
func (ir *InputResolvable[T, Val]) GreaterThanOrEqualFn(fn func(ctx *ctxForm.Field[T]) (threshold float64, run bool)) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.GreaterThanOrEqualFn(field.AdaptRuleArgs2[T, float64, bool](fn)))
	return ir
}

// LessThan fails if any non-empty float value is not strictly less than threshold.
func (ir *InputResolvable[T, Val]) LessThan(target float64) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LessThan(target))
	return ir
}

// LessThanFn is the dynamic variant of LessThan; resolves the threshold per request.
func (ir *InputResolvable[T, Val]) LessThanFn(fn func(ctx *ctxForm.Field[T]) (threshold float64, run bool)) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LessThanFn(field.AdaptRuleArgs2[T, float64, bool](fn)))
	return ir
}

// LessThanOrEqual fails if any non-empty float value exceeds threshold (with epsilon tolerance).
func (ir *InputResolvable[T, Val]) LessThanOrEqual(target float64, epsilon ...float64) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LessThanOrEqual(target, epsilon...))
	return ir
}

// LessThanOrEqualFn is the dynamic variant of LessThanOrEqual (uses default epsilon); resolves the threshold per request.
func (ir *InputResolvable[T, Val]) LessThanOrEqualFn(fn func(ctx *ctxForm.Field[T]) (threshold float64, run bool)) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LessThanOrEqualFn(field.AdaptRuleArgs2[T, float64, bool](fn)))
	return ir
}

// NumberBetween fails if any non-empty numeric value is outside [min, max].
func (ir *InputResolvable[T, Val]) NumberBetween(min, max float64) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NumberBetween(min, max))
	return ir
}

// NumberBetweenFn is the dynamic variant of NumberBetween; resolves min and max per request.
func (ir *InputResolvable[T, Val]) NumberBetweenFn(fn func(ctx *ctxForm.Field[T]) (min, max float64, run bool)) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NumberBetweenFn(field.AdaptRuleArgs3[T, float64, float64, bool](fn)))
	return ir
}

// Numeric fails if any non-empty value cannot be parsed as an integer or decimal number.
func (ir *InputResolvable[T, Val]) Numeric() *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Numeric())
	return ir
}

// NumericFn runs Numeric only when the callback returns true.
func (ir *InputResolvable[T, Val]) NumericFn(fn func(ctx *ctxForm.Field[T]) bool) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Numeric()))
	return ir
}

// Step fails if any non-empty value is not a multiple of step.
func (ir *InputResolvable[T, Val]) Step(step float64, epsilon ...float64) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Step(step, epsilon...))
	return ir
}

// StepFn is the dynamic variant of Step; resolves the step size per request.
func (ir *InputResolvable[T, Val]) StepFn(fn func(ctx *ctxForm.Field[T]) (step float64, run bool)) *InputResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.StepFn(field.AdaptRuleArgs2[T, float64, bool](fn)))
	return ir
}

// END GENERATED METHODS
