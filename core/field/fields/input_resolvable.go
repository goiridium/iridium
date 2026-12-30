package fields

import (
	"time"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium/core/blocks/bfield"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/field/fieldutil"
	"github.com/goiridium/iridium/core/types"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/fields/config"
	"github.com/goiridium/iridium/core/rules"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/internal/registry"
)

type InputResolvable[T core.Model] struct {
	*field.BaseFormFieldResolvable[T]
	*bfield.InputBlockResolvable[*ctxform.Field[T]]
	// patternRule is the server rule mirroring the pattern attribute, kept so
	// that a later Pattern or PatternFn call replaces it. It applies while the
	// field's implicit rules do.
	patternRule *rules.Rule
	// integerBool marks a field whose value is an integer: a number input
	// refuses fractions while the field's implicit rules apply.
	integerBool bool
	// numberState is the number the field's state must read as; see
	// setNumberState.
	numberState numberState
	// KeepSpacesBool saves the spaces around the text as typed.
	KeepSpacesBool tools.Resolvable[*ctxform.Field[T], bool]
}

func NewInput[T core.Model](name string) *InputResolvable[T] {
	registerInput[T]()
	return &InputResolvable[T]{
		BaseFormFieldResolvable: field.NewBaseFormFieldResolvable[T](name),
		InputBlockResolvable:    bfield.NewInputBlockResolvable[*ctxform.Field[T]](),
	}
}

// PostfixIcon accepts an icon to render after the text within a text input.
func (ir *InputResolvable[T]) PostfixIcon(icon *icon.Icon) *InputResolvable[T] {
	tools.SetFieldValue(&ir.PostfixIconObj, icon)
	return ir
}

// PostfixIconFn is the per-request variant of PostfixIcon.
func (ir *InputResolvable[T]) PostfixIconFn(icon func(ctx *ctxform.Field[T]) (*icon.Icon, error)) *InputResolvable[T] {
	tools.SetFieldValue(&ir.PostfixIconObj, icon)
	return ir
}

// PrefixIcon accepts an icon to render before the text within a text input.
func (ir *InputResolvable[T]) PrefixIcon(icon *icon.Icon) *InputResolvable[T] {
	tools.SetFieldValue(&ir.PrefixIconObj, icon)
	return ir
}

// PrefixIconFn is the per-request variant of PrefixIcon.
func (ir *InputResolvable[T]) PrefixIconFn(icon func(ctx *ctxform.Field[T]) (*icon.Icon, error)) *InputResolvable[T] {
	tools.SetFieldValue(&ir.PrefixIconObj, icon)
	return ir
}

// Email sets the html input type to 'email'
func (ir *InputResolvable[T]) Email() *InputResolvable[T] {
	tools.SetFieldValue(&ir.TypeStr, config.EmailInputType.String())
	return ir
}

// Password sets the html input type to 'password'. It also adds an eye icon that allows the password to be revealed by users.
func (ir *InputResolvable[T]) Password() *InputResolvable[T] {
	tools.SetFieldValue(&ir.TypeStr, config.PasswordInputType.String())
	return ir
}

// VisualPassword masks the input and adds a reveal control without changing
// its HTML type or identifying it to the browser as a credential field.
func (ir *InputResolvable[T]) VisualPassword(on ...bool) *InputResolvable[T] {
	tools.SetFieldValue(&ir.VisualPasswordBool, len(on) == 0 || on[0])
	return ir
}

// VisualPasswordFn resolves the presentation-only password treatment for the
// current request.
func (ir *InputResolvable[T]) VisualPasswordFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *InputResolvable[T] {
	tools.SetFieldValue(&ir.VisualPasswordBool, fn)
	return ir
}

// KeepSpaces saves the spaces around the text as they were typed. By default
// a text input drops them, before its rules run: Required refuses a box of
// spaces, and MinLength counts what is saved. A password's always stay
// (Password, VisualPassword), as do a TextArea's, and those of a stored value
// the user leaves alone.
func (ir *InputResolvable[T]) KeepSpaces(on ...bool) *InputResolvable[T] {
	tools.SetFieldValue(&ir.KeepSpacesBool, len(on) == 0 || on[0])
	return ir
}

// KeepSpacesFn is the per-request variant of KeepSpaces.
func (ir *InputResolvable[T]) KeepSpacesFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *InputResolvable[T] {
	tools.SetFieldValue(&ir.KeepSpacesBool, fn)
	return ir
}

// Text set the html input type to 'text'. This is the default input type.
func (ir *InputResolvable[T]) Text() *InputResolvable[T] {
	tools.SetFieldValue(&ir.TypeStr, config.TextInputType.String())
	return ir
}

// Number sets the html input type to 'number'. The value is stored in the
// model field's own type: a float field keeps decimals, and on an integer
// field the input steps by 1, unless NumericStep sets another step, and
// refuses fractions.
//
// An As callback (DefaultValueAs, AfterStateUpdatedAs, ...) names the type its
// state is read as, so one that takes an int or a float64 reads the number:
// AfterStateUpdatedAs(func(state int, ...)). ctx.Set refuses a value that isn't
// a number.
func (ir *InputResolvable[T]) Number() *InputResolvable[T] {
	tools.SetFieldValue(&ir.TypeStr, config.NumberInputType.String())
	ir.setNumberState(numberStateNumber)
	return ir
}

// Integer is Number for whole numbers: the input steps by 1 and refuses
// fractions, and ctx.Set refuses a value that isn't an integer.
func (ir *InputResolvable[T]) Integer() *InputResolvable[T] {
	tools.SetFieldValue(&ir.TypeStr, config.NumberInputType.String())
	tools.SetFieldValue(&ir.NumericStepFlt, 1.0)
	ir.integerBool = true
	ir.setNumberState(numberStateInt)
	return ir
}

// NullableInteger is Integer for a field that may be empty: an As callback
// that takes a *int gets nil when the input is empty.
func (ir *InputResolvable[T]) NullableInteger() *InputResolvable[T] {
	tools.SetFieldValue(&ir.TypeStr, config.NumberInputType.String())
	tools.SetFieldValue(&ir.NumericStepFlt, 1.0)
	ir.integerBool = true
	ir.setNumberState(numberStateNullableInt)
	return ir
}

// Float is Number for decimals: an As callback that takes a float32 reads
// the number. ctx.Set refuses a value that isn't a number.
func (ir *InputResolvable[T]) Float() *InputResolvable[T] {
	tools.SetFieldValue(&ir.TypeStr, config.NumberInputType.String())
	ir.setNumberState(numberStateFloat)
	return ir
}

// NullableFloat is Float for a field that may be empty: an As callback
// that takes a *float32 gets nil when the input is empty.
func (ir *InputResolvable[T]) NullableFloat() *InputResolvable[T] {
	tools.SetFieldValue(&ir.TypeStr, config.NumberInputType.String())
	ir.setNumberState(numberStateNullableFloat)
	return ir
}

// numberState is the number a field's state must read as once Number,
// Integer, Float or a nullable variant was called on it.
type numberState uint8

const (
	numberStateNone numberState = iota
	numberStateNumber
	numberStateInt
	numberStateNullableInt
	numberStateFloat
	numberStateNullableFloat
)

// setNumberState records the number the field's state must read as, and
// that the field holds a number, for the check of its typed callbacks.
func (ir *InputResolvable[T]) setNumberState(state numberState) {
	ir.numberState = state
	ir.FieldNode().HoldsNumber()
}

// CheckValueState returns an error when the state of a number input can't be
// read as its number; ctx.Set refuses such a value. A text input takes any
// text.
func (ir *InputResolvable[T]) CheckValueState(state []string, ctx *ctxform.Field[T]) error {
	return checkNumberState(ctx.ParseStateFn, ir.numberState, state)
}

// NumericStep sets the step attribute on numeric type inputs. You should apply Number when in use as well.
func (ir *InputResolvable[T]) NumericStep(step float64) *InputResolvable[T] {
	tools.SetFieldValue(&ir.NumericStepFlt, step)
	return ir
}

// NumericStepFn is the per-request variant of NumericStep.
func (ir *InputResolvable[T]) NumericStepFn(step func(ctx *ctxform.Field[T]) (float64, error)) *InputResolvable[T] {
	tools.SetFieldValue(&ir.NumericStepFlt, step)
	return ir
}

// Autocomplete tells browsers and password managers what the input holds, in the autofill tokens of its
// autocomplete attribute: Autocomplete("username"), Autocomplete("shipping", "street-address"). Without tokens
// it lets the browser fill the input in as it sees fit ("on"); Autocomplete("off"), the default, asks it not to.
// An autocomplete of your own in Attributes takes its place.
func (ir *InputResolvable[T]) Autocomplete(tokens ...string) *InputResolvable[T] {
	tools.SetFieldValue(&ir.AutocompleteStr, bfield.Autocomplete(tokens...))
	return ir
}

// AutocompleteFn is the per-request variant of Autocomplete. It returns the attribute: "on", "off" or the
// tokens with a space between them; "" is the default, off.
func (ir *InputResolvable[T]) AutocompleteFn(value func(ctx *ctxform.Field[T]) (string, error)) *InputResolvable[T] {
	tools.SetFieldValue(&ir.AutocompleteStr, value)
	return ir
}

// Clearable renders a clear (X) control at the input's far right that empties
// the input via Alpine when clicked.
func (ir *InputResolvable[T]) Clearable(on ...bool) *InputResolvable[T] {
	tools.SetFieldValue(&ir.ClearableBool, len(on) == 0 || on[0])
	return ir
}

// ClearableFn is the per-request variant of Clearable.
func (ir *InputResolvable[T]) ClearableFn(value func(ctx *ctxform.Field[T]) (bool, error)) *InputResolvable[T] {
	tools.SetFieldValue(&ir.ClearableBool, value)
	return ir
}

// Telephone sets the html input type to 'tel'
func (ir *InputResolvable[T]) Telephone() *InputResolvable[T] {
	tools.SetFieldValue(&ir.TypeStr, config.TelephoneInputType.String())
	return ir
}

// URL sets the html input type to 'url'. The server then accepts only an
// absolute http or https URL with a host (rules.URL), since the browser's
// check lets javascript: and data: URLs through; add rules.URL with other
// schemes through Rules and NoImplicitRules to allow them. The rule follows
// the input's type, so Type and TypeFn set to url add it too.
func (ir *InputResolvable[T]) URL() *InputResolvable[T] {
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
func (ir *InputResolvable[T]) Pattern(pattern string) *InputResolvable[T] {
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
func (ir *InputResolvable[T]) PatternFn(fn func(ctx *ctxform.Field[T]) (string, error)) *InputResolvable[T] {
	tools.SetFieldValue(&ir.PatternStr, fn)

	ir.setPatternRule(rules.RegexFn(field.AdaptRuleArgs2[T, string]("PatternFn", func(ctx *ctxform.Field[T]) (string, bool, error) {
		pattern, err := fn(ctx)
		return wholeValuePattern(pattern), pattern != "", err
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
func (ir *InputResolvable[T]) setPatternRule(rule *rules.Rule) {
	ir.patternRule = rule
}

// Type programmatically sets the html input's type.
func (ir *InputResolvable[T]) Type(t config.InputType) *InputResolvable[T] {
	tools.SetFieldValue(&ir.TypeStr, t.String())
	return ir
}

// TypeFn is a per-request callback that sets the html input's type.
// This method overrides any of the preset type methods like Email(), Password(), Text(), Number(), Telephone(), and URL().
func (ir *InputResolvable[T]) TypeFn(fn func(ctx *ctxform.Field[T]) (config.InputType, error)) *InputResolvable[T] {
	tools.SetFieldValue(&ir.TypeStr, tools.MapFn(fn, config.InputType.String))
	return ir
}

// ModeNone sets the html input type's mode to 'none'
func (ir *InputResolvable[T]) ModeNone() *InputResolvable[T] {
	tools.SetFieldValue(&ir.ModeStr, config.NoneInputMode.String())
	return ir
}

// ModeText sets the html input type's mode to 'text'
func (ir *InputResolvable[T]) ModeText() *InputResolvable[T] {
	tools.SetFieldValue(&ir.ModeStr, config.TextInputMode.String())
	return ir
}

// ModeDecimal sets the html input type's mode to 'decimal'
func (ir *InputResolvable[T]) ModeDecimal() *InputResolvable[T] {
	tools.SetFieldValue(&ir.ModeStr, config.DecimalInputMode.String())
	return ir
}

// ModeNumeric sets the html input type's mode to 'numeric'
func (ir *InputResolvable[T]) ModeNumeric() *InputResolvable[T] {
	tools.SetFieldValue(&ir.ModeStr, config.NumericInputMode.String())
	return ir
}

// ModeTelephone sets the html input type's mode to 'tel'
func (ir *InputResolvable[T]) ModeTelephone() *InputResolvable[T] {
	tools.SetFieldValue(&ir.ModeStr, config.TelephoneInputMode.String())
	return ir
}

// ModeSearch sets the html input type's mode to 'search'
func (ir *InputResolvable[T]) ModeSearch() *InputResolvable[T] {
	tools.SetFieldValue(&ir.ModeStr, config.SearchInputMode.String())
	return ir
}

// ModeEmail sets the html input type's mode to 'email'
func (ir *InputResolvable[T]) ModeEmail() *InputResolvable[T] {
	tools.SetFieldValue(&ir.ModeStr, config.EmailInputMode.String())
	return ir
}

// ModeURL sets the html input type's mode to 'url'
func (ir *InputResolvable[T]) ModeURL() *InputResolvable[T] {
	tools.SetFieldValue(&ir.ModeStr, config.URLInputMode.String())
	return ir
}

// Mode programmatically sets the html input's mode attribute.
func (ir *InputResolvable[T]) Mode(mode config.InputMode) *InputResolvable[T] {
	tools.SetFieldValue(&ir.ModeStr, mode.String())
	return ir
}

// ModeFn is a per-request callback that sets the mode attribute for the input.
func (ir *InputResolvable[T]) ModeFn(fn func(ctx *ctxform.Field[T]) (config.InputMode, error)) *InputResolvable[T] {
	tools.SetFieldValue(&ir.ModeStr, tools.MapFn(fn, config.InputMode.String))
	return ir
}

func (ir *InputResolvable[T]) MaxValue(val float64) *InputResolvable[T] {
	tools.SetFieldValue(&ir.MaxValueFlt, val)
	ir.MaxValueSetBool = true
	return ir
}

func (ir *InputResolvable[T]) MaxValueFn(val func(ctx *ctxform.Field[T]) (float64, error)) *InputResolvable[T] {
	tools.SetFieldValue(&ir.MaxValueFlt, val)
	ir.MaxValueSetBool = true
	return ir
}

func (ir *InputResolvable[T]) MinValue(val float64) *InputResolvable[T] {
	tools.SetFieldValue(&ir.MinValueFlt, val)
	ir.MinValueSetBool = true
	return ir
}

func (ir *InputResolvable[T]) MinValueFn(val func(ctx *ctxform.Field[T]) (float64, error)) *InputResolvable[T] {
	tools.SetFieldValue(&ir.MinValueFlt, val)
	ir.MinValueSetBool = true
	return ir
}

func (ir *InputResolvable[T]) Length(length int) *InputResolvable[T] {
	tools.SetFieldValue(&ir.MaxLengthInt, length)
	ir.FieldNode().SetMaxLength(length)
	tools.SetFieldValue(&ir.MinLengthInt, length)
	return ir
}

func (ir *InputResolvable[T]) LengthFn(length func(ctx *ctxform.Field[T]) (int, error)) *InputResolvable[T] {
	tools.SetFieldValue(&ir.MaxLengthInt, length)
	ir.FieldNode().SetMaxLength(0)
	tools.SetFieldValue(&ir.MinLengthInt, length)
	return ir
}

func (ir *InputResolvable[T]) MinLength(length int) *InputResolvable[T] {
	tools.SetFieldValue(&ir.MinLengthInt, length)
	return ir
}

func (ir *InputResolvable[T]) MinLengthFn(length func(ctx *ctxform.Field[T]) (int, error)) *InputResolvable[T] {
	tools.SetFieldValue(&ir.MinLengthInt, length)
	return ir
}

// MaxLength is the most characters the input takes. A form takes at most
// FormStateLimits.MaxStringBytes of one value (64 KB unless the app's config
// says otherwise), so a longer limit stops the app as it starts.
func (ir *InputResolvable[T]) MaxLength(length int) *InputResolvable[T] {
	tools.SetFieldValue(&ir.MaxLengthInt, length)
	ir.FieldNode().SetMaxLength(length)
	return ir
}

func (ir *InputResolvable[T]) MaxLengthFn(length func(ctx *ctxform.Field[T]) (int, error)) *InputResolvable[T] {
	tools.SetFieldValue(&ir.MaxLengthInt, length)
	ir.FieldNode().SetMaxLength(0)
	return ir
}

func (ir *InputResolvable[T]) Placeholder(placeholder string) *InputResolvable[T] {
	tools.SetFieldValue(&ir.PlaceholderStr, placeholder)
	return ir
}

func (ir *InputResolvable[T]) PlaceholderFn(placeholder func(ctx *ctxform.Field[T]) (string, error)) *InputResolvable[T] {
	tools.SetFieldValue(&ir.PlaceholderStr, placeholder)
	return ir
}

func (ir *InputResolvable[T]) Resolve(ctx *ctxform.Field[T]) field.IField {
	return registry.MustResolveConcreteWithContext[*InputResolvable[T], *InputConcrete, *ctxform.Field[T]](
		ctx, resolvers.InputResolver, ir,
	)
}

func (ir *InputResolvable[T]) Copy() field.IFormFieldResolvable[T] {
	return &InputResolvable[T]{
		BaseFormFieldResolvable: ir.BaseFormFieldResolvable.Copy(),
		InputBlockResolvable:    ir.InputBlockResolvable.Clone(),
		patternRule:             ir.patternRule,
		integerBool:             ir.integerBool,
		numberState:             ir.numberState,
		KeepSpacesBool:          ir.KeepSpacesBool,
	}
}

// GENERATED METHODS - DO NOT EDIT MANUALLY
// Generated by: go run internal/cmd/genbuilders/main.go
// To regenerate: go generate ./...

func (r *InputResolvable[T]) Relationship(relation field.Relationship) *InputResolvable[T] {
	r.RelationshipObj = relation
	return r
}

// Live make changes to this field trigger a server request to run your field's validation and AfterStateUpdated functions.
func (r *InputResolvable[T]) Live(on ...bool) *InputResolvable[T] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, len(on) == 0 || on[0])
	return r
}

// LiveFn is a callback wrapper for Live
func (r *InputResolvable[T]) LiveFn(value func(ctx *ctxform.Field[T]) (bool, error)) *InputResolvable[T] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, value)
	return r
}

// LiveOnBlur makes this field live, as Live does, but a text field sends its change once, when the user leaves it,
// instead of while they type. A toggle, select or picker sends each change as it is made either way.
// LiveOnBlur(false) makes the field not live, as LiveOnBlurFn does when it returns false.
func (r *InputResolvable[T]) LiveOnBlur(on ...bool) *InputResolvable[T] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, len(on) == 0 || on[0])
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveOnBlurBool, len(on) == 0 || on[0])
	return r
}

// LiveOnBlurFn is a callback wrapper for LiveOnBlur: the field is live on blur when it returns true, and not live
// otherwise.
func (r *InputResolvable[T]) LiveOnBlurFn(value func(ctx *ctxform.Field[T]) (bool, error)) *InputResolvable[T] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, value)
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveOnBlurBool, value)
	return r
}

// Broadcast emits client-side field-change events for this field.
func (r *InputResolvable[T]) Broadcast(on ...bool) *InputResolvable[T] {
	tools.SetFieldValue(&r.BroadcastBool, len(on) == 0 || on[0])
	return r
}

// BroadcastFn is a callback wrapper for Broadcast.
func (r *InputResolvable[T]) BroadcastFn(value func(ctx *ctxform.Field[T]) (bool, error)) *InputResolvable[T] {
	tools.SetFieldValue(&r.BroadcastBool, value)
	return r
}

// Debounce waits d after the last change before a Live field sends it, so a text field doesn't send a request
// per keystroke.
func (r *InputResolvable[T]) Debounce(d time.Duration) *InputResolvable[T] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.DebounceMsInt, uint(max(tools.Milliseconds(d), 0)))
	return r
}

// DebounceFn is a callback wrapper for Debounce
func (r *InputResolvable[T]) DebounceFn(fn func(ctx *ctxform.Field[T]) (time.Duration, error)) *InputResolvable[T] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.DebounceMsInt, func(ctx *ctxform.Field[T]) (uint, error) {
		d, err := fn(ctx)
		return uint(max(tools.Milliseconds(d), 0)), err
	})
	return r
}

// Label sets the field's label. Without one, the label is the field's name in
// words: "First name" for FirstName, "City" for Address.City.
func (r *InputResolvable[T]) Label(label string) *InputResolvable[T] {
	tools.SetFieldValue(&r.LabelStr, label)
	return r
}

// LabelFn is a callback wrapper for Label
func (r *InputResolvable[T]) LabelFn(label func(ctx *ctxform.Field[T]) (string, error)) *InputResolvable[T] {
	tools.SetFieldValue(&r.LabelStr, label)
	return r
}

// Tooltip is a method to set the tooltip for a particular field
func (r *InputResolvable[T]) Tooltip(tip string) *InputResolvable[T] {
	tools.SetFieldValue(&r.TooltipStr, tip)
	return r
}

// TooltipFn is a callback alias for Tooltip
func (r *InputResolvable[T]) TooltipFn(fn func(ctx *ctxform.Field[T]) (string, error)) *InputResolvable[T] {
	tools.SetFieldValue(&r.TooltipStr, fn)
	return r
}

// Description is a method to set the description for a particular field
func (r *InputResolvable[T]) Description(description string) *InputResolvable[T] {
	tools.SetFieldValue(&r.DescriptionStr, description)
	return r
}

// DescriptionFn is a callback alias for Description
func (r *InputResolvable[T]) DescriptionFn(fn func(ctx *ctxform.Field[T]) (string, error)) *InputResolvable[T] {
	tools.SetFieldValue(&r.DescriptionStr, fn)
	return r
}

// HideRequired hides the required indicator without changing validation.
func (r *InputResolvable[T]) HideRequired(on ...bool) *InputResolvable[T] {
	tools.SetFieldValue(&r.HideRequiredBool, len(on) == 0 || on[0])
	return r
}

// HideRequiredFn is a callback wrapper for HideRequired.
func (r *InputResolvable[T]) HideRequiredFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *InputResolvable[T] {
	tools.SetFieldValue(&r.HideRequiredBool, fn)
	return r
}

// DefaultValue allows you to set a default value for your field.
func (r *InputResolvable[T]) DefaultValue(value string) *InputResolvable[T] {
	field.NoteStateType[T, string](r.FieldNode(), "DefaultValue")
	tools.SetFieldValue(&r.DefaultValueArr, fieldutil.DefaultValueFnTypeConverter(func(ctx *ctxform.Field[T]) (string, error) {
		return value, nil
	}))
	return r
}

// DefaultValueAs is DefaultValue for a state read as another type S, which the argument names: a
// number on an Integer() input, a []string on a Multiple() field. A form's
// Schema refuses a type the field can't hold.
func (r *InputResolvable[T]) DefaultValueAs[S types.Value](value S) *InputResolvable[T] {
	field.NoteStateType[T, S](r.FieldNode(), "DefaultValueAs")
	tools.SetFieldValue(&r.DefaultValueArr, fieldutil.DefaultValueFnTypeConverter(func(ctx *ctxform.Field[T]) (S, error) {
		return value, nil
	}))
	return r
}

// DefaultValueFn is a callback wrapper for DefaultValue
func (r *InputResolvable[T]) DefaultValueFn(fn func(ctx *ctxform.Field[T]) (string, error)) *InputResolvable[T] {
	field.NoteStateType[T, string](r.FieldNode(), "DefaultValueFn")
	tools.SetFieldValue(&r.DefaultValueArr, fieldutil.DefaultValueFnTypeConverter(fn))
	return r
}

// DefaultValueFnAs is DefaultValueFn for a state read as another type S, which the argument names: a
// number on an Integer() input, a []string on a Multiple() field. A form's
// Schema refuses a type the field can't hold.
func (r *InputResolvable[T]) DefaultValueFnAs[S types.Value](fn func(ctx *ctxform.Field[T]) (S, error)) *InputResolvable[T] {
	field.NoteStateType[T, S](r.FieldNode(), "DefaultValueFnAs")
	tools.SetFieldValue(&r.DefaultValueArr, fieldutil.DefaultValueFnTypeConverter(fn))
	return r
}

// Disabled allows you to disable your field. Disabled fields still travel with
// the form state during HTMX requests, but they skip validation and are not
// dehydrated into the model.
func (r *InputResolvable[T]) Disabled(on ...bool) *InputResolvable[T] {
	tools.SetFieldValue(&r.DisabledBool, len(on) == 0 || on[0])
	return r
}

// DisabledFn is a callback wrapper for Disabled
func (r *InputResolvable[T]) DisabledFn(value func(ctx *ctxform.Field[T]) (bool, error)) *InputResolvable[T] {
	tools.SetFieldValue(&r.DisabledBool, value)
	return r
}

// ReadOnly keeps the field in the form state while preventing normal browser
// edits. Readonly fields skip validation and only update the model when
// Dehydrated is also enabled.
func (r *InputResolvable[T]) ReadOnly(on ...bool) *InputResolvable[T] {
	tools.SetFieldValue(&r.ReadOnlyBool, len(on) == 0 || on[0])
	return r
}

// ReadOnlyFn is a callback wrapper for ReadOnly
func (r *InputResolvable[T]) ReadOnlyFn(value func(ctx *ctxform.Field[T]) (bool, error)) *InputResolvable[T] {
	tools.SetFieldValue(&r.ReadOnlyBool, value)
	return r
}

// Dehydrated allows a readonly field to write its current form-state value
// back into the model. Its rules still run while it is read-only, since that
// value is saved.
func (r *InputResolvable[T]) Dehydrated(on ...bool) *InputResolvable[T] {
	tools.SetFieldValue(&r.DehydratedBool, len(on) == 0 || on[0])
	return r
}

// DehydratedFn is a callback wrapper for Dehydrated.
func (r *InputResolvable[T]) DehydratedFn(value func(ctx *ctxform.Field[T]) (bool, error)) *InputResolvable[T] {
	tools.SetFieldValue(&r.DehydratedBool, value)
	return r
}

// ColumnSpanFixed allows you to set a fixed column span for your field independent of the screen size.
func (r *InputResolvable[T]) ColumnSpanFixed(spans int) *InputResolvable[T] {
	tools.SetFieldValue(&r.ColumnSpanMap, fieldutil.ColumnSpanFixed(spans))
	return r
}

// ColumnSpanFixedFn is a callback wrapper for ColumnSpanFixed
func (i *InputResolvable[T]) ColumnSpanFixedFn(spans func(ctx *ctxform.Field[T]) (int, error)) *InputResolvable[T] {
	tools.SetFieldValue(&i.ColumnSpanMap, tools.MapFn(spans, fieldutil.ColumnSpanFixed))
	return i
}

// ColumnSpan allows you to provide a map of column spans for different screen sizes. This is based on tailwind breakpoints.
// Example: ColumnSpan(map[string]int{"xs": 2, "sm": 4, "md": 6 "lg": 8, "xl": 10})
func (r *InputResolvable[T]) ColumnSpan(spans map[string]int) *InputResolvable[T] {
	tools.SetFieldValue(&r.ColumnSpanMap, spans)
	return r
}

// ColumnSpanFn is a callback wrapper for ColumnSpan
func (r *InputResolvable[T]) ColumnSpanFn(spans func(ctx *ctxform.Field[T]) (map[string]int, error)) *InputResolvable[T] {
	tools.SetFieldValue(&r.ColumnSpanMap, spans)
	return r
}

// ColumnSpanFull will set this field's column span to the maximum allowed by the surrounding grid / form.
func (r *InputResolvable[T]) ColumnSpanFull(on ...bool) *InputResolvable[T] {
	if len(on) > 0 && !on[0] {
		tools.SetFieldValue(&r.ColumnSpanMap, map[string]int(nil))
		return r
	}
	tools.SetFieldValue(&r.ColumnSpanMap, map[string]int{})
	return r
}

// ColumnSpanFullFn is a callback wrapper for ColumnSpanFull: the field spans the whole grid when it returns true, and
// one column otherwise.
func (r *InputResolvable[T]) ColumnSpanFullFn(full func(ctx *ctxform.Field[T]) (bool, error)) *InputResolvable[T] {
	tools.SetFieldValue(&r.ColumnSpanMap, fieldutil.ColumnSpanFullWhen(full))
	return r
}

// Attributes allows you to provide custom attributes applied inline to your field's <input/> element. On a Live
// field they win over the live attributes Iridium adds (hx-trigger, say), so you can change how it refreshes. A
// class joins the element's own classes.
func (r *InputResolvable[T]) Attributes(attributes templ.Attributes) *InputResolvable[T] {
	tools.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

// AttributesFn is a callback wrapper for Attributes
func (r *InputResolvable[T]) AttributesFn(attributes func(ctx *ctxform.Field[T]) (templ.Attributes, error)) *InputResolvable[T] {
	tools.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

// FormatStateUsing formats this field's rendered state each time it resolves.
// It is presentation-only and does not mutate the form's submitted data.
func (r *InputResolvable[T]) FormatStateUsing(fn func(state string, ctx *ctxform.Field[T]) (string, error)) *InputResolvable[T] {
	field.NoteStateType[T, string](r.FieldNode(), "FormatStateUsing")
	r.FormatStateUsingFn = fieldutil.FieldStateTypeConverter(fn)
	return r
}

// FormatStateUsingAs is FormatStateUsing for a state read as another type S, which the argument names: a
// number on an Integer() input, a []string on a Multiple() field. A form's
// Schema refuses a type the field can't hold.
func (r *InputResolvable[T]) FormatStateUsingAs[S types.Value](fn func(state S, ctx *ctxform.Field[T]) (S, error)) *InputResolvable[T] {
	field.NoteStateType[T, S](r.FieldNode(), "FormatStateUsingAs")
	r.FormatStateUsingFn = fieldutil.FieldStateTypeConverter(fn)
	return r
}

// MutateStateBeforeFill allows you to modify the field's state on initial form load.
func (r *InputResolvable[T]) MutateStateBeforeFill(fn func(state string, ctx *ctxform.Field[T]) (string, error)) *InputResolvable[T] {
	field.NoteStateType[T, string](r.FieldNode(), "MutateStateBeforeFill")
	r.MutateStateBeforeFillFn = fieldutil.FieldStateTypeConverter(fn)
	return r
}

// MutateStateBeforeFillAs is MutateStateBeforeFill for a state read as another type S, which the argument names: a
// number on an Integer() input, a []string on a Multiple() field. A form's
// Schema refuses a type the field can't hold.
func (r *InputResolvable[T]) MutateStateBeforeFillAs[S types.Value](fn func(state S, ctx *ctxform.Field[T]) (S, error)) *InputResolvable[T] {
	field.NoteStateType[T, S](r.FieldNode(), "MutateStateBeforeFillAs")
	r.MutateStateBeforeFillFn = fieldutil.FieldStateTypeConverter(fn)
	return r
}

// MutateStateBeforeValidation allows you to modify the field's state prior to running validation Rules.
func (r *InputResolvable[T]) MutateStateBeforeValidation(fn func(state string, ctx *ctxform.Field[T]) (string, error)) *InputResolvable[T] {
	field.NoteStateType[T, string](r.FieldNode(), "MutateStateBeforeValidation")
	r.MutateStateBeforeValidateFn = fieldutil.FieldStateTypeConverter(fn)
	return r
}

// MutateStateBeforeValidationAs is MutateStateBeforeValidation for a state read as another type S, which the argument names: a
// number on an Integer() input, a []string on a Multiple() field. A form's
// Schema refuses a type the field can't hold.
func (r *InputResolvable[T]) MutateStateBeforeValidationAs[S types.Value](fn func(state S, ctx *ctxform.Field[T]) (S, error)) *InputResolvable[T] {
	field.NoteStateType[T, S](r.FieldNode(), "MutateStateBeforeValidationAs")
	r.MutateStateBeforeValidateFn = fieldutil.FieldStateTypeConverter(fn)
	return r
}

// AfterStateUpdated is a callback that runs after the field's state has been updated. This will run directly if a user
// changes the field value if you applied the Live callback. Updating another field's value using the field 'Set'
// method will run the updated fields AfterStateUpdated callback, but not its rules: they run when the form is
// validated.
func (r *InputResolvable[T]) AfterStateUpdated(fn func(state string, ctx *ctxform.Field[T]) (string, error)) *InputResolvable[T] {
	field.NoteStateType[T, string](r.FieldNode(), "AfterStateUpdated")
	r.AfterStateUpdatedFn = fieldutil.FieldStateTypeConverter(fn)
	return r
}

// AfterStateUpdatedAs is AfterStateUpdated for a state read as another type S, which the argument names: a
// number on an Integer() input, a []string on a Multiple() field. A form's
// Schema refuses a type the field can't hold.
func (r *InputResolvable[T]) AfterStateUpdatedAs[S types.Value](fn func(state S, ctx *ctxform.Field[T]) (S, error)) *InputResolvable[T] {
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
func (r *InputResolvable[T]) ValidationMessages(messages map[string]string) *InputResolvable[T] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.ValidationMessagesMap, messages)
	return r
}

// ValidationMessagesFn is a callback wrapper for ValidationMessages. Its messages are used as they are: translate them
// with i18n.Text if they need it.
func (r *InputResolvable[T]) ValidationMessagesFn(messages func(ctx *ctxform.Field[T]) (map[string]string, error)) *InputResolvable[T] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.ValidationMessagesMap, messages)
	return r
}

// Inline will make your label sit inline with the field input instead of above it.
func (ir *InputResolvable[T]) Inline(on ...bool) *InputResolvable[T] {
	tools.SetFieldValue(&ir.InlineBool, len(on) == 0 || on[0])
	return ir
}

// InlineFn is a callback wrapper for Inline
func (ir *InputResolvable[T]) InlineFn(value func(ctx *ctxform.Field[T]) (bool, error)) *InputResolvable[T] {
	tools.SetFieldValue(&ir.InlineBool, value)
	return ir
}

// Hidden hides the field from the form. When enabled, no content will be rendered for this field. See Visible for the inverse.
func (ir *InputResolvable[T]) Hidden(on ...bool) *InputResolvable[T] {
	tools.SetFieldValue(&ir.HiddenBool, len(on) == 0 || on[0])
	return ir
}

// HiddenFn is a callback wrapper for Hidden
func (ir *InputResolvable[T]) HiddenFn(value func(ctx *ctxform.Field[T]) (bool, error)) *InputResolvable[T] {
	tools.SetFieldValue(&ir.HiddenBool, value)
	return ir
}

// Visible makes the field visible. By default, all fields are visible. See Hidden for the inverse.
func (ir *InputResolvable[T]) Visible(on ...bool) *InputResolvable[T] {
	tools.SetFieldValue(&ir.HiddenBool, len(on) > 0 && !on[0])
	return ir
}

// VisibleFn is a callback wrapper for Visible
func (ir *InputResolvable[T]) VisibleFn(value func(ctx *ctxform.Field[T]) (bool, error)) *InputResolvable[T] {
	tools.SetFieldValue(&ir.HiddenBool, tools.NotFn(value))
	return ir
}

// ExactLength fails if any non-empty value is not exactly length runes.
func (ir *InputResolvable[T]) ExactLength(length int) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ExactLength(length))
	return ir
}

// ExactLengthFn is the dynamic variant of ExactLength; resolves the required length per request.
func (ir *InputResolvable[T]) ExactLengthFn(fn func(ctx *ctxform.Field[T]) (length int, run bool, err error)) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ExactLengthFn(field.AdaptRuleArgs2[T, int]("ExactLengthFn", fn)))
	return ir
}

// In fails if any non-empty value is not in the allowed set.
func (ir *InputResolvable[T]) In(allowed ...string) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.In(allowed))
	return ir
}

// InFn is the dynamic variant of In; resolves the allowed set and run flag per request.
func (ir *InputResolvable[T]) InFn(fn func(ctx *ctxform.Field[T]) (allowed []string, run bool, err error)) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.InFn(field.AdaptRuleArgs2[T, []string]("InFn", fn)))
	return ir
}

// Is fails if the submitted values differ from expected — useful for asserting a readonly field was not tampered with.
func (ir *InputResolvable[T]) Is(expected []string) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Is(expected))
	return ir
}

// IsFn is the dynamic variant of Is; resolves the expected values per request.
func (ir *InputResolvable[T]) IsFn(fn func(ctx *ctxform.Field[T]) (expected []string, run bool, err error)) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.IsFn(field.AdaptRuleArgs2[T, []string]("IsFn", fn)))
	return ir
}

// LengthBetween fails if any non-empty value's rune count is outside [min, max].
func (ir *InputResolvable[T]) LengthBetween(min, max int) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LengthBetween(min, max))
	return ir
}

// LengthBetweenFn is the dynamic variant of LengthBetween; resolves min and max per request.
func (ir *InputResolvable[T]) LengthBetweenFn(fn func(ctx *ctxform.Field[T]) (min, max int, run bool, err error)) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LengthBetweenFn(field.AdaptRuleArgs3[T, int, int]("LengthBetweenFn", fn)))
	return ir
}

// NoImplicitRules disables the validation rules this field adds on its own
// (its type's, such as an email input's, and those of limits such as
// MaxLength), wherever it is called in the chain.
func (ir *InputResolvable[T]) NoImplicitRules(on ...bool) *InputResolvable[T] {
	ir.ImplicitRulesBool = len(on) > 0 && !on[0]
	return ir
}

// NotIn fails if any non-empty value appears in the disallowed set.
func (ir *InputResolvable[T]) NotIn(disallowed ...string) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NotIn(disallowed))
	return ir
}

// NotInFn is the dynamic variant of NotIn; resolves the disallowed set and run flag per request.
func (ir *InputResolvable[T]) NotInFn(fn func(ctx *ctxform.Field[T]) (disallowed []string, run bool, err error)) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NotInFn(field.AdaptRuleArgs2[T, []string]("NotInFn", fn)))
	return ir
}

// Prohibited fails if any non-empty value is submitted for this field.
func (r *InputResolvable[T]) Prohibited() *InputResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Prohibited())
	return r
}

// ProhibitedFn runs Prohibited only when the callback returns true.
func (r *InputResolvable[T]) ProhibitedFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *InputResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("ProhibitedFn", fn), rules.Prohibited()))
	return r
}

// Prohibits fails if this field has a value and the named other field also has a value.
func (r *InputResolvable[T]) Prohibits(other string) *InputResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Prohibits(other))
	return r
}

// ProhibitsFn is the dynamic variant of Prohibits; resolves the other field name per request.
func (r *InputResolvable[T]) ProhibitsFn(fn func(ctx *ctxform.Field[T]) (other string, run bool, err error)) *InputResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.ProhibitsFn(field.AdaptRuleArgs2[T, string]("ProhibitsFn", fn)))
	return r
}

// Required marks this field as required and fails if no non-blank value is submitted.
// Also shows a red asterisk indicator on the field label. Required(false) leaves the
// field optional, dropping the rule an earlier Required added.
func (r *InputResolvable[T]) Required(on ...bool) *InputResolvable[T] {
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
func (r *InputResolvable[T]) RequiredFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *InputResolvable[T] {
	tools.SetFieldValue(&r.RequiredBool, fn)
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("RequiredFn", fn), rules.Required()))
	return r
}

// Rules adds validation rules to run against this field's value, after the
// rules set so far (Required, Email, earlier Rules calls, ...).
func (r *InputResolvable[T]) Rules(fns ...*rules.Rule) *InputResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, fns...)
	return r
}

// RulesFn adds rules computed for each request, run alongside the field's other rules (Required, Rules, ...); it replaces none of them. The dynamic counterpart of Rules(...).
func (r *InputResolvable[T]) RulesFn(fn func(ctx *ctxform.Field[T]) ([]*rules.Rule, error)) *InputResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Dynamic(field.AdaptRuleCtx[T, []*rules.Rule]("RulesFn", fn)))
	return r
}

// Same fails if this field's values do not exactly match the values of the named other field.
func (ir *InputResolvable[T]) Same(other string) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Same(other))
	return ir
}

// SameFn is the dynamic variant of Same; resolves the other field name per request.
func (ir *InputResolvable[T]) SameFn(fn func(ctx *ctxform.Field[T]) (other string, run bool, err error)) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.SameFn(field.AdaptRuleArgs2[T, string]("SameFn", fn)))
	return ir
}

// Single fails if more than one value is provided.
func (ir *InputResolvable[T]) Single() *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Single())
	return ir
}

// SingleFn runs Single only when the callback returns true.
func (ir *InputResolvable[T]) SingleFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *InputResolvable[T] {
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
func (r *InputResolvable[T]) Unique() *InputResolvable[T] {
	r.FieldNode().SetUnique()
	r.CustomValidationRulesArr = append(r.CustomValidationRulesArr, rules.Unique[T]())
	return r
}

// ValidateFn adds a custom validator to this field. The text of the error it
// returns is shown to the user under the field, as it is, so log an internal
// failure and return rules.NewValidationError with a message written for the
// user.
func (ir *InputResolvable[T]) ValidateFn(fn rules.CustomValidationCallback[T]) *InputResolvable[T] {
	ir.CustomValidationRulesArr = append(ir.CustomValidationRulesArr, rules.Custom[T](fn))
	return ir
}

// Alpha fails if any non-empty value contains a character that is not a letter (a-z, A-Z).
func (ir *InputResolvable[T]) Alpha() *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Alpha())
	return ir
}

// AlphaFn runs Alpha only when the callback returns true.
func (ir *InputResolvable[T]) AlphaFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("AlphaFn", fn), rules.Alpha()))
	return ir
}

// AlphaDash fails if any non-empty value contains a character other than letters, digits, hyphens, or underscores.
func (ir *InputResolvable[T]) AlphaDash() *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.AlphaDash())
	return ir
}

// AlphaDashFn runs AlphaDash only when the callback returns true.
func (ir *InputResolvable[T]) AlphaDashFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("AlphaDashFn", fn), rules.AlphaDash()))
	return ir
}

// AlphaNumeric fails if any non-empty value contains a character that is not a letter or digit.
func (ir *InputResolvable[T]) AlphaNumeric() *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.AlphaNumeric())
	return ir
}

// AlphaNumericFn runs AlphaNumeric only when the callback returns true.
func (ir *InputResolvable[T]) AlphaNumericFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("AlphaNumericFn", fn), rules.AlphaNumeric()))
	return ir
}

// Ascii fails if any byte in any value exceeds the ASCII range (> 127).
func (ir *InputResolvable[T]) Ascii() *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Ascii())
	return ir
}

// AsciiFn runs Ascii only when the callback returns true.
func (ir *InputResolvable[T]) AsciiFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("AsciiFn", fn), rules.Ascii()))
	return ir
}

// DoesntEndWith fails if any non-empty value ends with one of the given suffixes.
func (ir *InputResolvable[T]) DoesntEndWith(suffixes ...string) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DoesntEndWith(suffixes...))
	return ir
}

// DoesntEndWithFn is the dynamic variant of DoesntEndWith; resolves the suffix set per request.
func (ir *InputResolvable[T]) DoesntEndWithFn(fn func(ctx *ctxform.Field[T]) (suffixes []string, run bool, err error)) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DoesntEndWithFn(field.AdaptRuleArgs2[T, []string]("DoesntEndWithFn", fn)))
	return ir
}

// DoesntStartWith fails if any non-empty value begins with one of the given prefixes.
func (ir *InputResolvable[T]) DoesntStartWith(prefixes ...string) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DoesntStartWith(prefixes...))
	return ir
}

// DoesntStartWithFn is the dynamic variant of DoesntStartWith; resolves the prefix set per request.
func (ir *InputResolvable[T]) DoesntStartWithFn(fn func(ctx *ctxform.Field[T]) (prefixes []string, run bool, err error)) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DoesntStartWithFn(field.AdaptRuleArgs2[T, []string]("DoesntStartWithFn", fn)))
	return ir
}

// EndsWith fails if any non-empty value does not end with at least one of the given suffixes.
func (ir *InputResolvable[T]) EndsWith(suffixes ...string) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.EndsWith(suffixes...))
	return ir
}

// EndsWithFn is the dynamic variant of EndsWith; resolves the suffix set per request.
func (ir *InputResolvable[T]) EndsWithFn(fn func(ctx *ctxform.Field[T]) (suffixes []string, run bool, err error)) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.EndsWithFn(field.AdaptRuleArgs2[T, []string]("EndsWithFn", fn)))
	return ir
}

// IPAddress fails if any non-empty value is not a valid IPv4 or IPv6 address.
func (ir *InputResolvable[T]) IPAddress() *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.IPAddress())
	return ir
}

// IPAddressFn runs IPAddress only when the callback returns true.
func (ir *InputResolvable[T]) IPAddressFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("IPAddressFn", fn), rules.IPAddress()))
	return ir
}

// IPAddressWithPort fails if any non-empty value is not a valid IP address with a port.
func (ir *InputResolvable[T]) IPAddressWithPort() *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.IPAddressWithPort())
	return ir
}

// IPAddressWithPortFn runs IPAddressWithPort only when the callback returns true.
func (ir *InputResolvable[T]) IPAddressWithPortFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("IPAddressWithPortFn", fn), rules.IPAddressWithPort()))
	return ir
}

// JSON fails if any non-empty value is not valid JSON.
func (ir *InputResolvable[T]) JSON() *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.JSON())
	return ir
}

// JSONFn runs JSON only when the callback returns true.
func (ir *InputResolvable[T]) JSONFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("JSONFn", fn), rules.JSON()))
	return ir
}

// Lowercase fails if any value is not entirely lowercase.
func (ir *InputResolvable[T]) Lowercase() *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Lowercase())
	return ir
}

// LowercaseFn runs Lowercase only when the callback returns true.
func (ir *InputResolvable[T]) LowercaseFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("LowercaseFn", fn), rules.Lowercase()))
	return ir
}

// NotRegex fails if any non-empty value matches the supplied regular expression: the reverse of Regex.
func (ir *InputResolvable[T]) NotRegex(pattern string) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NotRegex(pattern))
	return ir
}

// NotRegexFn is the dynamic variant of NotRegex; resolves the pattern per request.
func (ir *InputResolvable[T]) NotRegexFn(fn func(ctx *ctxform.Field[T]) (pattern string, run bool, err error)) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NotRegexFn(field.AdaptRuleArgs2[T, string]("NotRegexFn", fn)))
	return ir
}

// Regex fails if any non-empty value does not match the supplied regular expression.
// Use anchors when the entire value must match, such as ^[A-Za-z-]+$.
func (ir *InputResolvable[T]) Regex(pattern string) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Regex(pattern))
	return ir
}

// RegexFn is the dynamic variant of Regex; resolves the pattern per request.
func (ir *InputResolvable[T]) RegexFn(fn func(ctx *ctxform.Field[T]) (pattern string, run bool, err error)) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.RegexFn(field.AdaptRuleArgs2[T, string]("RegexFn", fn)))
	return ir
}

// StartsWith fails if any non-empty value does not begin with at least one of the given prefixes.
func (ir *InputResolvable[T]) StartsWith(prefixes ...string) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.StartsWith(prefixes...))
	return ir
}

// StartsWithFn is the dynamic variant of StartsWith; resolves the prefix set per request.
func (ir *InputResolvable[T]) StartsWithFn(fn func(ctx *ctxform.Field[T]) (prefixes []string, run bool, err error)) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.StartsWithFn(field.AdaptRuleArgs2[T, []string]("StartsWithFn", fn)))
	return ir
}

// Uppercase fails if any value is not entirely uppercase.
func (ir *InputResolvable[T]) Uppercase() *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Uppercase())
	return ir
}

// UppercaseFn runs Uppercase only when the callback returns true.
func (ir *InputResolvable[T]) UppercaseFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("UppercaseFn", fn), rules.Uppercase()))
	return ir
}

// Decimals fails if any non-empty value has more than maxPlaces decimal digits.
func (ir *InputResolvable[T]) Decimals(maxPlaces int) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Decimals(maxPlaces))
	return ir
}

// DecimalsFn is the dynamic variant of Decimals; resolves the max decimal places per request.
func (ir *InputResolvable[T]) DecimalsFn(fn func(ctx *ctxform.Field[T]) (maxPlaces int, run bool, err error)) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DecimalsFn(field.AdaptRuleArgs2[T, int]("DecimalsFn", fn)))
	return ir
}

// Digits fails if any non-empty value is not exactly n numeric digits long.
func (ir *InputResolvable[T]) Digits(length int) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Digits(length))
	return ir
}

// DigitsFn is the dynamic variant of Digits; resolves the required digit count per request.
func (ir *InputResolvable[T]) DigitsFn(fn func(ctx *ctxform.Field[T]) (n int, run bool, err error)) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DigitsFn(field.AdaptRuleArgs2[T, int]("DigitsFn", fn)))
	return ir
}

// Equals fails if any non-empty float value differs from target by more than epsilon (default 1e-9).
func (ir *InputResolvable[T]) Equals(target float64, epsilon ...float64) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Equals(target, epsilon...))
	return ir
}

// EqualsFn is the dynamic variant of Equals (uses default epsilon); resolves the target per request.
func (ir *InputResolvable[T]) EqualsFn(fn func(ctx *ctxform.Field[T]) (target float64, run bool, err error)) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.EqualsFn(field.AdaptRuleArgs2[T, float64]("EqualsFn", fn)))
	return ir
}

// EqualsInteger fails if any non-empty value does not equal target as an integer.
func (ir *InputResolvable[T]) EqualsInteger(target int64) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.EqualsInteger(target))
	return ir
}

// EqualsIntegerFn is the dynamic variant of EqualsInteger; resolves the target per request.
func (ir *InputResolvable[T]) EqualsIntegerFn(fn func(ctx *ctxform.Field[T]) (target int64, run bool, err error)) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.EqualsIntegerFn(field.AdaptRuleArgs2[T, int64]("EqualsIntegerFn", fn)))
	return ir
}

// GreaterThan fails if any non-empty float value is not strictly greater than threshold.
func (ir *InputResolvable[T]) GreaterThan(target float64) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.GreaterThan(target))
	return ir
}

// GreaterThanFn is the dynamic variant of GreaterThan; resolves the threshold per request.
func (ir *InputResolvable[T]) GreaterThanFn(fn func(ctx *ctxform.Field[T]) (threshold float64, run bool, err error)) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.GreaterThanFn(field.AdaptRuleArgs2[T, float64]("GreaterThanFn", fn)))
	return ir
}

// GreaterThanOrEqual fails if any non-empty float value is less than threshold (with epsilon tolerance).
func (ir *InputResolvable[T]) GreaterThanOrEqual(target float64, epsilon ...float64) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.GreaterThanOrEqual(target, epsilon...))
	return ir
}

// GreaterThanOrEqualFn is the dynamic variant of GreaterThanOrEqual (uses default epsilon); resolves the threshold per request.
func (ir *InputResolvable[T]) GreaterThanOrEqualFn(fn func(ctx *ctxform.Field[T]) (threshold float64, run bool, err error)) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.GreaterThanOrEqualFn(field.AdaptRuleArgs2[T, float64]("GreaterThanOrEqualFn", fn)))
	return ir
}

// LessThan fails if any non-empty float value is not strictly less than threshold.
func (ir *InputResolvable[T]) LessThan(target float64) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LessThan(target))
	return ir
}

// LessThanFn is the dynamic variant of LessThan; resolves the threshold per request.
func (ir *InputResolvable[T]) LessThanFn(fn func(ctx *ctxform.Field[T]) (threshold float64, run bool, err error)) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LessThanFn(field.AdaptRuleArgs2[T, float64]("LessThanFn", fn)))
	return ir
}

// LessThanOrEqual fails if any non-empty float value exceeds threshold (with epsilon tolerance).
func (ir *InputResolvable[T]) LessThanOrEqual(target float64, epsilon ...float64) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LessThanOrEqual(target, epsilon...))
	return ir
}

// LessThanOrEqualFn is the dynamic variant of LessThanOrEqual (uses default epsilon); resolves the threshold per request.
func (ir *InputResolvable[T]) LessThanOrEqualFn(fn func(ctx *ctxform.Field[T]) (threshold float64, run bool, err error)) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LessThanOrEqualFn(field.AdaptRuleArgs2[T, float64]("LessThanOrEqualFn", fn)))
	return ir
}

// NumberBetween fails if any non-empty numeric value is outside [min, max].
func (ir *InputResolvable[T]) NumberBetween(min, max float64) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NumberBetween(min, max))
	return ir
}

// NumberBetweenFn is the dynamic variant of NumberBetween; resolves min and max per request.
func (ir *InputResolvable[T]) NumberBetweenFn(fn func(ctx *ctxform.Field[T]) (min, max float64, run bool, err error)) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NumberBetweenFn(field.AdaptRuleArgs3[T, float64, float64]("NumberBetweenFn", fn)))
	return ir
}

// Numeric fails if any non-empty value cannot be parsed as an integer or decimal number.
func (ir *InputResolvable[T]) Numeric() *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Numeric())
	return ir
}

// NumericFn runs Numeric only when the callback returns true.
func (ir *InputResolvable[T]) NumericFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("NumericFn", fn), rules.Numeric()))
	return ir
}

// Step fails if any non-empty value is not a multiple of step.
func (ir *InputResolvable[T]) Step(step float64, epsilon ...float64) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Step(step, epsilon...))
	return ir
}

// StepFn is the dynamic variant of Step; resolves the step size per request.
func (ir *InputResolvable[T]) StepFn(fn func(ctx *ctxform.Field[T]) (step float64, run bool, err error)) *InputResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.StepFn(field.AdaptRuleArgs2[T, float64]("StepFn", fn)))
	return ir
}

// END GENERATED METHODS
