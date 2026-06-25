package ctxForm

import (
	"errors"
	"net/http"
	"net/url"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
)

// FormSubmit is the context for a form submission.
// On certain pages, namely edit, or view it can retrieve the current record and inject it into *M based on the forms model driver.
// This does not occur on the create page (for example), as the model is not yet created, and hence a null check is required by the end user.
type FormSubmit[M core.Model] struct {
	context.Context
	Model     *M
	Operation string
	TargetId  string
	Driver    driver.IDriver[M]
	Data      url.Values
	// SubmittedData is the raw form payload for the current request. Data can be
	// replaced or normalised during the lifecycle, so security checks that need
	// to know what the browser actually sent should use this instead.
	SubmittedData url.Values
	// TrustedData is the server-side value source used for locked fields. It is
	// usually the form fill data/model snapshot, and lets readonly callbacks
	// avoid consuming forged client values.
	TrustedData url.Values

	// ReplaceDataFn is injected by the form lifecycle manager so callbacks can
	// replace the canonical request data, not just mutate the current map.
	ReplaceDataFn func(data url.Values)

	// HaltFn is injected by the form lifecycle manager. It records a fatal
	// "stop this lifecycle stage now" signal carrying msg and returns the
	// resulting error. Callbacks call it via Halt(msg). It is nil for contexts
	// created outside the lifecycle (e.g. in tests); Halt falls back to a plain
	// error in that case.
	HaltFn func(msg string) error
}

// ReplaceData swaps the form request data being used by the current lifecycle.
// Use this when a callback needs to keep a small set of fields and clear the
// rest. For single-field changes, mutating Data directly is still fine.
func (fs *FormSubmit[M]) ReplaceData(data url.Values) {
	if fs.ReplaceDataFn != nil {
		fs.ReplaceDataFn(data)
	}
	fs.Data = data
}

// Halt aborts the current form lifecycle stage (fill / validation+action /
// live) and surfaces an error built from msg. Use it from form-level hooks
// (Action, BeforeAction, MutateFormDataBeforeValidation, ...) — or any field
// callback, since Field embeds FormSubmit — when the form has hit an
// unrecoverable, operational problem (a failed DB or network call, an invariant
// the user can't fix by editing the form). It is the hard counterpart to
// Field.Fail, which is a soft, per-field validation message that keeps the form
// alive.
//
// Halt returns the error it raised so you can stop right at the call site —
// the idiomatic use from any hook that returns an error is:
//
//	return ctx.Halt("could not reach payment provider")
//
// Returning the error is preferred because it stops the callback immediately.
// If you call Halt without returning it, execution continues and the lifecycle
// still short-circuits at the next stage boundary (a backstop for callbacks
// with no error channel, e.g. rules), but you should return promptly.
//
// The msg is also shown to the user as a danger notification, so it should read
// as user-facing feedback ("Could not save record"), not an internal log line.
func (fs *FormSubmit[M]) Halt(msg string) error {
	if fs.HaltFn != nil {
		return fs.HaltFn(msg)
	}
	return errors.New(msg)
}

func NewFormSubmitContext[M core.Model, Operation ~string](request *http.Request, writer http.ResponseWriter, model *M, operation Operation, dr driver.IDriver[M]) *FormSubmit[M] {
	return &FormSubmit[M]{
		Context:   context.NewContext(request, writer),
		Model:     model,
		Operation: string(operation),
		Driver:    dr,
	}
}
func NewFormSubmitContextWithTargetId[M core.Model, Operation ~string](request *http.Request, writer http.ResponseWriter, model *M, operation Operation, targetId string, dr driver.IDriver[M]) *FormSubmit[M] {
	return &FormSubmit[M]{
		Context:   context.NewContext(request, writer),
		Model:     model,
		Operation: string(operation),
		TargetId:  targetId,
		Driver:    dr,
	}
}

// GetSlugId returns the target record ID so that IdSlugResolver correctly
// substitutes {id} in form action / live routes for record-level forms
// (edit, view). Without this override the embedded context.Context always
// returns "0", resulting in broken hx-post attributes on edit forms.
func (fs *FormSubmit[M]) GetSlugId() string {
	return fs.TargetId
}
