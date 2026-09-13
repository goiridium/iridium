package ctxForm

import (
	stdcontext "context"
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/internal/routeparam"
)

// FormSubmit is the context for a form submission.
// On certain pages, namely edit, or view it can retrieve the current record and inject it into *M based on the forms model driver.
// This does not occur on the create page (for example), as the model is not yet created, and hence a null check is required by the end user.
type FormSubmit[M core.Model] struct {
	context.Context
	// TODO - Model should be removed in favour of our methods
	Model          *M
	Operation      string
	TargetID       string
	RecordParamStr string
	Driver         driver.IDriver[M]
	Data           url.Values

	// RecordInstanceIDStr identifies the rendered copy of the form that
	// submitted this request. It mirrors the _iridium_record_instance hidden
	// field the browser sent back and is populated by the form resolver before
	// callbacks run. Callers use it to stamp record advisory broadcasts
	// (e.g. form.RecordInvalidFromFormSubmit) with the originating form so the
	// submitting client ignores its own save's echo. Empty on recordless
	// (create) submissions.
	RecordInstanceIDStr string

	recordLoaded        bool
	recordErr           error
	recordRelationships []string
	recordResolverFn    func() (*M, error)
	formModelFn         func() (*M, error)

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

// GetRecordID returns the ID of the record this form request is editing, or an
// empty string for recordless (create) submissions. Prefer this over TargetID
// when reading the record identity, and note it is distinct from
// RecordInstanceIDStr (the form copy's identifier, not the record's).
func (fs *FormSubmit[M]) GetRecordID() string {
	return fs.TargetID
}

// RecordInstanceID returns the identifier of the form copy that submitted this
// request (see RecordInstanceIDStr), or an empty string when there is no
// originating form. Together with GetRecordID it satisfies
// sse.FormAdvisorySource, allowing callers to pass the context directly to
// form-originated record advisories such as sse.RecordInvalidFromForm.
func (fs *FormSubmit[M]) RecordInstanceID() string {
	return fs.RecordInstanceIDStr
}

// GetRouteValue returns the form's target record for its configured parameter
// and otherwise delegates to the request path.
func (fs *FormSubmit[M]) GetRouteValue(name string) string {
	if name == fs.RecordParamStr && fs.TargetID != "" {
		return fs.TargetID
	}
	return fs.Context.GetRouteValue(name)
}

// Param returns a route value, including the form's configured record target.
func (fs *FormSubmit[M]) Param(name string) string {
	return fs.GetRouteValue(name)
}

// IntParam validates a bounded integer route value.
func (fs *FormSubmit[M]) IntParam(name string, minValue, maxValue int) (int, error) {
	return routeparam.IntValue(name, fs.Param(name), minValue, maxValue)
}

// ReplaceData swaps the form request data being used by the current lifecycle.
// Use this when a callback needs to keep a small set of fields and clear the
// rest. For single-field changes, mutating Data directly is still fine.
func (fs *FormSubmit[M]) ReplaceData(data url.Values) {
	if data == nil {
		data = make(url.Values)
	}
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

// Record returns the persisted record associated with this form request. The
// first successful lookup is cached for the remainder of the request.
func (fs *FormSubmit[M]) Record() (*M, error) {
	if fs.recordLoaded {
		return fs.Model, fs.recordErr
	}
	if fs.recordResolverFn == nil && fs.TargetID == "" {
		fs.recordLoaded = true
		return nil, nil
	}
	return fs.RefreshRecord()
}

// RefreshRecord reloads the persisted record and replaces the request cache.
func (fs *FormSubmit[M]) RefreshRecord() (*M, error) {
	if fs.recordResolverFn != nil {
		record, err := fs.recordResolverFn()
		if err != nil {
			fs.Model = nil
			fs.recordLoaded = true
			fs.recordErr = err
			return nil, err
		}
		fs.SetRecord(record)
		return record, nil
	}
	if fs.TargetID == "" {
		return nil, errors.New("cannot refresh a form record without a target ID")
	}
	if fs.Driver == nil {
		return nil, errors.New("cannot refresh a form record without a driver")
	}
	record, err := fs.Driver.FindByID(fs.requestContext(), fs.TargetID, fs.recordRelationships...)
	if err != nil {
		fs.Model = nil
		fs.recordLoaded = true
		fs.recordErr = err
		return nil, err
	}
	fs.SetRecord(record)
	return record, nil
}

// SetRecordResolver sets the preferred source used by Record and RefreshRecord.
// The first resolver registered for a request wins and replaces any model that
// was loaded before the form definition was resolved.
func (fs *FormSubmit[M]) SetRecordResolver(fn func() (*M, error)) {
	if fn == nil || fs.recordResolverFn != nil {
		return
	}
	fs.recordResolverFn = fn
	fs.Model = nil
	fs.recordLoaded = false
	fs.recordErr = nil
}

// SetRecord replaces the persisted record cached by this request.
func (fs *FormSubmit[M]) SetRecord(record *M) {
	fs.Model = record
	fs.recordLoaded = true
	fs.recordErr = nil
}

// SetFormModelResolver binds the form lifecycle used by FormModel and Save.
func (fs *FormSubmit[M]) SetFormModelResolver(fn func() (*M, error)) {
	fs.formModelFn = fn
}

// FormModel returns a fresh model containing the current effective form state.
func (fs *FormSubmit[M]) FormModel() (*M, error) {
	if fs.formModelFn == nil {
		return nil, errors.New("form model is unavailable before the form lifecycle is resolved")
	}
	return fs.formModelFn()
}

// Save persists the current form model and caches the authoritative model
// returned by the driver. Record-backed forms update; recordless forms create.
func (fs *FormSubmit[M]) Save() (*M, error) {
	if fs.Driver == nil {
		return nil, errors.New("cannot save a form without a driver")
	}
	model, err := fs.FormModel()
	if err != nil {
		return nil, err
	}

	var saved []*M
	if fs.TargetID != "" {
		saved, err = fs.Driver.Update(fs.requestContext(), model)
	} else {
		saved, err = fs.Driver.Create(fs.requestContext(), model)
	}
	if err != nil {
		return nil, err
	}
	if len(saved) != 1 || saved[0] == nil {
		return nil, fmt.Errorf("form save expected one persisted model, got %d", len(saved))
	}
	fs.SetRecord(saved[0])
	if fs.TargetID == "" {
		fs.TargetID = core.GetID(saved[0])
	}
	return saved[0], nil
}

func (fs *FormSubmit[M]) requestContext() stdcontext.Context {
	if fs.Request == nil {
		return stdcontext.Background()
	}
	return fs.Request.Context()
}

func NewFormSubmitContext[M core.Model, Operation ~string](request *http.Request, writer http.ResponseWriter, model *M, operation Operation, dr driver.IDriver[M], relationships ...string) *FormSubmit[M] {
	return &FormSubmit[M]{
		Context:             context.NewContext(request, writer),
		Model:               model,
		Operation:           string(operation),
		RecordParamStr:      "id",
		Driver:              dr,
		Data:                make(url.Values),
		recordLoaded:        model != nil,
		recordRelationships: append([]string(nil), relationships...),
	}
}
func NewFormSubmitContextWithTargetID[M core.Model, Operation ~string](request *http.Request, writer http.ResponseWriter, model *M, operation Operation, targetID string, dr driver.IDriver[M], relationships ...string) *FormSubmit[M] {
	return &FormSubmit[M]{
		Context:             context.NewContext(request, writer),
		Model:               model,
		Operation:           string(operation),
		TargetID:            targetID,
		RecordParamStr:      "id",
		Driver:              dr,
		Data:                make(url.Values),
		recordLoaded:        model != nil || targetID == "",
		recordRelationships: append([]string(nil), relationships...),
	}
}
