package ctxForm

import (
	"errors"

	"github.com/iridiumgo/iridium/core"
)

// Field contains the underlying context of your form as it progresses through its lifecycle.
// You are able to access the current request, writer, model, operation, in addition to the current state of the form's data
// (changes as it progresses through it's lifecycle). You can also use the setters to set the state of other fields
// from within a form field's function callbacks (like AfterStateUpdated)

type Field[M core.Model] struct {
	FormSubmit[M]

	// Set is a function used to set a string value for a specified target.
	SetFn func(target string, value string) error

	// TODO - update to be consistent with GET. Add comments for get too.
	// SetArr sets the values of a multi-value input
	SetArrFn func(target string, value []string) error

	// GetFn retrieves the string value corresponding to the specified field by its relative path
	GetFn func(path string, validate bool) (string, error)

	// GetArrFn retrieves an array of strings for multi-value form fields.
	GetArrFn func(path string, validate bool) ([]string, error)

	// WillValidate indicates whether the field will be validated during form submission.
	WillValidateBool bool

	// ValidateLockedFields lets targeted validation, such as Get(), validate
	// disabled and readonly fields before their state is consumed.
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
}

// Fail marks the current field's validation as failed and attaches msg as a
// validation message shown on the field. It is the imperative counterpart to a
// rule returning (false, msg): use it from any field callback (a custom rule, a
// MutateStateBeforeValidate / AfterStateUpdated hook) when you need to run real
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

func (ctx *Field[M]) Get(target string) (string, error) {
	return ctx.GetFn(target, true)
}

func (ctx *Field[M]) GetArr(target string) ([]string, error) {
	return ctx.GetArrFn(target, true)
}

func (ctx *Field[M]) GetRaw(target string) (string, error) {
	return ctx.GetFn(target, false)
}

func (ctx *Field[M]) GetRawArr(target string) ([]string, error) {
	return ctx.GetArrFn(target, false)
}

func (ctx *Field[M]) Set(target string, value string) error {
	return ctx.SetFn(target, value)
}
func (ctx *Field[M]) SetArr(target string, value []string) error {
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
