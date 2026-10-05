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
	"github.com/iridiumgo/iridium/core/formstate"
	"github.com/iridiumgo/iridium/core/internal/routeparam"
)

// FormSubmit is the context for a form submission.
// On certain pages, namely edit, or view it can retrieve the current record and inject it into *M based on the forms model driver.
// This does not occur on the create page (for example), as the model is not yet created, and hence a null check is required by the end user.
type FormSubmit[M core.Model] struct {
	context.Context
	// TODO - Model should be removed in favour of our methods
	Model                 *M
	Operation             string
	TargetID              string
	RecordParamStr        string
	Driver                driver.IDriver[M]
	state                 *formstate.State
	stateWritesBlocked    bool
	stateAttachmentLocked bool

	// RecordInstanceIDStr identifies the rendered copy of the form that
	// submitted this request. It is restored from authenticated advisory
	// metadata in the checkpoint and populated before callbacks run. Empty on
	// recordless (create) submissions.
	RecordInstanceIDStr string

	recordLoaded         bool
	recordErr            error
	recordRelationships  []string
	recordResolverFn     func() (*M, error)
	formModelFn          func() (*M, error)
	stateReconcileFn     func(*M) error
	formValuesOverride   url.Values
	stateMutationFn      func(string) (url.Values, error)
	stateCleanRequested  bool
	stateCodecParameters map[string]string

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

// State returns an immutable snapshot of the current draft. The snapshot is
// safe to retain across rendering and callback boundaries.
func (fs *FormSubmit[M]) State() formstate.View {
	if fs == nil || fs.state == nil {
		return formstate.View{}
	}
	return fs.state.View()
}

// SetState attaches the one mutable draft instance to this request lifecycle.
// The state pointer is intentionally shared with the lifecycle manager; a
// defensive copy here would create a second authority.

func (fs *FormSubmit[M]) SetState(state *formstate.State) error {
	if fs == nil {
		return errors.New("form state context is unavailable")
	}
	if state == nil {
		return errors.New("form state cannot be nil")
	}
	if fs.stateWritesBlocked {
		return errors.New("form state is read-only during definition resolution")
	}
	if fs.stateAttachmentLocked && fs.state != state {
		return errors.New("form state attachment is already locked")
	}
	if fs.state != state {
		fs.stateCleanRequested = false
		fs.formValuesOverride = nil
	}
	fs.state = state
	return nil
}

// LockStateAttachment makes the current state pointer immutable for the rest
// of this lifecycle. Preflight work uses CloneForState so it cannot bypass
// this boundary by resolving against the live request context.
func (fs *FormSubmit[M]) LockStateAttachment() {
	if fs != nil {
		fs.stateAttachmentLocked = true
	}
}

func (fs *FormSubmit[M]) StateAttachmentLocked() bool {
	return fs != nil && fs.stateAttachmentLocked
}

// CanMutateState reports whether the current callback may change the draft.
// Definition preflight resolves the same field graph against an isolated,
// read-only state and must use render-only fallbacks when a value is stale.
func (fs *FormSubmit[M]) CanMutateState() bool {
	return fs != nil && !fs.stateWritesBlocked
}

func (fs *FormSubmit[M]) StatePointer() *formstate.State {
	if fs == nil {
		return nil
	}
	return fs.state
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
	clone.state = state
	clone.stateAttachmentLocked = false
	clone.stateWritesBlocked = false
	clone.formValuesOverride = nil
	clone.stateMutationFn = nil
	clone.stateReconcileFn = nil
	clone.stateCodecParameters = cloneStringMap(fs.stateCodecParameters)
	return &clone
}

// SetStateCodecParameters supplies the authenticated previous-render context
// used by a state codec when decoding an unchanged browser representation.
// The values are metadata such as a timezone, never field values or secrets.
func (fs *FormSubmit[M]) SetStateCodecParameters(parameters map[string]string) {
	if fs == nil {
		return
	}
	fs.stateCodecParameters = cloneStringMap(parameters)
}

func (fs *FormSubmit[M]) StateCodecParameters() map[string]string {
	if fs == nil {
		return map[string]string{}
	}
	return cloneStringMap(fs.stateCodecParameters)
}

func (fs *FormSubmit[M]) StateCodecParameter(name string) string {
	if fs == nil {
		return ""
	}
	return fs.stateCodecParameters[name]
}

// WithStateReadOnly runs a definition/configuration callback against the
// trusted draft without allowing that callback to mutate it. Lifecycle hooks
// use the normal mutation APIs after resolution has completed.
func (fs *FormSubmit[M]) WithStateReadOnly(fn func()) {
	if fs == nil || fn == nil {
		return
	}
	previous := fs.stateWritesBlocked
	fs.stateWritesBlocked = true
	defer func() {
		fs.stateWritesBlocked = previous
	}()
	fn()
}

// ClearState records an explicit empty value through the state contract.
func (fs *FormSubmit[M]) ClearState(path string) error {
	if fs.stateWritesBlocked {
		return errors.New("form state is read-only during definition resolution")
	}
	state := fs.ensureState()
	if err := state.Clear(path); err != nil {
		return err
	}
	fs.stateCleanRequested = false
	fs.formValuesOverride = nil
	return nil
}

// SetStateValue stores an explicit canonical value in the current draft.
func (fs *FormSubmit[M]) SetStateValue(path string, value formstate.Value) error {
	if fs.stateWritesBlocked {
		return errors.New("form state is read-only during definition resolution")
	}
	state := fs.ensureState()
	if err := state.Set(path, value); err != nil {
		return err
	}
	fs.stateCleanRequested = false
	fs.formValuesOverride = nil
	if fs.stateMutationFn != nil {
		values, err := fs.stateMutationFn(path)
		if err != nil {
			return err
		}
		fs.formValuesOverride = cloneURLValues(values)
	}
	return nil
}

// InitializeStateValue stores a value only when the field has not been
// initialized. Field defaults use this boundary so a newly materialized
// field becomes part of an existing clean baseline without overwriting a
// restored draft.
func (fs *FormSubmit[M]) InitializeStateValue(path string, value formstate.Value) (bool, error) {
	if fs.stateWritesBlocked {
		// Defaults are part of field resolution, not an explicit request
		// mutation. A read-only preflight must be able to resolve the field
		// graph without changing the accepted draft.
		return false, nil
	}
	initialized, err := fs.ensureState().Initialize(path, value)
	if initialized {
		fs.stateCleanRequested = false
		fs.formValuesOverride = nil
	}
	return initialized, err
}

// ResetState removes one or more initialized entries. With no paths it resets
// the entire draft while preserving the form identity and transport metadata.
func (fs *FormSubmit[M]) ResetState(paths ...string) error {
	if fs.stateWritesBlocked {
		return errors.New("form state is read-only during definition resolution")
	}
	state := fs.ensureState()
	if len(paths) == 0 {
		if err := state.Replace(map[string]formstate.Value{}); err != nil {
			return err
		}
	} else {
		for _, path := range paths {
			if err := state.Reset(path); err != nil {
				return err
			}
		}
	}
	fs.stateCleanRequested = false
	fs.formValuesOverride = nil
	return nil
}

// ReplaceState replaces draft values without allowing callers to change
// identity, touched state, or the clean baseline.
func (fs *FormSubmit[M]) ReplaceState(values map[string]formstate.Value) error {
	if fs.stateWritesBlocked {
		return errors.New("form state is read-only during definition resolution")
	}
	state := fs.ensureState()
	if err := state.Replace(values); err != nil {
		return err
	}
	fs.stateCleanRequested = false
	fs.formValuesOverride = nil
	return nil
}

// SetStateCollection records server-owned repeater identities and order in
// the current draft. The browser may reference these IDs in structural
// commands but cannot create or replace them.
func (fs *FormSubmit[M]) SetStateCollection(path string, itemIDs []string) error {
	if fs.stateWritesBlocked {
		return errors.New("form state is read-only during definition resolution")
	}
	state := fs.ensureState()
	if err := state.SetCollection(path, itemIDs); err != nil {
		return err
	}
	fs.stateCleanRequested = false
	return nil
}

// MarkStateClean records an explicit completion boundary for the current
// draft. Persistence calls this after a successful save; custom actions may
// call it when their own durable completion has been confirmed. The clean
// baseline digest itself is captured during response finalization, after
// non-retained values have been pruned, so a retention-excluded value is
// never hashed into the baseline.
func (fs *FormSubmit[M]) MarkStateClean() error {
	if fs == nil || fs.state == nil {
		return errors.New("form state is unavailable")
	}
	fs.stateCleanRequested = true
	return nil
}

func (fs *FormSubmit[M]) StateCleanRequested() bool {
	return fs != nil && fs.stateCleanRequested
}

func (fs *FormSubmit[M]) StateCollection(path string) (formstate.Collection, bool) {
	if fs == nil || fs.state == nil {
		return formstate.Collection{}, false
	}
	return fs.state.Collection(path)
}

// FormValues returns the current permitted browser representation as a
// defensive copy. It is an integration boundary; use State for lossless
// missing/null/invalid semantics.
func (fs *FormSubmit[M]) FormValues() url.Values {
	if fs == nil {
		return make(url.Values)
	}
	if fs.state != nil {
		if fs.formValuesOverride != nil {
			return cloneURLValues(fs.formValuesOverride)
		}
		return stateToValues(fs.state.View())
	}
	return make(url.Values)
}

// SetFormValuesOverride supplies a render-only browser projection. It never
// changes the canonical draft used by FormModel or checkpoint sealing.
func (fs *FormSubmit[M]) SetFormValuesOverride(values url.Values) {
	if fs == nil {
		return
	}
	fs.formValuesOverride = cloneURLValues(values)
}

// SetStateMutationHandler connects explicit callback writes to the owning
// lifecycle manager. The handler returns the current display projection so a
// copied field context observes the same values as the form context.
func (fs *FormSubmit[M]) SetStateMutationHandler(fn func(string) (url.Values, error)) {
	if fs == nil {
		return
	}
	fs.stateMutationFn = fn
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

// SetSavedStateReconciler binds the authoritative persistence result back to
// the canonical draft before the clean baseline is established.
func (fs *FormSubmit[M]) SetSavedStateReconciler(fn func(*M) error) {
	if fs == nil {
		return
	}
	fs.stateReconcileFn = fn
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
		state:               formstate.NewWithIdentity(formstate.Identity{Operation: string(operation)}),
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
		state:               formstate.NewWithIdentity(formstate.Identity{Operation: string(operation), RecordID: targetID}),
		recordLoaded:        model != nil || targetID == "",
		recordRelationships: append([]string(nil), relationships...),
	}
}
