package form

import (
	"context"
	"errors"
	"math/big"
	"net/http"
	"net/url"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/blocks/bfield"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/fieldutil"
	"github.com/goiridium/iridium/core/files"
	"github.com/goiridium/iridium/core/form/options"
	"github.com/goiridium/iridium/core/formstate"
	"github.com/goiridium/iridium/core/internal/recordlookup"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/routes"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/internal/count"
	"github.com/goiridium/iridium/network/helpers"
)

const (
	StateFieldName = "_iridium_state"
	MetaFieldName  = "_iridium_meta"
)

// erasedConfig is the config of the app ctx's request belongs to.
func erasedConfig(ctx *ctxform.Erased) *config.IridiumConfig {
	if ctx == nil {
		return config.From(nil)
	}
	return ctx.Base.Config()
}

func valuesToState(data url.Values) map[string]formstate.Value {
	values := make(map[string]formstate.Value, len(data))
	for path, items := range data {
		values[path] = formstate.PresentValues(items)
	}
	return values
}

// initialValuesToState keeps the record's values, zeros included, while leaving
// its empty ones absent so the field definition can supply its configured
// default. Empty values received from the browser are still present values and
// must go through valuesToState unchanged during live and action requests.
func initialValuesToState(data url.Values) map[string]formstate.Value {
	values := make(map[string]formstate.Value, len(data))
	for path, items := range data {
		if slices.ContainsFunc(items, func(item string) bool { return item != "" }) {
			values[path] = formstate.PresentValues(items)
		}
	}
	return values
}

// finalizeFormState records the current authenticated render contract and
// issues the next sealed checkpoint. It runs after all render-time mutations,
// so an accepted response can never advertise an earlier draft revision.
func finalizeFormState(ctx *ctxform.Erased, lifecycle *formLifecycle, fields *field.FormResolutionResult, formID, routeFamily, feid string, preserveContract bool, acknowledgedValues url.Values) (string, error) {
	if lifecycle == nil || lifecycle.State == nil || fields == nil {
		return "", errors.New("form state lifecycle is unavailable")
	}
	if preserveContract {
		if err := acknowledgeSubmittedBrowserValues(lifecycle.State, acknowledgedValues); err != nil {
			return "", err
		}
	} else {
		if err := lifecycle.SetStateContract(fields); err != nil {
			return "", err
		}
	}
	// A successful save requests a clean baseline. Capture it here, after
	// both contract paths have pruned non-retained values, so retention
	// secrets never enter the baseline digest and the accepted draft reports
	// clean against the retained projection.
	if ctx.StateCleanRequested() {
		lifecycle.State.SetBaselineFromCurrent(nil)
		lifecycle.State.ClearTouched()
	}
	for _, path := range fields.TouchedFields.ToSlice() {
		if err := lifecycle.State.Touch(path); err != nil {
			return "", err
		}
	}
	advisory := lifecycle.State.Advisory()
	if *ctx.TargetID != "" {
		if advisory.ObservedAt == 0 {
			advisory.ObservedAt = time.Now().UnixMicro()
		}
		if *ctx.RecordInstanceIDStr != "" {
			advisory.InstanceID = *ctx.RecordInstanceIDStr
		}
		if err := lifecycle.State.SetAdvisory(advisory); err != nil {
			return "", err
		}
	}
	sessionID := ctx.Base.GetFormBindingID()
	if sessionID == "" {
		return "", errors.New("form state session binding is unavailable")
	}
	userID := ""
	if user, ok := ctx.Custom.User(); ok && user != nil {
		userID = user.GetID()
	}
	binding := formstate.Binding{
		FormID: formID, RouteFamily: routeFamily, Panel: ctx.Custom.PanelPath(), UserID: userID,
		SessionID: sessionID, Operation: *ctx.Operation, RecordID: *ctx.TargetID, FEID: feid,
		Tenant: requestScope(ctx.Base.Request, routeFamily),
	}
	if err := lifecycle.State.BindIdentity(formstate.Identity{
		FormID: binding.FormID, RouteFamily: binding.RouteFamily, Panel: binding.Panel, Tenant: binding.Tenant,
		UserID: binding.UserID, SessionID: binding.SessionID, Operation: binding.Operation, RecordID: binding.RecordID,
		FEID: binding.FEID, DraftID: lifecycle.State.Identity().DraftID,
	}); err != nil {
		return "", err
	}
	codec, err := formStateCodec(erasedConfig(ctx))
	if err != nil {
		return "", err
	}
	token, err := codec.Seal(lifecycle.State, binding)
	if err != nil {
		return "", err
	}
	return token, nil
}

// acknowledgeSubmittedBrowserValues records the last complete body for a
// response that deliberately does not swap the form. It is separate from the
// rendered fingerprint: a server callback may have changed canonical state
// without changing the controls the browser still displays. The next body can
// therefore be recognized as an acknowledged echo instead of applying the
// stale controls over the server result.
func acknowledgeSubmittedBrowserValues(state *formstate.State, submitted url.Values) error {
	if state == nil {
		return errors.New("form state lifecycle is unavailable")
	}
	contract := state.SubmissionContract()
	if err := pruneNonRetainedState(state, contract); err != nil {
		return err
	}
	for index, item := range contract.Fields {
		if item.ControlName == "" {
			continue
		}
		if !contractRetainsState(item) {
			// Keep the empty render projection, never the submitted secret.
			contract.Fields[index].AcceptedBrowserFingerprint = item.BrowserFingerprint
			continue
		}
		values, _, err := submittedValues(item, submitted)
		if err != nil {
			return formstate.NewFailure(formstate.FailureInvalid)
		}
		contract.Fields[index].AcceptedBrowserFingerprint = formstate.BrowserFingerprint(shownBrowserValues(item, values))
	}
	return state.SetSubmissionContract(contract)
}

// submittedValues returns what a submission holds for a control, and whether
// it holds anything. Some controls send nothing when they are empty: while
// one can be edited, nothing is its empty value.
func submittedValues(item formstate.FieldContract, submitted url.Values) ([]string, bool, error) {
	values, present := submitted[item.ControlName]
	if !present && item.Omission == formstate.OmissionAccept && item.Parameters["missing"] == "empty" {
		values, present = []string{}, true
	}
	if !present || item.Parameters["switch"] != "true" {
		return values, present, nil
	}
	values, err := normalizeSwitchSubmission(values)
	return values, true, err
}

func formStateCodec(cfg *config.IridiumConfig) (*formstate.Codec, error) {
	if cfg.AppEncryptionKey == "" {
		return nil, errors.New("form state encryption is not configured")
	}
	return cfg.NewFormStateCodec()
}

type formStateDiagnostic struct {
	requestID   string
	formID      string
	routeFamily string
	operation   string
	revision    uint64
	commands    string
}

func formStateDiagnosticFor(ctx *ctxform.Erased, v *formHandle, state *formstate.State, commands []formstate.StructuralCommand) formStateDiagnostic {
	formID, routeFamily := stateFormIdentity(v)
	diagnostic := formStateDiagnostic{
		requestID:   "-",
		formID:      diagnosticFormValue(formID),
		routeFamily: diagnosticFormValue(routeFamily),
		operation:   "-",
		commands:    diagnosticCommandTypes(commands),
	}
	if ctx != nil {
		diagnostic.operation = diagnosticFormValue(*ctx.Operation)
		if ctx.Base.Request != nil {
			diagnostic.requestID = diagnosticFormValue(ctx.Base.Request.Header.Get(helpers.RequestIDHeaderName))
		}
	}
	if diagnostic.operation == "-" && state != nil {
		diagnostic.operation = diagnosticFormValue(state.Identity().Operation)
	}
	if state != nil {
		diagnostic.revision = state.Metadata().Revision
	}
	return diagnostic
}

func diagnosticCommandTypes(commands []formstate.StructuralCommand) string {
	if len(commands) == 0 {
		return "-"
	}
	types := make([]string, 0, len(commands))
	for _, command := range commands {
		types = append(types, diagnosticFormValue(string(command.Type)))
	}
	return strings.Join(types, ",")
}

func diagnosticFormValue(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "-"
	}
	var builder strings.Builder
	for _, char := range value {
		if builder.Len() >= 96 {
			break
		}
		switch {
		case char >= 'a' && char <= 'z', char >= 'A' && char <= 'Z', char >= '0' && char <= '9':
			builder.WriteRune(char)
		case strings.ContainsRune("-_.:/[]", char):
			builder.WriteRune(char)
		default:
			builder.WriteByte('_')
		}
	}
	if builder.Len() == 0 {
		return "-"
	}
	return builder.String()
}

func (d formStateDiagnostic) rejection(stage, reason string, err error) {
	logger.Debug(
		"form state rejected request=%s form=%s route=%s operation=%s stage=%s revision=%d commands=%s reason=%s error=%T",
		d.requestID, d.formID, d.routeFamily, d.operation, diagnosticFormValue(stage), d.revision,
		d.commands, diagnosticFormValue(reason), err,
	)
}

// controlRejection is rejection for an input the browser posted, which it
// names: the input of the app's own markup that the form didn't render.
func (d formStateDiagnostic) controlRejection(stage, reason, control string, err error) {
	logger.Debug(
		"form state rejected request=%s form=%s route=%s operation=%s stage=%s revision=%d commands=%s reason=%s control=%s error=%T",
		d.requestID, d.formID, d.routeFamily, d.operation, diagnosticFormValue(stage), d.revision,
		d.commands, diagnosticFormValue(reason), diagnosticFormValue(control), err,
	)
}

func (d formStateDiagnostic) fieldRejection(stage, reason string, err error, item formstate.FieldContract) {
	logger.Debug(
		"form state rejected request=%s form=%s route=%s operation=%s stage=%s revision=%d commands=%s reason=%s path=%s control=%s omission=%s missing=%s error=%T",
		d.requestID, d.formID, d.routeFamily, d.operation, diagnosticFormValue(stage), d.revision,
		d.commands, diagnosticFormValue(reason), diagnosticFormValue(item.Path), diagnosticFormValue(item.ControlName),
		diagnosticFormValue(item.Omission), diagnosticFormValue(item.Parameters["missing"]), err,
	)
}

func (d formStateDiagnostic) accepted(stage string, revision uint64, triggerPath string) {
	logger.Debug(
		"form state accepted request=%s form=%s route=%s operation=%s stage=%s revision=%d commands=%s trigger=%s token=issued",
		d.requestID, d.formID, d.routeFamily, d.operation, diagnosticFormValue(stage), revision, d.commands,
		diagnosticFormValue(triggerPath),
	)
}

// restoreFormState authenticates the last accepted draft. Complete browser
// controls are decoded only after a read-only definition preflight; this keeps
// untrusted values out of dynamic-definition callbacks.
func restoreFormState(ctx *ctxform.Erased, v *formHandle, data *helpers.FormData, feid string) (*formstate.State, error) {
	if data == nil || !data.HasState {
		return nil, nil
	}
	state, err := openFormState(ctx, v, data.StateToken, feid)
	if err != nil {
		return nil, err
	}
	return state, nil
}

// prepareStatefulSubmission is shared by refresh, live, and action requests.
// It opens the authenticated checkpoint, decodes the complete control set,
// re-checks the current definition, and applies explicitly ordered structural
// commands before any lifecycle hooks run. saves is true for an action, which
// may store what is submitted; the others only render the form again.
func prepareStatefulSubmission(ctx *ctxform.Erased, v *formHandle, data *helpers.FormData, feid string, saves bool) (*formstate.State, *anyFormDefinition, []string, error) {
	restoredState, err := restoreFormState(ctx, v, data, feid)
	if err != nil {
		formStateDiagnosticFor(ctx, v, nil, data.Meta.Commands).rejection("restore checkpoint", "checkpoint_restore", err)
		return nil, nil, nil, err
	}
	if restoredState == nil {
		return nil, nil, nil, formstate.NewFailure(formstate.FailureInvalid)
	}
	if err := ctx.SetState(restoredState); err != nil {
		return nil, nil, nil, err
	}
	// Record-backed live, refresh, and action requests deliberately defer
	// driver and record resolution until the checkpoint has been authenticated.
	// Load the authoritative record before dynamic field callbacks run so a
	// modal continuation sees the same model-dependent definition as its fill.
	if err := restoreFormRecord(ctx, v); err != nil {
		return nil, nil, nil, err
	}
	definition := resolveFormDefinitionReadOnly(ctx, v)
	restored := newReadOnlyLifecycleManager(definition, ctx, options.NewIgnoreAllFieldValidation(), restoredState)
	if err := restored.validateStateSchema(); err != nil {
		formStateDiagnosticFor(ctx, v, restoredState, data.Meta.Commands).rejection("initial schema", "schema_validation", err)
		return nil, nil, nil, err
	}
	candidateState := restoredState.Clone()
	if err := ctx.SetState(candidateState); err != nil {
		return nil, nil, nil, err
	}
	if idField := core.IDFieldNameOf(ctx.ModelType); idField != "" && *ctx.TargetID != "" {
		if err := candidateState.Set(idField, formstate.Present(*ctx.TargetID)); err != nil {
			return nil, nil, nil, err
		}
	}
	diagnostic := formStateDiagnosticFor(ctx, v, candidateState, data.Meta.Commands)
	var wasEditable func(string) bool
	if !saves {
		wasEditable = restored.editable
	}
	changedPaths, err := prepareCompleteSubmission(definition, ctx, candidateState, data.Values, data.Meta, wasEditable, diagnostic)
	if err != nil {
		diagnostic.rejection("complete submission", "complete_submission", err)
		return nil, nil, nil, err
	}
	definition = resolveFormDefinitionReadOnly(ctx, v)
	candidate := newReadOnlyLifecycleManager(definition, ctx, options.NewIgnoreAllFieldValidation(), candidateState)
	if err := candidate.validateStateSchema(); err != nil {
		diagnostic.rejection("updated schema", "schema_validation", err)
		return nil, nil, nil, err
	}
	if err := validateCurrentSubmissionPolicy(candidate, candidateState, changedPaths, wasEditable); err != nil {
		diagnostic.rejection("submission policy", "submission_policy", err)
		return nil, nil, nil, err
	}
	policy, err := currentStructuralPolicy(candidate, candidateState, data.Meta.Commands)
	if err != nil {
		diagnostic.rejection("structural policy", "structural_policy", err)
		return nil, nil, nil, err
	}
	previousCollections := candidateState.Collections()
	applied, leftOut, err := applyStructuralCommands(candidateState, data.Meta.Commands, policy)
	if err == nil && saves && len(leftOut) > 0 {
		// A save stores the rows as the user left them, or nothing.
		err = formstate.NewFailure(formstate.FailureRefused)
	}
	if err != nil {
		diagnostic.rejection("structural command", "structural_command", err)
		return nil, nil, nil, err
	}
	data.Meta.Commands = applied
	tellLeftOut(ctx, leftOut)
	changedPaths = candidateState.RebaseCollectionPaths(changedPaths, previousCollections)
	// The browser names the fields the user edited. The draft also knows those
	// a refused save marked, and the commands moved the marks with their rows.
	data.Meta.Touched = candidateState.TouchedPaths()
	if len(data.Meta.Commands) > 0 {
		definition = resolveFormDefinitionReadOnly(ctx, v)
	}
	return candidateState, definition, changedPaths, nil
}

func restoreFormRecord(ctx *ctxform.Erased, v *formHandle) error {
	if ctx == nil || v == nil || *ctx.TargetID == "" {
		return nil
	}
	hasDriver, err := v.resolveDriver(ctx)
	if err != nil {
		return err
	}
	record, err := ctx.Record()
	if err == nil && (record != nil || !hasDriver && !v.hasFillModel()) {
		// Without a driver or a FillModel nothing loads a record for this
		// form, so none can be gone.
		return nil
	}
	// The route's record is gone (deleted while the form was open): answer
	// 404 like opening the form for it does, and log a driver failure with
	// its cause.
	var lookup *driver.RecordLookupError
	if !errors.As(err, &lookup) {
		err = &driver.RecordLookupError{Param: v.RecordParamStr, Err: err}
	}
	recordlookup.Log("form", err)
	return err
}

// openFormState authenticates a checkpoint without decoding form controls.
// Binary upload requests use this path because their file body is not an
// ordinary form submission; they still need the same form, session, user and
// record binding checks.
func openFormState(ctx *ctxform.Erased, v *formHandle, token, feid string) (*formstate.State, error) {
	if ctx == nil || v == nil || strings.TrimSpace(token) == "" {
		return nil, formstate.NewFailure(formstate.FailureInvalid)
	}
	formID, routeFamily := stateFormIdentity(v)
	userID := ""
	if user, ok := ctx.Custom.User(); ok && user != nil {
		userID = user.GetID()
	}
	sessionID := ctx.Base.GetFormBindingID()
	if sessionID == "" {
		return nil, formstate.NewFailure(formstate.FailureInvalid)
	}
	binding := formstate.Binding{
		FormID: formID, RouteFamily: routeFamily, Panel: ctx.Custom.PanelPath(), UserID: userID,
		SessionID: sessionID, Operation: *ctx.Operation, RecordID: *ctx.TargetID, FEID: feid,
		Tenant: requestScope(ctx.Base.Request, routeFamily),
	}
	codec, err := formStateCodec(erasedConfig(ctx))
	if err != nil {
		return nil, err
	}
	state, err := codec.Open(token, binding)
	if err != nil && *ctx.Operation == "" && binding.RecordID != "" {
		// Which operation OperationFn chose is known only from the checkpoint,
		// and a create form's is sealed without a record.
		binding.Operation, binding.RecordID = enum.FormOperationCreate.String(), ""
		if created, createErr := codec.Open(token, binding); createErr == nil {
			*ctx.TargetID, *ctx.CreatesRecord = "", true
			state, err = created, nil
		}
	}
	if err != nil {
		formStateDiagnosticFor(ctx, v, nil, nil).rejection("checkpoint authentication", "checkpoint_authentication", err)
		return nil, err
	}
	if *ctx.Operation == "" {
		*ctx.Operation = state.Identity().Operation
	} else if *ctx.Operation != state.Identity().Operation {
		return nil, formstate.NewFailure(formstate.FailureInvalid)
	}
	return state, nil
}

func applyCompleteSubmission(limits formstate.Limits, state *formstate.State, submitted url.Values, meta formstate.SubmissionMeta, diagnostics ...formStateDiagnostic) ([]string, error) {
	if state == nil {
		return nil, formstate.NewFailure(formstate.FailureInvalid)
	}
	diagnostic := formStateDiagnostic{}
	if len(diagnostics) > 0 {
		diagnostic = diagnostics[0]
	}
	if !meta.IsEmpty() || meta.Version != 0 {
		if err := meta.Validate(limits); err != nil {
			return nil, formstate.NewFailure(formstate.FailureInvalid)
		}
	}
	if err := formstate.ValidateSubmittedValues(submitted, limits); err != nil {
		if errors.Is(err, formstate.ErrTooLarge) {
			return nil, formstate.NewFailure(formstate.FailureTooLarge)
		}
		return nil, formstate.NewFailure(formstate.FailureInvalid)
	}
	contract := state.SubmissionContract()
	byPath := make(map[string]formstate.FieldContract, len(contract.Fields))
	byControl := make(map[string]formstate.FieldContract, len(contract.Fields))
	for _, field := range contract.Fields {
		byPath[field.Path] = field
		if field.Codec == "repeater/v1" && field.Parameters["trigger_path"] != "" {
			byPath[field.Parameters["trigger_path"]] = field
		}
		if field.ControlName != "" {
			byControl[field.ControlName] = field
		}
	}
	for key := range submitted {
		if _, ok := byControl[key]; !ok && !isFrameworkSubmissionControl(key) {
			diagnostic.controlRejection("complete submission", "undeclared_control", key, formstate.NewFailure(formstate.FailureInvalid))
			return nil, formstate.NewFailure(formstate.FailureInvalid)
		}
	}
	changed := make([]string, 0, len(contract.Fields))
	for _, item := range contract.Fields {
		if item.ControlName == "" {
			continue
		}
		values, present, err := submittedValues(item, submitted)
		if err != nil {
			diagnostic.fieldRejection("complete submission", "malformed_switch", err, item)
			return nil, formstate.NewFailure(formstate.FailureInvalid)
		}
		// A retained or rejected control is intentionally absent from the
		// browser submission. It must not be converted into a clear operation.
		if !present && item.Omission != formstate.OmissionAccept {
			continue
		}
		if present && item.Parameters["multiple"] != "true" && len(values) > 1 {
			diagnostic.fieldRejection("complete submission", "multiple_values", formstate.NewFailure(formstate.FailureInvalid), item)
			return nil, formstate.NewFailure(formstate.FailureInvalid)
		}
		if !present {
			emptyFingerprint := formstate.BrowserFingerprint(nil)
			if item.Omission == formstate.OmissionAccept && item.Parameters["missing"] != "retain" &&
				emptyFingerprint != item.BrowserFingerprint && emptyFingerprint != item.AcceptedBrowserFingerprint {
				diagnostic.fieldRejection("complete submission", "editable_control_omitted", formstate.NewFailure(formstate.FailureInvalid), item)
				return nil, formstate.NewFailure(formstate.FailureInvalid)
			}
			continue
		}
		values = shownBrowserValues(item, values)
		// Input too long for the draft is refused on its field each time it is
		// sent, though the browser was shown it again.
		if item.Omission == formstate.OmissionAccept && limits.TooLong(values) {
			if err := state.SetTooLong(item.Path, values); err != nil {
				return nil, formstate.NewFailure(formstate.FailureInvalid)
			}
			changed = append(changed, item.Path)
			continue
		}
		if browserShowed(item, values) {
			if item.Parameters[heldAsShownParameter] == "true" {
				if err := holdShown(state, item.Path, values); err != nil {
					return nil, formstate.NewFailure(formstate.FailureInvalid)
				}
			}
			continue
		}
		// A space typed around the value the field already has is no change.
		if item.Parameters[trimParameter] == "true" {
			if values = trimmedValues(values); browserShowed(item, values) {
				continue
			}
		}
		// Nor is the number it has, typed another way.
		if item.Parameters[wholeNumberParameter] == "true" {
			if values = wholeNumbers(values); browserShowed(item, values) {
				continue
			}
		}
		if item.Omission != formstate.OmissionAccept {
			diagnostic.fieldRejection("complete submission", "changed_non_editable", formstate.NewFailure(formstate.FailureInvalid), item)
			return nil, formstate.NewFailure(formstate.FailureInvalid)
		}
		if err := state.SetPresent(item.Path, heldValues(item, values)); err != nil {
			return nil, formstate.NewFailure(formstate.FailureInvalid)
		}
		changed = append(changed, item.Path)
	}
	for _, path := range meta.Touched {
		item, ok := byPath[path]
		if !ok {
			item, ok = byControl[path]
		}
		if !ok || item.Path == "" {
			diagnostic.fieldRejection("complete submission", "undeclared_touched_path", formstate.NewFailure(formstate.FailureInvalid), formstate.FieldContract{Path: path})
			return nil, formstate.NewFailure(formstate.FailureInvalid)
		}
		if err := state.Touch(item.Path); err != nil {
			return nil, formstate.NewFailure(formstate.FailureInvalid)
		}
	}
	return changed, nil
}

// Browsers send a textarea's line breaks as CRLF in a multipart body (every
// form posts one) and show them as LF, whatever the stored value uses.
const lineBreaksParameter = "line_breaks"

// shownBrowserValues returns the submitted values as the browser showed
// them: a textarea's line breaks as LF, which is also what its maxlength
// counted. They are compared with the render and stored when changed.
func shownBrowserValues(item formstate.FieldContract, values []string) []string {
	if item.Parameters[lineBreaksParameter] != "lf" {
		return values
	}
	return normalizeLineBreaks(values)
}

// browserShowed reports whether the values are the ones the browser sent for
// the field last, or was given when it hasn't sent any. After a response that
// left the form on the page, such as a confirmation's, the ones it was given
// first are a change: the user put them back.
func browserShowed(item formstate.FieldContract, values []string) bool {
	fingerprint := formstate.BrowserFingerprint(values)
	if fingerprint == item.AcceptedBrowserFingerprint {
		return true
	}
	return item.Omission != formstate.OmissionAccept && fingerprint == item.BrowserFingerprint
}

// heldAsShownParameter marks a switch or a slider of a new record or row. An
// empty one shows a value all the same, off or the slider's least, and holds
// that once the form is sent: its rules, callbacks and the save go by what the
// user saw. One of a stored record stays empty until the user changes it.
const heldAsShownParameter = "as_shown"

// holdShown gives the field at path the values it shows, if it has none.
func holdShown(state *formstate.State, path string, values []string) error {
	if held, ok := state.Get(path); ok && (held.Kind() == formstate.KindInvalid || !noValues(held.Values())) {
		return nil
	} else if ok {
		return state.SetPresent(path, values)
	}
	_, err := state.Initialize(path, formstate.PresentValues(values))
	return err
}

// trimParameter marks a text input, which holds what is typed without the
// spaces around it. A value the user leaves alone keeps its own.
const trimParameter = "trim"

func trimmedValues(values []string) []string {
	trimmed := make([]string, len(values))
	for index, value := range values {
		trimmed[index] = strings.TrimSpace(value)
	}
	return trimmed
}

// wholeNumberParameter marks a number input that holds whole numbers, which it
// holds as their digits however they are typed.
const wholeNumberParameter = "whole_number"

// typedNumber matches a decimal number as a browser's number box takes it. An
// exponent of three digits is past every integer a model can hold.
var typedNumber = regexp.MustCompile(`^[+-]?\d*\.?\d*(?:[eE][+-]?\d{1,2})?$`)

// wholeNumbers writes the whole numbers among values as their digits, as the
// browser reads them: "1e3" as "1000", "12.0" as "12". Any other value stays as
// it was typed, for the field's rules to refuse.
func wholeNumbers(values []string) []string {
	written := slices.Clone(values)
	for index, value := range values {
		if !typedNumber.MatchString(value) {
			continue
		}
		if number, ok := new(big.Rat).SetString(value); ok && number.IsInt() {
			written[index] = number.Num().String()
		}
	}
	return written
}

// severalFilesParameter marks an upload field that holds several files.
const severalFilesParameter = "several_files"

// heldValues returns what the draft keeps of a field's submitted values. An
// uploader the user emptied sends one empty value: a field for several files
// then holds none, not one without an ID.
func heldValues(item formstate.FieldContract, values []string) []string {
	if item.Parameters[severalFilesParameter] != "true" {
		return values
	}
	return nonEmptyBrowserValues(values)
}

func normalizeLineBreaks(values []string) []string {
	if values == nil {
		return nil
	}
	normalized := make([]string, len(values))
	for index, value := range values {
		value = strings.ReplaceAll(value, "\r\n", "\n")
		normalized[index] = strings.ReplaceAll(value, "\r", "\n")
	}
	return normalized
}

func normalizeSwitchSubmission(values []string) ([]string, error) {
	if len(values) == 0 {
		return []string{"false"}, nil
	}
	if len(values) == 1 {
		return values, nil
	}
	if len(values) != 2 {
		return nil, errors.New("switch submission contains too many values")
	}
	truthy := func(value string) bool {
		switch strings.ToLower(strings.TrimSpace(value)) {
		case "true", "1", "yes", "on":
			return true
		default:
			return false
		}
	}
	falsy := func(value string) bool {
		switch strings.ToLower(strings.TrimSpace(value)) {
		case "false", "0", "no", "off":
			return true
		default:
			return false
		}
	}
	if truthy(values[0]) && falsy(values[1]) {
		return []string{"true"}, nil
	}
	return nil, errors.New("switch submission has an invalid fallback")
}

func isFrameworkSubmissionControl(name string) bool {
	switch name {
	case "_iridium_confirmation", "_csrf", "csrf", "csrf_token", "_token", "_method", "submit", "submitter", "action", "intent":
		return true
	default:
		return false
	}
}

// duplicateCopies holds, for each row a duplicate command copies (by item
// ID), the paths of the values the copy takes: those a save takes from the
// draft for a row loaded from the record, a field the user may change or a
// read-only Dehydrated one. A hidden, disabled or other read-only field starts
// as in an added row, so a copy never gives a new row a value only someone
// else could set (a status, a discount).
type duplicateCopies map[string]map[string]struct{}

func (copies duplicateCopies) of(itemID string) func(string) bool {
	paths := copies[itemID]
	return func(path string) bool {
		_, ok := paths[path]
		return ok
	}
}

// copiedRowPaths returns the paths of the row at index whose values a
// duplicate of it copies (see duplicateCopies).
func copiedRowPaths(preflight *formLifecycle, result *field.FormResolutionResult, path string, index int) map[string]struct{} {
	prefix := path + "[" + strconv.Itoa(index) + "]."
	copied := make(map[string]struct{})
	for key, node := range preflight.FlatForm {
		if !strings.HasPrefix(key, prefix) {
			continue
		}
		concrete, exists := result.FieldsMap[key]
		if !exists || concrete == nil {
			continue
		}
		if effectiveFieldHidden(preflight, node, result) || effectiveFieldDisabled(preflight, node, result) ||
			(effectiveFieldReadOnly(preflight, node, result) && !concrete.IsDehydrated()) {
			continue
		}
		copied[key] = struct{}{}
	}
	return copied
}

// repeaterPaths returns the paths of the repeaters whose rows the commands
// change.
func (flm *formLifecycle) repeaterPaths(commands []formstate.StructuralCommand) []string {
	var paths []string
	for path, node := range flm.FlatForm {
		if node.isRepeater() && slices.ContainsFunc(commands, func(command formstate.StructuralCommand) bool {
			return command.Path == node.Name
		}) {
			paths = append(paths, path)
		}
	}
	return paths
}

// structuralPolicy is what a form allows now for the rows of the repeaters that
// a request's commands name.
type structuralPolicy struct {
	repeaters map[string]currentRepeater // by path
	copies    duplicateCopies
}

// currentRepeater is a repeater as the form resolves it now. A hidden or
// disabled one is locked.
type currentRepeater struct {
	field.IRepeaterStateLayout
	locked bool
}

func (repeater currentRepeater) allows(change formstate.StructuralCommandType) bool {
	switch change {
	case formstate.StructuralCommandAdd:
		return repeater.RepeaterStateCanAdd()
	case formstate.StructuralCommandRemove:
		return repeater.RepeaterStateCanRemove()
	case formstate.StructuralCommandDuplicate:
		return repeater.RepeaterStateCanDuplicate()
	case formstate.StructuralCommandReorder:
		return repeater.RepeaterStateCanReorder()
	default:
		return false
	}
}

// currentStructuralPolicy returns what the form allows now for the rows that
// commands change. A command without the shape of its type, or for something
// that isn't a repeater, fails the request: no page sends one.
func currentStructuralPolicy(preflight *formLifecycle, state *formstate.State, commands []formstate.StructuralCommand) (structuralPolicy, error) {
	policy := structuralPolicy{repeaters: make(map[string]currentRepeater), copies: make(duplicateCopies)}
	if preflight == nil || state == nil || len(commands) == 0 {
		return policy, nil
	}
	result := preflight.resolveOnly(preflight.repeaterPaths(commands)...)
	for _, command := range commands {
		var concrete field.IField
		if candidate, exists := result.FieldsMap[command.Path]; exists {
			concrete = candidate
		} else {
			for _, candidate := range result.FieldsMap {
				if repeater, ok := candidate.(field.IRepeaterStateLayout); ok && repeater.RepeaterStatePath() == command.Path {
					concrete = candidate
					break
				}
			}
		}
		repeater, ok := concrete.(field.IRepeaterStateLayout)
		node, nodeExists := preflight.FlatForm[command.Path]
		if !nodeExists {
			for path, candidate := range result.FieldsMap {
				if repeater, isRepeater := candidate.(field.IRepeaterStateLayout); isRepeater && repeater.RepeaterStatePath() == command.Path {
					node, nodeExists = preflight.FlatForm[path]
					break
				}
			}
		}
		if !ok || !nodeExists {
			return policy, formstate.NewFailure(formstate.FailureInvalid)
		}
		collection, exists := state.Collection(command.Path)
		if !exists || !structuralCommandWellFormed(command) {
			return policy, formstate.NewFailure(formstate.FailureInvalid)
		}
		if _, known := policy.repeaters[command.Path]; !known {
			policy.repeaters[command.Path] = currentRepeater{
				IRepeaterStateLayout: repeater,
				locked:               effectiveFieldHidden(preflight, node, result) || effectiveFieldDisabled(preflight, node, result),
			}
		}
		if command.Type == formstate.StructuralCommandDuplicate && policy.copies[command.ItemID] == nil {
			if index := slices.Index(collection.IDs(), command.ItemID); index >= 0 {
				policy.copies[command.ItemID] = copiedRowPaths(preflight, result, command.Path, index)
			}
		}
	}
	return policy, nil
}

// structuralCommandWellFormed reports whether a command has the shape of its
// type. Only a forged request sends one that does not.
func structuralCommandWellFormed(command formstate.StructuralCommand) bool {
	if command.NewItemID != "" {
		return false
	}
	switch command.Type {
	case formstate.StructuralCommandAdd:
		return command.ItemID == "" && len(command.Order) == 0
	case formstate.StructuralCommandRemove, formstate.StructuralCommandDuplicate:
		return command.ItemID != "" && len(command.Order) == 0
	case formstate.StructuralCommandReorder:
		return command.ItemID == ""
	default:
		return false
	}
}

// leftOutChange says why a change to a repeater's rows was left out: with the
// key of a message, and the limit on the number of rows when that's the
// reason. Without a key there is nothing to say.
type leftOutChange struct {
	repeater string // the repeater's label
	key      string
	limit    int
}

const (
	changeRefusedKey = "errors.form_state.change_refused"
	maxItemsKey      = "errors.form_state.max_items"
	minItemsKey      = "errors.form_state.min_items"
)

// whyLeftOut reports whether a command is to be left out, and why. rows are
// those the commands before it left. Both the page the command comes from and
// the form as it is now must allow it.
func (policy structuralPolicy) whyLeftOut(command formstate.StructuralCommand, page formstate.FieldContract, rows []string, minCount, maxCount int) (leftOutChange, bool) {
	why := leftOutChange{key: changeRefusedKey}
	locked := page.Omission != formstate.OmissionAccept
	allowed := parameterBool(page.Parameters, string(command.Type))
	if current, known := policy.repeaters[command.Path]; known {
		why.repeater = current.GetLabel()
		locked = locked || current.locked
		allowed = allowed && current.allows(command.Type)
		minCount = max(minCount, current.RepeaterStateMinCount())
		if limit := current.RepeaterStateMaxCount(); limit >= 0 && (maxCount < 0 || limit < maxCount) {
			maxCount = limit
		}
	}
	if locked {
		return why, true
	}
	switch command.Type {
	case formstate.StructuralCommandAdd, formstate.StructuralCommandDuplicate:
		if maxCount >= 0 && len(rows) >= maxCount {
			why.key, why.limit = maxItemsKey, maxCount
			return why, true
		}
		allowed = allowed && (command.ItemID == "" || containsItem(rows, command.ItemID))
	case formstate.StructuralCommandRemove:
		if !containsItem(rows, command.ItemID) {
			return leftOutChange{}, true // The row is gone, as asked.
		}
		if len(rows) <= minCount {
			why.key, why.limit = minItemsKey, minCount
			return why, true
		}
	case formstate.StructuralCommandReorder:
		allowed = allowed && sameItemSet(rows, command.Order)
	}
	return why, !allowed
}

// applyStructuralCommands changes the rows of a draft's repeaters, one command
// after the other. It returns the commands it applied, and why it left out the
// others: those that the page or the form as it is now doesn't allow (a row
// past the maximum, a repeater disabled meanwhile, a row that is gone).
func applyStructuralCommands(state *formstate.State, commands []formstate.StructuralCommand, policy structuralPolicy) (applied []formstate.StructuralCommand, leftOut []leftOutChange, err error) {
	if len(commands) == 0 {
		return nil, nil, nil
	}
	contract := state.SubmissionContract()
	byPath := make(map[string]formstate.FieldContract, len(contract.Fields))
	for _, item := range contract.Fields {
		if item.Codec == "repeater/v1" {
			byPath[item.Path] = item
		}
	}
	for _, command := range commands {
		item, ok := byPath[command.Path]
		if !ok || !structuralCommandWellFormed(command) {
			return nil, nil, formstate.NewFailure(formstate.FailureInvalid)
		}
		collection, exists := state.Collection(command.Path)
		if !exists {
			return nil, nil, formstate.NewFailure(formstate.FailureInvalid)
		}
		minCount, maxCount, ok := repeaterBounds(item.Parameters)
		if !ok {
			return nil, nil, formstate.NewFailure(formstate.FailureInvalid)
		}
		if why, left := policy.whyLeftOut(command, item, collection.IDs(), minCount, maxCount); left {
			leftOut = append(leftOut, why)
			continue
		}
		var err error
		switch command.Type {
		case formstate.StructuralCommandAdd:
			_, err = state.AddCollectionItem(command.Path)
		case formstate.StructuralCommandRemove:
			err = state.RemoveCollectionItem(command.Path, command.ItemID)
		case formstate.StructuralCommandDuplicate:
			_, err = state.DuplicateCollectionItemCopying(command.Path, command.ItemID, policy.copies.of(command.ItemID))
		case formstate.StructuralCommandReorder:
			err = state.ReorderCollection(command.Path, command.Order)
		}
		if err != nil {
			return nil, nil, formstate.NewFailure(formstate.FailureInvalid)
		}
		if err := state.Touch(command.Path); err != nil {
			return nil, nil, formstate.NewFailure(formstate.FailureInvalid)
		}
		applied = append(applied, command)
	}
	return applied, leftOut, nil
}

// tellLeftOut tells the user why changes to a repeater's rows were left out.
func tellLeftOut(ctx *ctxform.Erased, leftOut []leftOutChange) {
	told := make(map[leftOutChange]bool)
	for _, why := range leftOut {
		if why.key == "" || told[why] {
			continue
		}
		told[why] = true
		reason := i18n.T(ctx.Custom, why.key)
		if why.key != changeRefusedKey {
			reason = i18n.T(ctx.Custom, why.key, count.Arg(ctxbase.RequestContext(ctx.Custom), int64(why.limit)))
		}
		if why.repeater == "" {
			notification.New(reason).Warning().Send(ctx.Custom)
			continue
		}
		notification.New(why.repeater).Description(reason).Warning().Send(ctx.Custom)
	}
}

func repeaterBounds(parameters map[string]string) (int, int, bool) {
	minCount, err := strconv.Atoi(parameters["min"])
	if err != nil || minCount < 0 {
		return 0, 0, false
	}
	// A negative maximum (field.NoMaxCount) sets no limit; 0 allows no rows.
	maxCount, err := strconv.Atoi(parameters["max"])
	if err != nil || (maxCount >= 0 && maxCount < minCount) {
		return 0, 0, false
	}
	return minCount, maxCount, true
}

func parameterBool(parameters map[string]string, name string) bool {
	return parameters[name] == "true"
}

func containsItem(itemIDs []string, target string) bool {
	for _, itemID := range itemIDs {
		if itemID == target {
			return true
		}
	}
	return false
}

func sameItemSet(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	seen := make(map[string]struct{}, len(left))
	for _, itemID := range left {
		seen[itemID] = struct{}{}
	}
	for _, itemID := range right {
		if _, ok := seen[itemID]; !ok {
			return false
		}
	}
	return true
}

func statePathForControl(state *formstate.State, control string) (string, bool) {
	if state == nil {
		return control, control != ""
	}
	contract := state.SubmissionContract()
	for _, item := range contract.Fields {
		if item.Path == control || item.ControlName == control ||
			(item.Codec == "repeater/v1" && item.Parameters["trigger_path"] == control) {
			return item.Path, true
		}
	}
	return "", false
}

// structuralCommandMatchesTrigger reports whether a command changes the rows
// of the triggered repeater.
func structuralCommandMatchesTrigger(triggerPath string, commands []formstate.StructuralCommand) bool {
	if triggerPath == "" {
		return false
	}
	for _, command := range commands {
		if command.Path == triggerPath {
			switch command.Type {
			case formstate.StructuralCommandAdd,
				formstate.StructuralCommandRemove,
				formstate.StructuralCommandDuplicate,
				formstate.StructuralCommandReorder:
				return true
			}
		}
	}
	return false
}

func contractAcceptsPath(state *formstate.State, path string) bool {
	if state == nil || path == "" {
		return false
	}
	for _, item := range state.SubmissionContract().Fields {
		if item.Path == path {
			return item.Omission == formstate.OmissionAccept
		}
	}
	return false
}

func contractContainsPath(state *formstate.State, path string) bool {
	if state == nil || path == "" {
		return false
	}
	for _, item := range state.SubmissionContract().Fields {
		if item.Path == path {
			return true
		}
	}
	return false
}

// validateStateSchema checks that the form, as the request defines it now,
// still has the fields the draft was sealed for, each with the codec that
// wrote its state. The form's tree tells, so no field is resolved for it.
func (flm *formLifecycle) validateStateSchema() error {
	if operation := flm.State.Identity().Operation; operation != "" && flm.definition.OperationStr != operation {
		return formstate.NewFailure(formstate.FailureInvalid)
	}
	current, err := flm.declaredContract()
	if err != nil {
		return err
	}
	return validateStateSchemaCompatibilityWithDormant(flm.State.SubmissionContract(), current, flm.dormantStatePaths)
}

// declaredContract is the part of the state contract that does not depend on
// how the fields resolve: the paths that hold state, and the codec of each.
func (flm *formLifecycle) declaredContract() (formstate.SubmissionContract, error) {
	contract := formstate.SubmissionContract{
		SchemaVersion:            formstate.SubmissionContractVersion,
		ApplicationSchemaVersion: flm.stateSchemaVersion,
	}
	for path, node := range flm.FlatForm {
		if node.isRepeater() {
			// The repeater has a card for each row, and maybe more to reach
			// its minimum.
			if rows, exists := flm.State.Collection(node.Name); exists && rows.Len() != node.SubFields.Len() {
				return contract, formstate.NewFailure(formstate.FailureInvalid)
			}
			contract.Fields = append(contract.Fields, formstate.FieldContract{Path: node.Name, Codec: "repeater/v1", CodecVersion: "1"})
			continue
		}
		if node.ResolvableField.Node().IsLayout() {
			continue
		}
		codec, version, err := stateCodecName(node)
		if err != nil {
			return contract, err
		}
		contract.Fields = append(contract.Fields, formstate.FieldContract{Path: path, Codec: codec, CodecVersion: version})
	}
	return contract, nil
}

// stateCodecName returns the name and version of the codec that writes the
// state of the field at node.
func stateCodecName(node *FormNode) (name, version string, err error) {
	name, version = "string", "1"
	if descriptor, ok := node.ResolvableField.Typed().(field.IFieldStateDescriptor); ok {
		name, version = descriptor.StateCodecID(), descriptor.StateCodecVersion()
	}
	if name == "" || version == "" {
		return "", "", formstate.NewFailure(formstate.FailureConfiguration)
	}
	return name, version, nil
}

func validateStateSchemaCompatibility(previous, current formstate.SubmissionContract) error {
	return validateStateSchemaCompatibilityWithDormant(previous, current, nil)
}

func validateStateSchemaCompatibilityWithDormant(previous, current formstate.SubmissionContract, dormant map[string]struct{}) error {
	if previous.SchemaVersion != 0 && current.SchemaVersion != 0 && previous.SchemaVersion != current.SchemaVersion {
		return formstate.NewFailure(formstate.FailureInvalid)
	}
	previousApplicationVersion := previous.ApplicationSchemaVersion
	if previousApplicationVersion == 0 {
		previousApplicationVersion = 1
	}
	currentApplicationVersion := current.ApplicationSchemaVersion
	if currentApplicationVersion == 0 {
		currentApplicationVersion = 1
	}
	if previousApplicationVersion != currentApplicationVersion {
		return formstate.NewFailure(formstate.FailureInvalid)
	}
	currentByPath := make(map[string]formstate.FieldContract, len(current.Fields))
	for _, item := range current.Fields {
		currentByPath[item.Path] = item
	}
	for _, oldItem := range previous.Fields {
		newItem, exists := currentByPath[oldItem.Path]
		if !exists {
			// A dynamic field may disappear only when the current application
			// definition explicitly declares that absence temporary. A prior
			// retain flag alone cannot keep state alive across a removed or
			// revoked definition.
			_, isDormant := dormant[oldItem.Path]
			if isDormant && oldItem.Omission == formstate.OmissionAccept {
				continue
			}
			return formstate.NewFailure(formstate.FailureInvalid)
		}
		if oldItem.Codec != "" && newItem.Codec != "" && oldItem.Codec != newItem.Codec {
			return formstate.NewFailure(formstate.FailureInvalid)
		}
		if oldItem.CodecVersion != "" && newItem.CodecVersion != "" && oldItem.CodecVersion != newItem.CodecVersion {
			return formstate.NewFailure(formstate.FailureInvalid)
		}
	}
	return nil
}

// fileReferenceBelongsToField reports whether fileID is a stored file of the
// field at path, or an upload of owner's draft waiting there.
func fileReferenceBelongsToField(ctx context.Context, uploader *fields.FileUploadConcrete, fileID, path, owner string) bool {
	if uploader == nil || uploader.Driver == nil || fileID == "" || strings.TrimSpace(owner) == "" {
		return false
	}
	if fileReferenceInStorage(ctx, uploader, fileID, path) {
		return true
	}
	temporary, err := uploader.Driver.ListTempFiles(ctx, path, owner)
	if err != nil {
		return false
	}
	_, exists := temporary[fileID]
	return exists
}

// draftHoldsFileElsewhere reports whether a field of the draft other than the
// one at path holds fileID: the copy of a duplicated row does.
func draftHoldsFileElsewhere(state *formstate.State, path, fileID string) bool {
	for held, value := range state.View().Values() {
		if held != path && slices.Contains(value.Values(), fileID) {
			return true
		}
	}
	return false
}

// fileReferenceInStorage reports whether fileID is a stored file of the field
// at path.
func fileReferenceInStorage(ctx context.Context, uploader *fields.FileUploadConcrete, fileID, path string) bool {
	if uploader == nil || uploader.Driver == nil || fileID == "" {
		return false
	}
	stored, err := uploader.Driver.StatStorageFile(ctx, fileID, path)
	return err == nil && stored != nil
}

// recordReferencesFile reports whether any field of the request's record
// holds fileID. When the record cannot be read it answers true, so the
// file is kept.
func recordReferencesFile(ctx *ctxform.Erased, fileID string) bool {
	if ctx == nil {
		return true
	}
	record, err := ctx.Record()
	if err != nil || record == nil {
		return true
	}
	values, err := parseModelToValues(appLocation(ctx), record)
	if err != nil {
		return true
	}
	for _, held := range values {
		for _, value := range held {
			if value == fileID {
				return true
			}
		}
	}
	return false
}

func fileReferenceOwnedByRecord(ctx *ctxform.Erased, path, fileID string) bool {
	if ctx == nil || path == "" || fileID == "" {
		return false
	}
	record, err := ctx.Record()
	if err != nil || record == nil {
		return false
	}
	values, err := parseModelToValues(appLocation(ctx), record)
	if err != nil {
		return false
	}
	// Inside a repeater a stored file moves with its row (a reorder, a row
	// removed above it), so it belongs to the record at any row of the same
	// field.
	field := rowAgnosticPath(path)
	for heldPath, held := range values {
		if heldPath != path && rowAgnosticPath(heldPath) != field {
			continue
		}
		for _, value := range held {
			if value == fileID {
				return true
			}
		}
	}
	return false
}

var rowIndexPattern = regexp.MustCompile(`\[\d+\]`)

// rowAgnosticPath drops the row indexes from a field path
// ("Items[3].Doc" becomes "Items[].Doc").
func rowAgnosticPath(path string) string {
	return rowIndexPattern.ReplaceAllString(path, "[]")
}

// validateCurrentSubmissionPolicy checks the candidate against the current field
// definition before mutation hooks run. A field may become hidden as a result
// of another accepted edit, so absence is retained; a current disabled or
// read-only field, however, cannot consume a browser replacement.
//
// wasEditable reports whether the user could change a field until this
// request's own changes locked it, and is nil for a request that saves. Where
// it is true the draft keeps the change, as it keeps one an earlier request
// brought; a save still stores nothing from a locked field.
func validateCurrentSubmissionPolicy(lifecycle *formLifecycle, state *formstate.State, paths []string, wasEditable func(string) bool) error {
	if lifecycle == nil || state == nil || len(paths) == 0 {
		return nil
	}
	result := lifecycle.resolveOnly(paths...)
	for _, path := range paths {
		if !contractContainsPath(state, path) {
			return formstate.NewFailure(formstate.FailureInvalid)
		}
		concrete, exists := result.FieldsMap[path]
		if !exists || concrete == nil {
			continue
		}
		if fieldLocked(lifecycle, lifecycle.FlatForm[path], result) && (wasEditable == nil || !wasEditable(path)) {
			return formstate.NewFailure(formstate.FailureInvalid)
		}
	}
	return nil
}

// editable reports whether the user may change the field at path.
func (flm *formLifecycle) editable(path string) bool {
	result := flm.resolveOnly(path)
	return result.FieldsMap[path] != nil && !fieldLocked(flm, flm.FlatForm[path], result)
}

// fieldLocked reports whether the field, or a layout around it, is disabled
// or read-only.
func fieldLocked(lifecycle *formLifecycle, node *FormNode, result *field.FormResolutionResult) bool {
	return effectiveFieldDisabled(lifecycle, node, result) || effectiveFieldReadOnly(lifecycle, node, result)
}

// prepareCompleteSubmission is the single browser-to-draft boundary. It
// compares every submitted control with the authenticated previous-render
// fingerprint, preserves canonical state for unchanged controls, and only
// sends changed controls through their browser codec.
func prepareCompleteSubmission(definition *anyFormDefinition, ctx *ctxform.Erased, state *formstate.State, values url.Values, meta formstate.SubmissionMeta, wasEditable func(string) bool, diagnostics ...formStateDiagnostic) ([]string, error) {
	if definition == nil || ctx == nil || state == nil {
		return nil, formstate.NewFailure(formstate.FailureInvalid)
	}
	if !meta.IsEmpty() || meta.Version != 0 {
		if err := meta.Validate(erasedConfig(ctx).FormStateLimits); err != nil {
			return nil, formstate.NewFailure(formstate.FailureInvalid)
		}
	}
	changed, err := applyCompleteSubmission(erasedConfig(ctx).FormStateLimits, state, values, meta, diagnostics...)
	if err != nil {
		return nil, err
	}
	codecParameters := make(map[string]map[string]string)
	for _, item := range state.SubmissionContract().Fields {
		if len(item.Parameters) != 0 {
			codecParameters[item.Path] = item.Parameters
		}
	}
	lifecycle := newReadOnlyLifecycleManager(definition, ctx, options.NewIgnoreAllFieldValidation(), state)
	lifecycle.setCodecParameters(codecParameters)
	if err := validateCurrentSubmissionPolicy(lifecycle, state, changed, wasEditable); err != nil {
		return nil, err
	}
	if err := lifecycle.CanonicalizeBrowserState(changed); err != nil {
		return nil, err
	}
	return changed, nil
}

func effectiveFieldConcrete(lifecycle *formLifecycle, node *FormNode, result *field.FormResolutionResult, check func(field.IField) bool) bool {
	if lifecycle == nil || node == nil || result == nil {
		return false
	}
	for current := node; current != nil; current = current.ParentNode {
		if current.ResolvableField == nil {
			continue
		}
		concrete, exists := result.FieldsMap[current.FullPath]
		if exists && concrete != nil && check(concrete) {
			return true
		}
	}
	return false
}

func effectiveFieldHidden(lifecycle *formLifecycle, node *FormNode, result *field.FormResolutionResult) bool {
	return effectiveFieldConcrete(lifecycle, node, result, func(concrete field.IField) bool { return concrete.IsHidden() })
}

func effectiveFieldDisabled(lifecycle *formLifecycle, node *FormNode, result *field.FormResolutionResult) bool {
	return effectiveFieldConcrete(lifecycle, node, result, func(concrete field.IField) bool { return concrete.IsDisabled() })
}

func effectiveFieldReadOnly(lifecycle *formLifecycle, node *FormNode, result *field.FormResolutionResult) bool {
	return effectiveFieldConcrete(lifecycle, node, result, func(concrete field.IField) bool { return concrete.IsReadOnly() })
}

// checkedFields returns the fields a save checks: those the form shows. A save
// that is refused marks them as touched, so every request after it checks them
// too and an error stays until it is fixed. A field shown later, or in a row
// added later, starts untouched.
func checkedFields(lifecycle *formLifecycle, result *field.FormResolutionResult) collections.Set[string] {
	checked := collections.SetOf[string]()
	for path, concrete := range result.FieldsMap {
		if _, isLayout := concrete.(field.IFormLayout); isLayout || effectiveFieldHidden(lifecycle, lifecycle.FlatForm[path], result) {
			continue
		}
		checked.Add(path)
	}
	return checked
}

// SetStateContract stores only the metadata needed to validate the next
// complete browser submission. Layout-only nodes do not own a browser control and are not
// added as writable field contracts.
func (flm *formLifecycle) SetStateContract(result *field.FormResolutionResult) error {
	if flm == nil || flm.State == nil || result == nil {
		return errors.New("form state contract is unavailable")
	}
	contract, err := flm.buildStateContract(result)
	if err != nil {
		return err
	}
	previous := flm.State.SubmissionContract()
	allowed := make(map[string]struct{}, len(contract.Fields))
	for _, item := range contract.Fields {
		if contractRetainsState(item) {
			addDeclaredStatePath(allowed, item.Path)
		}
	}
	for _, item := range previous.Fields {
		if _, isDormant := flm.dormantStatePaths[item.Path]; isDormant {
			if contractRetainsState(item) {
				if _, stillDeclared := allowed[item.Path]; !stillDeclared {
					addDeclaredStatePath(allowed, item.Path)
				}
			}
		}
	}
	retained := make(map[string]formstate.Value)
	for path, value := range flm.State.View().Values() {
		if _, ok := allowed[path]; ok {
			retained[path] = value
		}
	}
	for _, item := range previous.Fields {
		if _, isDormant := flm.dormantStatePaths[item.Path]; !isDormant {
			continue
		}
		found := false
		for _, current := range contract.Fields {
			if current.Path == item.Path {
				found = true
				break
			}
		}
		if !found {
			if contractRetainsState(item) {
				item.Omission = formstate.OmissionRetain
				contract.Fields = append(contract.Fields, item)
			}
		}
	}
	sort.Slice(contract.Fields, func(left, right int) bool {
		return contract.Fields[left].Path < contract.Fields[right].Path
	})
	if err := flm.State.Replace(retained); err != nil {
		return err
	}
	if err := flm.State.SetSubmissionContract(contract); err != nil {
		return err
	}
	if !flm.State.Baseline().IsSet() {
		flm.State.SetBaselineFromCurrent(nil)
	}
	return nil
}

func (flm *formLifecycle) buildStateContract(result *field.FormResolutionResult) (formstate.SubmissionContract, error) {
	if flm == nil || flm.State == nil || result == nil {
		return formstate.SubmissionContract{}, errors.New("form state contract is unavailable")
	}
	if err := flm.setRepeaterStateMetadata(result); err != nil {
		return formstate.SubmissionContract{}, err
	}
	paths := make([]string, 0, len(flm.FlatForm))
	for path := range flm.FlatForm {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	creates := flm.createsRecord()
	contracts := make([]formstate.FieldContract, 0, len(paths))
	for _, path := range paths {
		node := flm.FlatForm[path]
		if node == nil || node.ResolvableField == nil {
			continue
		}
		concrete, ok := result.FieldsMap[path]
		if !ok || concrete == nil {
			continue
		}
		effectiveHidden := effectiveFieldHidden(flm, node, result)
		effectiveDisabled := effectiveFieldDisabled(flm, node, result)
		effectiveReadOnly := effectiveFieldReadOnly(flm, node, result)
		if repeater, isRepeater := concrete.(field.IRepeaterStateLayout); isRepeater {
			repeaterPath := repeater.RepeaterStatePath()
			omission := formstate.OmissionAccept
			if effectiveDisabled {
				omission = formstate.OmissionReject
			} else if effectiveHidden {
				omission = formstate.OmissionRetain
			}
			parameters := map[string]string{
				"min":       strconv.Itoa(repeater.RepeaterStateMinCount()),
				"max":       strconv.Itoa(repeater.RepeaterStateMaxCount()),
				"add":       strconv.FormatBool(repeater.RepeaterStateCanAdd()),
				"remove":    strconv.FormatBool(repeater.RepeaterStateCanRemove()),
				"duplicate": strconv.FormatBool(repeater.RepeaterStateCanDuplicate()),
				"reorder":   strconv.FormatBool(repeater.RepeaterStateCanReorder()),
			}
			// Seal the rendered tree address without making the layout an
			// ordinary control capable of replacing its collection value.
			if trigger := concrete.GetFormIdentifier(); trigger != repeaterPath {
				parameters["trigger_path"] = trigger
			}
			contracts = append(contracts, formstate.FieldContract{
				Path: repeaterPath, Omission: omission, Codec: "repeater/v1", CodecVersion: "1",
				BrowserFingerprint:         formstate.BrowserFingerprint(nil),
				AcceptedBrowserFingerprint: formstate.BrowserFingerprint(nil),
				Parameters:                 parameters,
			})
			continue
		}
		// Layouts own no browser control. Repeater cards in particular carry a
		// data-shaped form name (e.g. "Items[0]") that the browser never
		// submits; treating them as controls makes every structural request
		// fail the omission check. The card's leaf fields get their own
		// entries below.
		if _, isLayout := concrete.(field.IFormLayout); isLayout {
			continue
		}
		controlName := concrete.GetFormName()
		if controlName == "" {
			continue
		}
		omission := formstate.OmissionAccept
		switch {
		case effectiveDisabled || effectiveReadOnly:
			omission = formstate.OmissionReject
		case effectiveHidden:
			omission = formstate.OmissionRetain
		}
		codecName, codecVersion, err := stateCodecName(node)
		if err != nil {
			return formstate.SubmissionContract{}, err
		}
		parameters := map[string]string{}
		if fieldParameters, ok := node.ResolvableField.StateCodecParameters(func() any { return flm.createFieldLevelContext(node) }); ok {
			for key, value := range fieldParameters {
				parameters[key] = value
			}
		}
		switch typed := concrete.(type) {
		case *fields.SwitchConcrete:
			parameters["missing"] = "empty"
			parameters["switch"] = "true"
		case *fields.RadioConcrete:
			parameters["missing"] = "empty"
			parameters["multiple"] = strconv.FormatBool(typed.IsMultiple())
		case *fields.SelectConcrete:
			parameters["missing"] = "empty"
			parameters["multiple"] = strconv.FormatBool(typed.IsMultiple())
		case *fields.SelectNativeConcrete:
			parameters["missing"] = "empty"
			parameters["multiple"] = "false"
		case *fields.TimeConcrete:
			if timePickerIsRepeated(typed) {
				// The picker omits empty repeated values; a fully cleared
				// multiple/range field arrives as an omission and must be
				// treated as an explicit empty submission.
				parameters["missing"] = "empty"
				parameters["multiple"] = "true"
			} else {
				parameters["multiple"] = "false"
			}
		case *fields.FileUploadConcrete:
			parameters["missing"] = "retain"
			parameters["multiple"] = strconv.FormatBool(typed.MultipleBool)
			if typed.MultipleBool {
				parameters[severalFilesParameter] = "true"
			}
		case *fields.TextAreaConcrete:
			parameters[lineBreaksParameter] = "lf"
		case *fields.InputConcrete:
			if !typed.KeepsSpaces() {
				parameters[trimParameter] = "true"
			}
			if typed.TakesWholeNumbers() {
				parameters[wholeNumberParameter] = "true"
			}
		case *fields.ColorConcrete:
			// An empty colour's input has no name (a colour input always
			// holds a colour), so it sends nothing: an empty submission.
			parameters["missing"] = "empty"
		case *fields.CustomConcrete:
			// A custom component may send nothing under the field's name:
			// display-only markup, radios with nothing picked, an unchecked
			// checkbox. The stored value is kept unless the field asks for
			// such a submission to clear it.
			parameters["missing"] = "retain"
			if typed.ClearsWhenOmittedBool {
				parameters["missing"] = "empty"
			}
		}
		if omission == formstate.OmissionAccept && showsUnheldValue(concrete, flm.FormCtx.ModelType, path) &&
			(creates || flm.inAddedRow(path)) {
			parameters[heldAsShownParameter] = "true"
		}
		if answer := flm.uniqueAnswers[path]; answer != "" {
			parameters[uniqueParameter] = answer
		}
		retainsState := true
		if retention, ok := concrete.(field.IFieldStateRetention); ok {
			retainsState = retention.RetainsState()
		}
		var browserValues []string
		var browserErr error
		if !retainsState {
			parameters["retain"] = "false"
			concrete.SetValue(nil)
		}
		if effectiveHidden {
			// A hidden field has no current browser projection. Its canonical
			// value may remain retained, but its comparison metadata must not
			// encode the hidden value.
			browserValues = nil
		} else {
			browserValues, browserErr = flm.browserValuesForContract(path, node, concrete)
			if browserErr != nil {
				return formstate.SubmissionContract{}, browserErr
			}
		}
		contracts = append(contracts, formstate.FieldContract{
			Path:                       path,
			ControlName:                controlName,
			Omission:                   omission,
			Codec:                      codecName,
			CodecVersion:               codecVersion,
			BrowserFingerprint:         formstate.BrowserFingerprint(browserValues),
			AcceptedBrowserFingerprint: formstate.BrowserFingerprint(browserValues),
			Parameters:                 parameters,
		})
	}
	return formstate.SubmissionContract{
		SchemaVersion:            formstate.SubmissionContractVersion,
		ApplicationSchemaVersion: flm.stateSchemaVersion,
		Fields:                   contracts,
	}, nil
}

func contractRetainsState(item formstate.FieldContract) bool {
	return item.Parameters["retain"] != "false"
}

func pruneNonRetainedState(state *formstate.State, contract formstate.SubmissionContract) error {
	if state == nil {
		return errors.New("form state lifecycle is unavailable")
	}
	values := state.View().Values()
	for _, item := range contract.Fields {
		if !contractRetainsState(item) {
			delete(values, item.Path)
		}
	}
	return state.Replace(values)
}

// showsUnheldValue reports whether the field shows a value when it is empty: a
// slider, and a switch unless the model holds something other than a bool there,
// which can't hold "false".
func showsUnheldValue(concrete field.IField, model reflect.Type, path string) bool {
	switch concrete.(type) {
	case *fields.RangeConcrete:
		return true
	case *fields.SwitchConcrete:
		_, held := fieldutil.ModelFieldType(model, path)
		return !held || fieldutil.HoldsBool(model, path)
	}
	return false
}

func (flm *formLifecycle) browserValuesForContract(path string, node *FormNode, concrete field.IField) ([]string, error) {
	if flm == nil || flm.State == nil || node == nil || concrete == nil {
		return nil, errors.New("form browser contract is unavailable")
	}

	// The resolved concrete is the render projection. Using it here preserves
	// formatting and component defaults without copying those display values
	// into canonical state or the checkpoint.
	values := append([]string(nil), concrete.GetValue()...)
	switch typed := concrete.(type) {
	case *fields.SwitchConcrete:
		if browserTruthy(values) {
			return []string{"true"}, nil
		}
		return []string{"false"}, nil
	case *fields.RadioConcrete:
		return radioBrowserValues(typed, values), nil
	case *fields.SelectConcrete:
		if typed.IsMultiple() {
			return nonEmptyBrowserValues(values), nil
		}
		return firstBrowserValue(values), nil
	case *fields.SelectNativeConcrete:
		return nativeSelectBrowserValues(typed, values), nil
	case *fields.FileUploadConcrete:
		// The uploader sends one input per file.
		if files := nonEmptyBrowserValues(values); typed.MultipleBool && len(files) > 0 {
			return files, nil
		}
		return firstBrowserValue(values), nil
	case *fields.TextAreaConcrete:
		return normalizeLineBreaks(firstBrowserValue(values)), nil
	case *fields.RangeConcrete:
		if value := firstNonEmptyBrowserValue(values); value != "" {
			return []string{value}, nil
		}
		return []string{strconv.FormatFloat(typed.GetMin(), 'f', -1, 64)}, nil
	case *fields.ColorConcrete:
		if colour := bfield.BrowserColour(firstNonEmptyBrowserValue(values)); colour != "" {
			return []string{colour}, nil
		}
		return []string{}, nil
	case *fields.TimeConcrete:
		if timePickerIsRepeated(typed) {
			return nonEmptyBrowserValues(values), nil
		}
		return firstBrowserValue(values), nil
	default:
		return firstBrowserValue(values), nil
	}
}

func browserTruthy(values []string) bool {
	if len(values) == 0 {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(values[0])) {
	case "true", "1", "yes", "on":
		return true
	default:
		return false
	}
}

func firstBrowserValue(values []string) []string {
	if len(values) == 0 {
		return []string{""}
	}
	return []string{values[0]}
}

func firstNonEmptyBrowserValue(values []string) string {
	if len(values) == 0 {
		return ""
	}
	return values[0]
}

func nonEmptyBrowserValues(values []string) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		if value != "" {
			result = append(result, value)
		}
	}
	return result
}

func radioBrowserValues(radio *fields.RadioConcrete, values []string) []string {
	if radio == nil || radio.GetOptions() == nil {
		return nil
	}
	selected := make(map[string]struct{}, len(values))
	for _, value := range values {
		selected[value] = struct{}{}
	}
	result := make([]string, 0, len(values))
	for _, option := range radio.GetOptions().Items() {
		if _, ok := selected[option.Key]; ok {
			result = append(result, option.Key)
		}
	}
	return result
}

func nativeSelectBrowserValues(selectField *fields.SelectNativeConcrete, values []string) []string {
	if selectField == nil {
		return firstBrowserValue(values)
	}
	current := firstNonEmptyBrowserValue(values)
	// A selected disabled option is not submitted. A read-only select posts
	// its key from a hidden input, and one that is no longer an option has
	// an enabled option of its own.
	if !selectField.IsReadOnly() && selectField.HasOption(current) && selectField.IsOptionDisabled(current) {
		return nil
	}
	return []string{current}
}

func timePickerIsRepeated(timeField *fields.TimeConcrete) bool {
	if timeField == nil {
		return false
	}
	configMap := timeField.GetCustomConfig()
	mode, _ := configMap["mode"].(string)
	return mode == "multiple" || mode == "range"
}

func (flm *formLifecycle) setRepeaterStateMetadata(result *field.FormResolutionResult) error {
	for _, concrete := range result.FieldsMap {
		repeater, ok := concrete.(field.IRepeaterStateLayout)
		if !ok {
			continue
		}
		path := strings.TrimSpace(repeater.RepeaterStatePath())
		if path == "" {
			return formstate.NewFailure(formstate.FailureInvalid)
		}
		itemIDs, exists := flm.State.Collection(path)
		if exists {
			if itemIDs.Len() != len(repeater.GetFields()) {
				return formstate.NewFailure(formstate.FailureInvalid)
			}
			repeater.SetRepeaterStateItemIDs(itemIDs.IDs())
			continue
		}
		// Rows loaded from the record remember which stored row they are, so
		// a save can keep the row fields the repeater does not show.
		var stored reflect.Value
		hasStored := false
		if record, err := flm.FormCtx.Record(); err == nil && record != nil {
			stored, hasStored = fieldutil.ModelCollection(record, path)
		}
		ids := make([]string, 0, len(repeater.GetFields()))
		for range repeater.GetFields() {
			itemID, err := formstate.NewItemID()
			if err != nil {
				return formstate.NewFailure(formstate.FailureConfiguration)
			}
			ids = append(ids, itemID)
		}
		if _, err := flm.State.InitializeCollection(path, ids); err != nil {
			return formstate.NewFailure(formstate.FailureInvalid)
		}
		for index, itemID := range ids {
			if !hasStored || index >= stored.Len() {
				break
			}
			origin := formstate.RecordOrigin{Index: index, KeyFingerprint: rowKeyFingerprint(flm.rowKeySecret(), stored.Index(index))}
			if err := flm.State.SetItemOrigin(itemID, origin); err != nil {
				return formstate.NewFailure(formstate.FailureConfiguration)
			}
		}
		repeater.SetRepeaterStateItemIDs(ids)
	}
	// The first render gives rows their item IDs only now.
	flm.lockStoredKeys(result)
	return nil
}

func addStateToken(concrete *FormConcrete, token string, state *formstate.State) *FormConcrete {
	if concrete == nil {
		return nil
	}
	concrete.StateTokenStr = token
	if state != nil {
		concrete.StateRevision = state.Metadata().Revision
		identity := state.Identity()
		concrete.StateDraftIDStr = identity.DraftID
		concrete.StateDirtyBool = state.IsDirty()
		concrete.StateCreatesBool = identity.Operation == enum.FormOperationCreate.String() && identity.RecordID == ""
	}
	return concrete
}

// describePendingUploads gives the upload fields about to render the details
// of the files that only the draft holds, so a box the browser builds anew
// (its field was hidden, its row duplicated) lists them.
func describePendingUploads(ctx *ctxform.Erased, lifecycle *formLifecycle, result *field.FormResolutionResult) error {
	for _, resolved := range result.FieldsMap {
		uploader, ok := resolved.(*fields.FileUploadConcrete)
		if !ok || uploader == nil || uploader.Driver == nil {
			continue
		}
		uploader.PendingFiles = nil
		var unstored []string
		for _, id := range uploader.GetValue() {
			if _, stored := uploader.InitialFiles[id]; id != "" && !stored {
				unstored = append(unstored, id)
			}
		}
		if len(unstored) == 0 {
			continue
		}
		waiting, err := uploader.Driver.ListTempFiles(requestContext(ctx.Base), uploader.PathStr, lifecycle.State.Identity().DraftID)
		if err != nil {
			return err
		}
		uploader.PendingFiles = make(map[string]*files.FileReadData, len(unstored))
		for _, id := range unstored {
			if file, ok := waiting[id]; ok {
				uploader.PendingFiles[id] = file
			}
		}
	}
	return nil
}

func attachFormState(ctx *ctxform.Erased, v *formHandle, lifecycle *formLifecycle, result *field.FormResolutionResult, feid string, concrete *FormConcrete, preserveContract bool, acknowledgedValues url.Values) (*FormConcrete, error) {
	if lifecycle == nil || result == nil {
		return nil, errors.New("form state lifecycle is unavailable")
	}
	// Hooks are allowed to derive state after result was resolved, and one that
	// then reads the model (FormModel) has had the form resolved again. Ensure
	// the final HTML and the sealed contract describe the draft as it is now. A
	// response that keeps the form as it is renders no fields, and keeps the
	// contract.
	if !preserveContract && (lifecycle.State.Generation() != lifecycle.resolvedGeneration || result != lifecycle.currentResults) {
		touched := result.TouchedFields
		result = lifecycle.resolveForm()
		result.TouchedFields = touched
		if concrete != nil {
			for _, resolved := range result.Fields {
				fieldutil.ConstrainColumnSpans(concrete.GridColumnsMap, resolved)
			}
			concrete.FieldsArr = result.Fields
		}
		if !result.AllValidationPassed {
			markValidationResponse(ctx)
		}
	}
	if erasedConfig(ctx).AppEncryptionKey == "" {
		return nil, formstate.NewFailure(formstate.FailureConfiguration)
	}
	formID, routeFamily := stateFormIdentity(v)
	token, err := finalizeFormState(ctx, lifecycle, result, formID, routeFamily, feid, preserveContract, acknowledgedValues)
	if err != nil {
		return nil, err
	}
	if !preserveContract {
		concrete.TouchedFields = lifecycle.State.TouchedPaths()
		if err := describePendingUploads(ctx, lifecycle, result); err != nil {
			return nil, err
		}
	}
	return addStateToken(concrete, token, lifecycle.State), nil
}

// requestScope is what the form's record depends on in the request besides
// its own ID: the values of the form route's parameters, such as the parent
// records' IDs on a nested page. A checkpoint binds it as its tenant, so a
// draft sealed under /campuses/1/rooms/5 never opens under
// /campuses/2/rooms/5, another record with the same ID.
func requestScope(r *http.Request, routeFamily string) string {
	if r == nil {
		return ""
	}
	scope := url.Values{}
	for _, name := range routes.ParameterNames(routeFamily) {
		if value := r.PathValue(name); value != "" {
			scope.Set(name, value)
		}
	}
	return scope.Encode()
}

func stateFormIdentity(v *formHandle) (string, string) {
	if v == nil {
		return "", ""
	}
	formID := strings.TrimSpace(v.FormRoute)
	if formID == "" {
		formID = strings.TrimSpace(v.Slug)
	}
	return formID, formID
}
