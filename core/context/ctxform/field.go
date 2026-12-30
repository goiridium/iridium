package ctxform

import (
	"errors"
	"reflect"
	"strings"
	"time"

	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxrules"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/types"
)

// Field contains the underlying context of your form as it progresses through its lifecycle.
// You are able to access the current request, writer, model, operation, in addition to the current state of the form's data
// (changes as it progresses through it's lifecycle). You can also use the setters to set the state of other fields
// from within a form field's function callbacks (like AfterStateUpdated)

type Field[M core.Model] struct {
	FormSubmit[M]

	// SetFn sets the value of the field at target (see Set).
	SetFn func(target string, value string) error

	// SetArrFn sets every value of the field at target (see SetArr).
	SetArrFn func(target string, value []string) error

	// GetFn retrieves the string value corresponding to the specified field by its relative path
	GetFn func(path string, validate bool) (string, error)

	// LabelFn returns the label of the field at a path, for a message that
	// names it.
	LabelFn func(path string) (string, bool)

	// PathOfFn finds a field by its data path (see PathOf).
	PathOfFn func(dataPath string) (string, error)

	// GetArrFn retrieves an array of strings for multi-value form fields.
	GetArrFn func(path string, validate bool) ([]string, error)

	// ParseStateFn and SerializeStateFn allow the current field to apply its
	// own typed state semantics. Time fields use these to retain their location.
	ParseStateFn     func(state []string, target reflect.Type) (any, bool, error)
	SerializeStateFn func(value any) ([]string, bool, error)
	ParseTargetFn    func(path string, state []string, target reflect.Type) (any, bool, error)
	// SerializeTargetFn writes value for the field at path with that field's
	// state codec; handled is false when it has none for the value's type.
	SerializeTargetFn func(path string, value any) ([]string, bool, error)

	// WillValidate indicates whether the field will be validated during form submission.
	WillValidateBool bool

	// ValidateLockedFields lets disabled and read-only fields run their rules:
	// for targeted validation, such as Get(), before their state is consumed,
	// and for repeater row fields, which are saved from the draft.
	ValidateLockedFieldsBool bool

	// FormatState indicates whether presentation formatters should run while this
	// field resolves. The form lifecycle enables it for final rendering only.
	FormatStateBool bool

	// FailFn is injected by the lifecycle manager and records a validation
	// message against THIS field (keyed by its path on the manager, so it
	// survives the per-callback context rebuilds). Callbacks reach it via
	// Fail(msg). Nil for contexts created outside the lifecycle; Fail no-ops.
	FailFn func(msg string)

	// PendingFailuresFn returns the messages recorded via Fail for this field so
	// far. The validation runner merges these into the field's result.
	PendingFailuresFn func() []string

	// TakenFn is injected by the lifecycle manager for rules.Unique: it reports
	// whether a record other than the form's own has value in THIS field, asking
	// holders for those that do. Nil for contexts created outside the lifecycle.
	TakenFn func(value string, holders HoldersFunc) (bool, error)

	// fieldExtras is the field's path and its own wording for validation
	// messages.
	fieldExtras
}

// HoldersFunc returns the IDs of the records the form's driver finds with
// filter.
type HoldersFunc = func(filter driver.Filter) ([]string, error)

// fieldExtras holds the field's path in the form, its own wording for
// validation messages, by catalogue key (its ValidationMessages), set as the
// field resolves, and what words the refusal of a value no rule reads. It is
// not generic, so every model's Field shares its methods.
type fieldExtras struct {
	path     string
	messages map[string]string
	refusal  func(ctx any) string
}

// FieldPath returns the path in the form of the field whose callback runs
// ("Items[0].Name"), or "" for a context built outside a form lifecycle. It
// names the field in the error of a callback that fails.
func (f *fieldExtras) FieldPath() string {
	return f.path
}

// Refusal returns, in ctx's language, why the form can't hold what was
// submitted in the field, or "" when it can. The field's rules don't run on
// input that is refused so.
func (f *fieldExtras) Refusal(ctx any) string {
	if f.refusal == nil {
		return ""
	}
	return f.refusal(ctx)
}

func ParseState[V types.Value, M core.Model](ctx *Field[M], state []string) (V, error) {
	var zero V
	if ctx.ParseStateFn != nil {
		value, handled, err := ctx.ParseStateFn(state, reflect.TypeFor[V]())
		if err != nil {
			return zero, err
		}
		if handled {
			return value.(V), nil
		}
	}
	return types.Parse[V](state)
}

func SerializeState[V types.Value, M core.Model](ctx *Field[M], value V) ([]string, error) {
	if ctx.SerializeStateFn != nil {
		state, handled, err := ctx.SerializeStateFn(value)
		if err != nil {
			return nil, err
		}
		if handled {
			return state, nil
		}
	}
	return types.ToStringArr(value), nil
}

// ParseDateTimeState applies the current field's state codec before returning
// a time. Date rules use this to interpret browser wall clocks correctly.
func (ctx *Field[M]) ParseDateTimeState(value string) (time.Time, error) {
	return ParseState[time.Time](ctx, []string{value})
}

// FormatDateTimeState writes a time with the current field's state codec, as
// wall-clock time in the field's location. Date rules use it to name their
// bounds in their messages.
func (ctx *Field[M]) FormatDateTimeState(value time.Time) (string, error) {
	state, err := SerializeState[time.Time](ctx, value)
	if err != nil || len(state) == 0 {
		return "", err
	}
	return state[0], nil
}

// setTyped writes value, whose text is state, as the field at target writes
// its values.
func (ctx *Field[M]) setTyped(target string, value any, state []string) error {
	if ctx.SerializeTargetFn != nil {
		serialized, handled, err := ctx.SerializeTargetFn(target, value)
		if err != nil {
			return err
		}
		if handled {
			state = serialized
		}
	}
	return ctx.SetArr(target, state)
}

// Fail marks the current field's validation as failed and attaches msg as a
// validation message shown on the field. It is the imperative counterpart to a
// rule returning (false, msg): use it from any field callback (a custom rule, a
// MutateStateBeforeValidation / AfterStateUpdated hook) when you need to run real
// logic to decide validity and surface your own message. The form stays alive
// so the user can correct the input — this is "soft" failure. For an
// unrecoverable, operational error that should abort the whole submission, use
// Halt instead.
//
// Recorded messages are merged into validation only when the field is in
// validation scope (WillValidate() is true).
func (ctx *Field[M]) Fail(msg string) {
	if ctx.FailFn != nil {
		ctx.FailFn(msg)
	}
}

// PendingFailures returns the messages recorded for this field via Fail. The
// validation runner consumes this; callers rarely need it directly.
func (ctx *Field[M]) PendingFailures() []string {
	if ctx.PendingFailuresFn != nil {
		return ctx.PendingFailuresFn()
	}
	return nil
}

// errDetachedField is returned by the state accessors of a Field context
// built outside a form lifecycle (an app unit-testing a callback, say).
var errDetachedField = errors.New("field context is not attached to a form lifecycle")

// Get returns the value of the field at target after validating it; a value
// the field refuses is an error. A field already being resolved, such as the
// one whose callback is asking, answers with its current value.
func (ctx *Field[M]) Get(target string) (string, error) {
	if ctx.GetFn == nil {
		return "", errDetachedField
	}
	return ctx.GetFn(target, true)
}

// ErrNoField is wrapped by the error of a Get, a Set or a PathOf that names
// no field of the form: a path that leads nowhere, a repeater row that
// doesn't exist, or a data path the form has no field for. Test for it with
// errors.Is. It is ctxrules.ErrNoField.
var ErrNoField = ctxrules.ErrNoField

// PathOf returns the path from this field to the field whose value is at
// dataPath in the model, for Get, GetAs, GetValue and Set. A data path is
// the model's own: struct fields joined with "." and a repeater's row in
// brackets ("Address.City", "Items[1].Name"). Layouts that don't shape the
// data (a grid, a section, tabs) are not in it, so code that knows a model's
// fields, but not the form's layout, can still reach them:
//
//	path, err := ctx.PathOf("Items[1].Name")
//	if errors.Is(err, ctxform.ErrNoField) {
//		// the form doesn't edit Items[1].Name
//	}
//	name, err := ctx.Get(path)
//
// The error wraps ErrNoField when the form has no field there, a row that
// doesn't exist included. Unlike a path to Get that leads nowhere, that is
// an answer, not a mistake: PathOf doesn't assert. It answers
// ctxrules.IPathFinder, so a rule reaches it.
func (ctx *Field[M]) PathOf(dataPath string) (string, error) {
	if ctx.PathOfFn == nil {
		return "", errDetachedField
	}
	return ctx.PathOfFn(dataPath)
}

// FieldLabel returns the label of the field at path (see
// ctxrules.IFieldLabeler).
func (ctx *Field[M]) FieldLabel(path string) (string, bool) {
	if ctx.LabelFn == nil {
		return "", false
	}
	return ctx.LabelFn(path)
}

// SetValidationMessages gives the rules that run on this context the field's
// own wording for their messages, by catalogue key ("validation.required").
// A field's resolver calls it with the field's ValidationMessages; nil
// leaves every message to the catalogue.
func (f *fieldExtras) SetValidationMessages(messages map[string]string) {
	f.messages = messages
}

// ValidationMessage returns the field's own message for a catalogue key (see
// ctxrules.IValidationMessages and rules.Message). An empty message, or one
// of only spaces, leaves the catalogue's.
func (f *fieldExtras) ValidationMessage(key string) (string, bool) {
	message, ok := f.messages[key]
	if !ok || strings.TrimSpace(message) == "" {
		return "", false
	}
	return message, true
}

// GetArr is Get for every value of the field at target.
func (ctx *Field[M]) GetArr(target string) ([]string, error) {
	if ctx.GetArrFn == nil {
		return nil, errDetachedField
	}
	return ctx.GetArrFn(target, true)
}

// GetRaw returns the value of the field at target without validating it. A
// field already being resolved, such as the one whose callback is asking,
// answers with its current value. Text a field can't read, such as a date
// typed wrongly, is empty here until the user corrects it.
func (ctx *Field[M]) GetRaw(target string) (string, error) {
	if ctx.GetFn == nil {
		return "", errDetachedField
	}
	return ctx.GetFn(target, false)
}

// GetRawArr is GetRaw for every value of the field at target.
func (ctx *Field[M]) GetRawArr(target string) ([]string, error) {
	if ctx.GetArrFn == nil {
		return nil, errDetachedField
	}
	return ctx.GetArrFn(target, false)
}

// GetAs is Get read as a V: ctx.GetAs[int]("Age"). The field at target reads
// its state as it writes it, so a time field gives a time in its own zone.
// A []string gives every value of the field, as GetArr does.
func (ctx *Field[M]) GetAs[V types.Value](target string) (V, error) {
	var zero V
	state, err := ctx.GetArr(target)
	if err != nil {
		return zero, err
	}
	if ctx.ParseTargetFn != nil {
		value, handled, err := ctx.ParseTargetFn(target, state, reflect.TypeFor[V]())
		if err != nil {
			return zero, err
		}
		if handled {
			return value.(V), nil
		}
	}
	return types.Parse[V](state)
}

// GetRawAs is GetRaw read as a V: the value of the field at target, without
// validating it.
func (ctx *Field[M]) GetRawAs[V types.Value](target string) (V, error) {
	var zero V
	state, err := ctx.GetRawArr(target)
	if err != nil {
		return zero, err
	}
	return types.Parse[V](state)
}

// GetValue is GetAs with the type given at run time, for code that fills a
// struct by reflection: ctx.GetValue("Age", reflect.TypeFor[int]()) reads
// what ctx.GetAs[int]("Age") reads, validated, and decoded by the field at
// target (a time in its own zone). typ is one of types.Value's types, or one
// the target's own decoding takes; another is an error. It answers
// ctxrules.IValueReader, so a rule reaches it.
func (ctx *Field[M]) GetValue(target string, typ reflect.Type) (any, error) {
	state, err := ctx.GetArr(target)
	if err != nil {
		return nil, err
	}
	if ctx.ParseTargetFn != nil {
		value, handled, err := ctx.ParseTargetFn(target, state, typ)
		if err != nil {
			return nil, err
		}
		if handled {
			return value, nil
		}
	}
	return types.ParseType(state, typ)
}

// Set sets the value of the field at target: ctx.Set("Age", 30),
// ctx.Set("StartsAt", time.Now()), ctx.Set("Tags", []string{"a", "b"}). A
// typed value is written as the target writes its values: a time field
// writes a time as a wall clock in its own zone (as a date on a date-only
// field). A string is written as the browser sends it.
//
// Set returns an error, and changes nothing, when the field can't hold the
// value: one that isn't its value type ("abc" for an Integer() input), that
// its model field would refuse on save, or that a time field can't read. Set
// runs the target's AfterStateUpdated but not its rules: they run when the
// form is validated.
func (ctx *Field[M]) Set[V types.Value](target string, value V) error {
	if text, ok := any(value).(string); ok {
		if ctx.SetFn == nil {
			return errDetachedField
		}
		return ctx.SetFn(target, text)
	}
	return ctx.setTyped(target, value, types.ToStringArr(value))
}

// SetArr is Set for every value of the field at target.
func (ctx *Field[M]) SetArr(target string, value []string) error {
	if ctx.SetArrFn == nil {
		return errDetachedField
	}
	return ctx.SetArrFn(target, value)
}
func (ctx *Field[M]) WillValidate() bool {
	return ctx.WillValidateBool
}
func (ctx *Field[M]) ShouldValidateLockedFields() bool {
	return ctx.ValidateLockedFieldsBool
}
func (ctx *Field[M]) ShouldFormatState() bool {
	return ctx.FormatStateBool
}
func (ctx *Field[M]) HasModel() bool {
	return ctx.Model != nil
}

func (ctx *Field[M]) GetModel() (*M, error) {
	if ctx.Model != nil {
		return ctx.Model, nil
	}
	return nil, errors.New("model is nil")
}
