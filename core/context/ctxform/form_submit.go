package ctxform

import (
	stdcontext "context"
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/callbackerr"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/formstate"
	"github.com/goiridium/iridium/core/internal/routeparam"
	"github.com/goiridium/iridium/network/routes"
)

// FormSubmit is the context for a form submission.
// On certain pages, namely edit, or view it can retrieve the current record and inject it into *M based on the forms model driver.
// This does not occur on the create page (for example), as the model is not yet created, and hence a null check is required by the end user.
type FormSubmit[M core.Model] struct {
	ctxbase.Context
	// TODO - Model should be removed in favour of our methods
	Model          *M
	Operation      string
	TargetID       string
	RecordParamStr string
	// FieldIDPrefixStr starts the ids of the form's fields ("edit-") when the
	// form shares its page with another.
	FieldIDPrefixStr string
	Driver           driver.IDriver[M]
	// SubmitState is the request's draft.
	SubmitState

	// RecordInstanceIDStr identifies the rendered copy of the form that
	// submitted this request. It is restored from authenticated advisory
	// metadata in the checkpoint and populated before callbacks run. Empty on
	// recordless (create) submissions.
	RecordInstanceIDStr string

	// createsRecord marks a form whose operation was set to create. The value
	// its route has for RecordParamStr names something else, such as the row
	// an action was opened from, so it is never this form's record.
	createsRecord bool

	recordLoaded        bool
	recordErr           error
	recordRelationships []string
	recordResolverFn    func() (*M, error)
	formModelFn         func() (*M, []any, error)
	stateReconcileFn    func(*M) error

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

// Param returns a route value: the form's target record for its configured
// parameter, and otherwise the value captured by the request's route. In a form
// whose operation is set to create, a value the route has always comes first.
// In a form opened from a table's row, "id" is the row's record ID.
func (fs *FormSubmit[M]) Param(name string) string {
	if name == "id" && fs.Context.Param(routes.TableRowParam) != "" {
		name = routes.TableRowParam
	}
	value := fs.Context.Param(name)
	if name == fs.RecordParamStr && fs.TargetID != "" && (value == "" || !fs.createsRecord) {
		return fs.TargetID
	}
	return value
}

// IntParam validates a bounded integer route value.
func (fs *FormSubmit[M]) IntParam(name string, minValue, maxValue int) (int, error) {
	return routeparam.IntValue(name, fs.Param(name), minValue, maxValue)
}

// State returns an immutable snapshot of the current draft. The snapshot is
// safe to retain across rendering and callback boundaries.
func (fs *FormSubmit[M]) State() formstate.View {
	if fs == nil {
		return formstate.View{}
	}
	return fs.SubmitState.State()
}

// SetState attaches the one mutable draft instance to this request lifecycle.
// The state pointer is intentionally shared with the lifecycle manager; a
// defensive copy here would create a second authority.
func (fs *FormSubmit[M]) SetState(state *formstate.State) error {
	if fs == nil {
		return errors.New("form state context is unavailable")
	}
	return fs.SubmitState.SetState(state)
}

// LockStateAttachment makes the current state pointer immutable for the rest
// of this lifecycle. Preflight work uses CloneForState so it cannot bypass
// this boundary by resolving against the live request context.
func (fs *FormSubmit[M]) LockStateAttachment() {
	if fs != nil {
		fs.SubmitState.LockStateAttachment()
	}
}

func (fs *FormSubmit[M]) StateAttachmentLocked() bool {
	return fs != nil && fs.SubmitState.StateAttachmentLocked()
}

// CanMutateState reports whether the current callback may change the draft.
// Definition preflight resolves the same field graph against an isolated,
// read-only state and must use render-only fallbacks when a value is stale.
func (fs *FormSubmit[M]) CanMutateState() bool {
	return fs != nil && fs.SubmitState.CanMutateState()
}

func (fs *FormSubmit[M]) StatePointer() *formstate.State {
	if fs == nil {
		return nil
	}
	return fs.SubmitState.StatePointer()
}

// CloneForState creates an isolated context wrapper for read-only definition
// and field preflight. It keeps request and record metadata while attaching a
// different draft pointer, so preflight resolution cannot mutate the live
// context's state.
func (fs *FormSubmit[M]) CloneForState(state *formstate.State) *FormSubmit[M] {
	if fs == nil {
		return nil
	}
	clone := *fs
	clone.SubmitState = fs.SubmitState.cloneFor(state)
	clone.stateReconcileFn = nil
	return &clone
}

// SetStateCodecParameters supplies the authenticated previous-render context
// used by a state codec when decoding an unchanged browser representation.
// The values are metadata such as a timezone, never field values or secrets.
func (fs *FormSubmit[M]) SetStateCodecParameters(parameters map[string]string) {
	if fs == nil {
		return
	}
	fs.SubmitState.SetStateCodecParameters(parameters)
}

func (fs *FormSubmit[M]) StateCodecParameters() map[string]string {
	if fs == nil {
		return map[string]string{}
	}
	return fs.SubmitState.StateCodecParameters()
}

func (fs *FormSubmit[M]) StateCodecParameter(name string) string {
	if fs == nil {
		return ""
	}
	return fs.SubmitState.StateCodecParameter(name)
}

// WithStateReadOnly runs a definition/configuration callback against the
// trusted draft without allowing that callback to mutate it. Lifecycle hooks
// use the normal mutation APIs after resolution has completed.
func (fs *FormSubmit[M]) WithStateReadOnly(fn func()) {
	if fs == nil {
		return
	}
	fs.SubmitState.WithStateReadOnly(fn)
}

// prepareState gives a writable request a draft with its operation and
// record before a write creates one without them.
func (fs *FormSubmit[M]) prepareState() {
	if !fs.stateWritesBlocked {
		fs.ensureState()
	}
}

// ClearState records an explicit empty value through the state contract.
func (fs *FormSubmit[M]) ClearState(path string) error {
	fs.prepareState()
	return fs.SubmitState.ClearState(path)
}

// SetStateValue stores an explicit canonical value in the current draft.
func (fs *FormSubmit[M]) SetStateValue(path string, value formstate.Value) error {
	fs.prepareState()
	return fs.SubmitState.SetStateValue(path, value)
}

// InitializeStateValue stores a value only when the field has not been
// initialized. Field defaults use this boundary so a newly materialized
// field becomes part of an existing clean baseline without overwriting a
// restored draft.
func (fs *FormSubmit[M]) InitializeStateValue(path string, value formstate.Value) (bool, error) {
	fs.prepareState()
	return fs.SubmitState.InitializeStateValue(path, value)
}

// ResetState removes one or more initialized entries. With no paths it resets
// the entire draft while preserving the form identity and transport metadata.
func (fs *FormSubmit[M]) ResetState(paths ...string) error {
	fs.prepareState()
	return fs.SubmitState.ResetState(paths...)
}

// ReplaceState replaces draft values without allowing callers to change
// identity, touched state, or the clean baseline.
func (fs *FormSubmit[M]) ReplaceState(values map[string]formstate.Value) error {
	fs.prepareState()
	return fs.SubmitState.ReplaceState(values)
}

// SetStateCollection records server-owned repeater identities and order in
// the current draft. The browser may reference these IDs in structural
// commands but cannot create or replace them.
func (fs *FormSubmit[M]) SetStateCollection(path string, itemIDs []string) error {
	fs.prepareState()
	return fs.SubmitState.SetStateCollection(path, itemIDs)
}

// MarkStateClean records an explicit completion boundary for the current
// draft. Persistence calls this after a successful save; custom actions may
// call it when their own durable completion has been confirmed. The clean
// baseline digest itself is captured during response finalization, after
// non-retained values have been pruned, so a retention-excluded value is
// never hashed into the baseline.
func (fs *FormSubmit[M]) MarkStateClean() error {
	if fs == nil {
		return errors.New("form state is unavailable")
	}
	return fs.SubmitState.MarkStateClean()
}

func (fs *FormSubmit[M]) StateCleanRequested() bool {
	return fs != nil && fs.SubmitState.StateCleanRequested()
}

func (fs *FormSubmit[M]) StateCollection(path string) (formstate.Collection, bool) {
	if fs == nil {
		return formstate.Collection{}, false
	}
	return fs.SubmitState.StateCollection(path)
}

// FormValues returns the current permitted browser representation as a
// defensive copy. It is an integration boundary; use State for lossless
// missing/null/invalid semantics.
func (fs *FormSubmit[M]) FormValues() url.Values {
	if fs == nil {
		return make(url.Values)
	}
	return fs.SubmitState.FormValues()
}

// SetFormValuesOverride supplies a render-only browser projection. It never
// changes the canonical draft used by FormModel or checkpoint sealing.
func (fs *FormSubmit[M]) SetFormValuesOverride(values url.Values) {
	if fs == nil {
		return
	}
	fs.SubmitState.SetFormValuesOverride(values)
}

// SetStateMutationHandler connects explicit callback writes to the owning
// lifecycle manager. The handler returns the current display projection so a
// copied field context observes the same values as the form context.
func (fs *FormSubmit[M]) SetStateMutationHandler(fn func(string) (url.Values, error)) {
	if fs == nil {
		return
	}
	fs.SubmitState.SetStateMutationHandler(fn)
}

func cloneURLValues(values url.Values) url.Values {
	copyValues := make(url.Values, len(values))
	for key, items := range values {
		copyValues[key] = append([]string(nil), items...)
	}
	return copyValues
}

func cloneStringMap(values map[string]string) map[string]string {
	if values == nil {
		return map[string]string{}
	}
	copyValues := make(map[string]string, len(values))
	for key, value := range values {
		copyValues[key] = value
	}
	return copyValues
}

func (fs *FormSubmit[M]) ensureState() *formstate.State {
	if fs.state == nil {
		fs.state = formstate.NewWithIdentity(formstate.Identity{Operation: fs.Operation, RecordID: fs.TargetID})
	}
	return fs.state
}

func stateToValues(view formstate.View) url.Values {
	values := make(url.Values)
	for path, value := range view.Values() {
		switch value.Kind() {
		case formstate.KindPresent:
			values[path] = value.Values()
		case formstate.KindNull:
			values[path] = []string{""}
		case formstate.KindInvalid:
			values[path] = value.Raw()
		}
	}
	return values
}

// Halt aborts the current form lifecycle stage (fill / validation+action /
// live) and surfaces an error built from msg. Use it from form-level hooks
// (Action, BeforeAction, MutateStateBeforeValidation, ...) — or any field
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
// A builder callback (LabelFn, HiddenFn, InFn) may return it too: the form
// halts, where another error would fail the request (see callbackerr). If you
// call Halt without returning it, execution continues and the lifecycle still
// short-circuits at the next stage boundary, but you should return promptly.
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
// first successful lookup is cached for the remainder of the request. It is
// nil for a new record, and for a form with neither a driver nor a FillModel:
// its route may name a record (a row action's form, say), but nothing loads it.
// An edit or view form is about its record, so there that is an error.
func (fs *FormSubmit[M]) Record() (*M, error) {
	if fs.recordLoaded {
		return fs.Model, fs.recordErr
	}
	if fs.recordResolverFn == nil {
		if fs.TargetID == "" {
			fs.recordLoaded = true
			return nil, nil
		}
		if fs.Driver == nil && fs.Operation != string(enum.FormOperationEdit) && fs.Operation != string(enum.FormOperationView) {
			return nil, nil
		}
	}
	return fs.RefreshRecord()
}

// StoredRecord returns the record the form's driver loaded for this request,
// or nil: a create form has none, and a model from FillModel may be one the app
// made to start from.
func (fs *FormSubmit[M]) StoredRecord() any {
	if fs == nil || fs.Model == nil || fs.TargetID == "" || fs.recordResolverFn != nil {
		return nil
	}
	return fs.Model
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

// SetFormModelResolver binds the form lifecycle used by FormModel and Save. fn
// returns the model, with pointers to its fields whose zero value the form
// shows (see driver.WithZeros).
func (fs *FormSubmit[M]) SetFormModelResolver(fn func() (model *M, zeros []any, err error)) {
	fs.formModelFn = fn
}

// SetSavedStateReconciler binds the authoritative persistence result back to
// the canonical draft before the clean baseline is established.
func (fs *FormSubmit[M]) SetSavedStateReconciler(fn func(*M) error) {
	if fs == nil {
		return
	}
	fs.stateReconcileFn = fn
}

// FormModel returns a fresh model containing the current effective form state.
// It returns the error of a builder callback that failed the request (a
// field's DehydratedFn, say; see callbackerr) instead of a model built on the
// zero value it left, so Save stores nothing then.
//
// The request's context then names the zeros the form shows (see
// driver.WithZeros), for Save and for an Action that calls the driver itself:
// ctx.Driver.Create(ctx.Request.Context(), model).
func (fs *FormSubmit[M]) FormModel() (*M, error) {
	if fs.formModelFn == nil {
		return nil, errors.New("form model is unavailable before the form lifecycle is resolved")
	}
	model, zeros, err := fs.formModelFn()
	if err != nil {
		return nil, err
	}
	if err := callbackerr.Err(fs.requestContext()); err != nil {
		return nil, err
	}
	if fs.Request != nil && len(zeros) > 0 {
		fs.Request = fs.Request.WithContext(driver.WithZeros(fs.Request.Context(), zeros...))
	}
	return model, nil
}

// Save persists the current form model and caches the authoritative model
// returned by the driver. Record-backed forms update; recordless forms create.
// The draft then holds what was stored. In the form's Action, a field the
// model has no field for (a select of related IDs, say) keeps the user's value
// until the Action returns, so the Action can store it apart from the model.
// When the record no longer exists (another person deleted it, or it left the
// driver's scope, after the request loaded it), the error still wraps
// driver.ErrNotFound and answers the request with 404, as a request for a
// record that's gone does.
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
		// The relationships the form loaded are the ones its fields edit; a
		// driver that stores them apart from the record saves them too.
		saved, err = fs.Driver.Update(driver.WithRelations(fs.requestContext(), fs.recordRelationships...), model)
		if errors.Is(err, driver.ErrNotFound) {
			err = recordGone{err}
		}
	} else {
		saved, err = fs.Driver.Create(fs.requestContext(), model)
	}
	if err != nil {
		return nil, err
	}
	if len(saved) != 1 || saved[0] == nil {
		return nil, fmt.Errorf("form save expected one persisted model, got %d", len(saved))
	}
	// A model without an ID (an append-only store, a table without a primary
	// key) has no record to move the draft to: the form stays a create form.
	if id := core.GetID(saved[0]); fs.TargetID == "" && id != "" {
		fs.TargetID = id
		if err := fs.ensureState().TransitionRecord(fs.TargetID); err != nil {
			return nil, err
		}
		if idField := core.GetIDFieldName[M](); idField != "" {
			if err := fs.SetStateValue(idField, formstate.Present(fs.TargetID)); err != nil {
				return nil, err
			}
		}
	}
	fs.SetRecord(saved[0])
	if fs.stateReconcileFn != nil {
		if err := fs.stateReconcileFn(saved[0]); err != nil {
			return nil, err
		}
	}
	if err := fs.MarkStateClean(); err != nil {
		return nil, err
	}
	return saved[0], nil
}

// recordGone is an update whose record was gone by the time it was written:
// a 404, not a server failure.
type recordGone struct{ err error }

func (e recordGone) Error() string   { return "save: the record no longer exists: " + e.err.Error() }
func (e recordGone) Unwrap() error   { return e.err }
func (e recordGone) HTTPStatus() int { return http.StatusNotFound }

func (e recordGone) TranslationKey() string { return "errors.record_gone" }

func (fs *FormSubmit[M]) requestContext() stdcontext.Context {
	if fs.Request == nil {
		return stdcontext.Background()
	}
	return fs.Request.Context()
}

func NewFormSubmitContext[M core.Model, Operation ~string](request *http.Request, writer http.ResponseWriter, model *M, operation Operation, dr driver.IDriver[M], relationships ...string) *FormSubmit[M] {
	return &FormSubmit[M]{
		Context:             ctxbase.NewContext(request, writer),
		Model:               model,
		Operation:           string(operation),
		RecordParamStr:      "id",
		Driver:              dr,
		SubmitState:         SubmitState{state: formstate.NewWithIdentity(formstate.Identity{Operation: string(operation)})},
		recordLoaded:        model != nil,
		recordRelationships: append([]string(nil), relationships...),
	}
}
func NewFormSubmitContextWithTargetID[M core.Model, Operation ~string](request *http.Request, writer http.ResponseWriter, model *M, operation Operation, targetID string, dr driver.IDriver[M], relationships ...string) *FormSubmit[M] {
	return &FormSubmit[M]{
		Context:             ctxbase.NewContext(request, writer),
		Model:               model,
		Operation:           string(operation),
		TargetID:            targetID,
		RecordParamStr:      "id",
		Driver:              dr,
		SubmitState:         SubmitState{state: formstate.NewWithIdentity(formstate.Identity{Operation: string(operation), RecordID: targetID})},
		recordLoaded:        model != nil || targetID == "",
		recordRelationships: append([]string(nil), relationships...),
	}
}
