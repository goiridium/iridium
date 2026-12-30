package form

import (
	"errors"
	"fmt"
	"maps"
	"mime/multipart"
	"net/url"
	"reflect"
	"strconv"
	"strings"

	goform "github.com/go-playground/form"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/callbackerr"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxrules"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/fieldutil"
	"github.com/goiridium/iridium/core/files"
	"github.com/goiridium/iridium/core/form/options"
	"github.com/goiridium/iridium/core/formstate"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/rules"
	"github.com/goiridium/iridium/i18n"
)

// MAX_SET_CHAIN_DEPTH is the maximum number of AfterStateUpdated callbacks that can be chained together.
// This is a safety mechanism.
const MAX_SET_CHAIN_DEPTH = 20

// MAX_GET_CHAIN_DEPTH is the maximum number of fields a chain of callbacks can
// be resolving at once while reading each other's values. A field already being
// resolved answers with its current value, so only a long chain of different
// fields reaches it.
const MAX_GET_CHAIN_DEPTH = 64

// FormLifecycleHooks defines all form-level lifecycle hooks. These hooks run sequentially and failures short-circuit the lifecycle.
// For example, your form's Action hook will never run if validation failed or any prior hooks returned errors.
// Not all hooks run on each request. A `save` or `action` request will run them all, but a `Live` request skips all action hooks
// instead just running the Fill & Validation hooks.
type FormLifecycleHooks[T core.Model] struct {
	FillModel func(ctx *ctxform.FormSubmit[T]) (*T, error)
	// FillState is the explicit draft-initialization hook. It runs once on the
	// initial render after the record/default source is attached and mutates
	// state through FormSubmit's state API.
	FillState func(ctx *ctxform.FormSubmit[T]) error

	// Validation Hooks //
	// MutateStateBeforeValidation runs
	// before submit validation and receives no mutable request map.
	MutateStateBeforeValidation func(ctx *ctxform.FormSubmit[T]) error

	// Fill Hooks //
	// MutateStateBeforeFill runs after the
	// initial draft source has been attached and before field resolution.
	MutateStateBeforeFill func(ctx *ctxform.FormSubmit[T]) error
	// AfterFill is a hook that allows users to take an action after all form fields have had their values inserted
	AfterFill func(ctx *ctxform.FormSubmit[T]) error

	// Action Hooks //
	// BeforeAction is a hook that runs before running the form's Action callback.
	BeforeAction func(ctx *ctxform.FormSubmit[T]) error
	// Action is the core action of the form after fields have been filled and validation has passed.
	// FormModel returns the effective form state, while Save persists it through the configured driver.
	Action func(ctx *ctxform.FormSubmit[T]) error
	// AfterAction is a simple hook that runs after the form's Action has completed successfully.
	AfterAction func(ctx *ctxform.FormSubmit[T]) error
}

func NewFormLifecycleHooks[T core.Model]() *FormLifecycleHooks[T] {
	xs := &FormLifecycleHooks[T]{
		Action: func(ctx *ctxform.FormSubmit[T]) error {
			_, err := ctx.Save()
			return err
		},
	}
	return xs
}

// formLifecycle orchestrates the entire form lifecycle. It handles every
// model type the same way, so Go compiles and links it once: fields reach it
// as *field.AnyFormField, and the request's FormSubmit as a ctxform.Erased.
type formLifecycle struct {
	Form                        *FormRoot
	FlatForm                    map[string]*FormNode
	FormHooks                   *formHooks
	State                       *formstate.State
	ValidationOptions           *options.FieldValidation
	FormCtx                     *ctxform.Erased
	SuccessNotification         *notification.Notification
	SuccessNotificationDisabled bool
	// activeSets tracks the stack of fields currently being "Set" in a single AfterStateUpdated chain.
	// This is to prevent stack overflows from circular dependencies.
	activeSets collections.Set[string]
	// activeValidations tracks fields currently being resolved with validation.
	// Validating ctx.Get calls can point back to the same field, and should not
	// recursively validate that field forever.
	activeValidations collections.Set[string]
	// activeResolutions tracks fields currently being resolved for a callback's
	// ctx.Get or ctx.GetRaw. A field read from one of its own callbacks (or
	// from a field it reads) answers with its current value instead of being
	// resolved again, which would run the same callback forever.
	activeResolutions collections.Set[string]
	// recordKeyFields remembers whether the record's key comes from each of
	// the model fields asked about (lockRecordKey).
	recordKeyFields map[string]bool

	// touchedFields tracks fields the user changed during the live request. Programmatic Set calls do not
	// mark their targets as touched because they should retain the user's existing validation state.
	touchedFields collections.Set[string]
	// fieldFailures accumulates messages recorded via ctx.Fail(msg), keyed by
	// field path. Stored here (not on the per-callback Field context, which is
	// rebuilt fresh for every callback) so a Fail from any field callback
	// reaches that field's validation result. Drained by RunFieldValidation via
	// the field context's PendingFailures.
	fieldFailures map[string][]string
	// validateLockedFields is enabled while resolving a targeted field for
	// consumption through Get/ResolveTarget. Full-form renders keep locked
	// fields quiet so users are not shown errors on fields they cannot edit.
	validateLockedFields bool
	// halted / haltErr capture a ctx.Halt(msg) call. Every lifecycle stage
	// checks checkHalt() after running user callbacks and short-circuits.
	halted  bool
	haltErr error
	// submitting is set while a submit runs, so a Halt's toast can say the
	// action failed; a live update, load or upload runs no action.
	submitting bool
	// actionRunning is set while the form's Action runs; see runAction.
	actionRunning bool

	preparedResults    *field.FormResolutionResult
	preparedTouched    collections.Set[string]
	currentResults     *field.FormResolutionResult
	resolvedGeneration uint64
	// modelMissed is set when a callback asked for the form's model before the
	// form had resolved, which a second resolution can give it.
	modelMissed        bool
	stateFilledPaths   map[string]struct{}
	resolutionReadOnly bool
	stateCanonical     bool
	stateSchemaVersion uint16
	dormantStatePaths  map[string]struct{}
	codecParameters    map[string]map[string]string
	// uniqueAnswers holds, by path, what a Unique field's last value was
	// answered (see takenByAnother). Nil until a rule asks.
	uniqueAnswers      map[string]string
	definition         *anyFormDefinition
	definitionResolver func() *anyFormDefinition
	// actionPreparation validates and stages resources after BeforeAction has
	// finished, but before the user action can persist the model.
	actionPreparation     func() (func(), error)
	actionPreparationUndo func()
	// actionPreparationCommit finishes the staged changes once the action
	// has completed.
	actionPreparationCommit func()
	// staysAfterAction, when set, reports whether the response to a completed
	// action renders the form again. When it doesn't, nothing reads the fields
	// as the action left them, so they aren't resolved for it.
	staysAfterAction func() bool
}

// markStateCanonical records that the resolver has already converted the
// accepted browser proposal or model snapshot into the canonical draft form.
// Direct lifecycle callers start with an unmarked state so the lifecycle can
// still apply the appropriate model/browser boundary before running hooks.
func (flm *formLifecycle) markStateCanonical() {
	flm.stateCanonical = true
}

func (flm *formLifecycle) setActionPreparation(fn func() (func(), error)) {
	flm.actionPreparation = fn
}

func (flm *formLifecycle) setDefinitionResolver(fn func() *anyFormDefinition) {
	flm.definitionResolver = fn
}

func (flm *formLifecycle) setCodecParameters(parameters map[string]map[string]string) {
	flm.codecParameters = make(map[string]map[string]string, len(parameters))
	for path, values := range parameters {
		copyValues := make(map[string]string, len(values))
		for key, value := range values {
			copyValues[key] = value
		}
		flm.codecParameters[path] = copyValues
	}
}

func (flm *formLifecycle) refreshDefinition() {
	if flm == nil || flm.definitionResolver == nil {
		return
	}
	definition := flm.definitionResolver()
	if definition == nil {
		return
	}
	var root *FormRoot
	flm.FormCtx.WithStateReadOnly(func() {
		root = newFormTree(definition.FieldsArr, flm.FormCtx.Typed)
	})
	flm.Form = root
	flm.FlatForm = root.FlattenNodes()
	flm.FormHooks = definition.FormHooksArr
	flm.SuccessNotification = definition.SuccessNotificationObj
	flm.SuccessNotificationDisabled = definition.SuccessNotificationDisabled
	flm.definition = definition
	flm.stateSchemaVersion = definition.StateSchemaVersion
	if flm.stateSchemaVersion == 0 {
		flm.stateSchemaVersion = 1
	}
	flm.dormantStatePaths = make(map[string]struct{}, len(definition.DormantStatePaths))
	for _, path := range definition.DormantStatePaths {
		if path != "" {
			flm.dormantStatePaths[path] = struct{}{}
		}
	}
}

// commitActionPreparation keeps the staged changes of a completed action and
// finishes them.
func (flm *formLifecycle) commitActionPreparation() {
	commit := flm.actionPreparationCommit
	flm.actionPreparationCommit = nil
	flm.actionPreparationUndo = nil
	if commit != nil {
		commit()
	}
}

func (flm *formLifecycle) undoActionPreparation() {
	flm.actionPreparationCommit = nil
	if flm.actionPreparationUndo == nil {
		return
	}
	undo := flm.actionPreparationUndo
	flm.actionPreparationUndo = nil
	if flm.FormCtx.StateCleanRequested() {
		return
	}
	undo()
}

func (flm *formLifecycle) prepareModelState() error {
	if flm.stateCanonical {
		return nil
	}
	if err := flm.CanonicalizeModelState(); err != nil {
		return err
	}
	flm.stateCanonical = true
	return nil
}

func (flm *formLifecycle) prepareBrowserState() error {
	if flm.stateCanonical {
		return nil
	}
	paths := make([]string, 0, len(flm.FlatForm))
	for path := range flm.FlatForm {
		paths = append(paths, path)
	}
	if err := flm.CanonicalizeBrowserState(paths); err != nil {
		return err
	}
	flm.stateCanonical = true
	return nil
}

// prepareSubmission makes the submitted draft canonical, and gives the form's
// callbacks its values as the fields show them. The definition was resolved
// before that: it is resolved again only when the callbacks now read other
// values, such as a date field's, which shows a date as its picker writes it.
func (flm *formLifecycle) prepareSubmission() error {
	read, held := flm.FormCtx.FormValues(), flm.State.View().Values()
	if err := flm.prepareBrowserState(); err != nil {
		return err
	}
	if err := flm.syncDisplayValues(); err != nil {
		return err
	}
	if maps.EqualFunc(read, flm.FormCtx.FormValues(), slicesEqual) && maps.EqualFunc(held, flm.State.View().Values(), sameStateValue) {
		return nil
	}
	flm.refreshDefinition()
	return flm.syncDisplayValues()
}

// FormLifecycleManager runs a form's lifecycle for one request.
type FormLifecycleManager[T core.Model] struct {
	*formLifecycle
	// FormCtx is the request's context, the one the form's callbacks receive.
	FormCtx *ctxform.FormSubmit[T]
}

func NewFormLifecycleManager[T core.Model](
	definition *FormDefinitionConcrete[T],
	formSubmitContext *ctxform.FormSubmit[T],
	validationOptions *options.FieldValidation,
	restoredState ...*formstate.State,
) *FormLifecycleManager[T] {
	lifecycle := newFormLifecycle(eraseDefinition(definition), ctxform.Erase(formSubmitContext), validationOptions, restoredState...)
	return &FormLifecycleManager[T]{formLifecycle: lifecycle, FormCtx: lifecycle.FormCtx.Typed.(*ctxform.FormSubmit[T])}
}

func newFormLifecycle(
	definition *anyFormDefinition,
	formSubmitContext *ctxform.Erased,
	validationOptions *options.FieldValidation,
	restoredState ...*formstate.State,
) *formLifecycle {
	state := formstate.NewWithIdentity(formstate.Identity{Operation: *formSubmitContext.Operation, RecordID: *formSubmitContext.TargetID})
	if len(restoredState) > 0 && restoredState[0] != nil {
		state = restoredState[0]
	}
	if formSubmitContext.StatePointer() != nil &&
		formSubmitContext.StatePointer() != state &&
		formSubmitContext.StateAttachmentLocked() {
		// A context already owned by another manager cannot be rebound. Use an
		// isolated wrapper for this manager instead of creating two authorities
		// over the same request context.
		formSubmitContext = formSubmitContext.CloneForState(state)
	}
	formSubmitContext.SetState(state)
	var f *FormRoot
	formSubmitContext.WithStateReadOnly(func() {
		f = newFormTree(definition.FieldsArr, formSubmitContext.Typed)
	})

	// Perform component level value mutations. Used often with the file-uploader to convert a UUID to a path
	// for convienent access by the user

	flm := &formLifecycle{
		Form:                        f,
		FlatForm:                    f.FlattenNodes(),
		FormHooks:                   definition.FormHooksArr,
		FormCtx:                     formSubmitContext,
		ValidationOptions:           validationOptions,
		SuccessNotification:         definition.SuccessNotificationObj,
		SuccessNotificationDisabled: definition.SuccessNotificationDisabled,
		activeSets:                  collections.SetOf[string](),
		activeValidations:           collections.SetOf[string](),
		activeResolutions:           collections.SetOf[string](),
		touchedFields:               collections.SetOf[string](),
		fieldFailures:               map[string][]string{},
		State:                       state,
		stateFilledPaths:            map[string]struct{}{},
		stateSchemaVersion:          definition.StateSchemaVersion,
		dormantStatePaths:           make(map[string]struct{}, len(definition.DormantStatePaths)),
		definition:                  definition,
	}
	if flm.stateSchemaVersion == 0 {
		flm.stateSchemaVersion = 1
	}
	for _, path := range definition.DormantStatePaths {
		if path != "" {
			flm.dormantStatePaths[path] = struct{}{}
		}
	}
	formSubmitContext.SetState(flm.State)
	formSubmitContext.LockStateAttachment()
	formSubmitContext.SetStateMutationHandler(func(path string) (url.Values, error) {
		if path != "" {
			if err := flm.CanonicalizeBrowserState([]string{path}); err != nil {
				return nil, err
			}
		}
		if err := flm.syncDisplayValues(); err != nil {
			return nil, err
		}
		return flm.FormCtx.FormValues(), nil
	})

	// Wire Halt onto the form context so form-level hooks can abort the
	// lifecycle. Field contexts copy this FormSubmit (including the closure) in
	// createFieldLevelContext, so Halt works from field callbacks too — the
	// closure always targets this same manager.
	*formSubmitContext.HaltFn = flm.halt
	if definition.FormHooksArr.FillModel != nil {
		formSubmitContext.SetRecordResolver(func() (any, error) {
			return definition.FormHooksArr.FillModel(formSubmitContext.Typed)
		})
	}
	formSubmitContext.SetFormModelResolver(flm.currentFormModel)
	formSubmitContext.SetSavedStateReconciler(flm.reconcileSavedModel)

	return flm
}

func newReadOnlyLifecycleManager(
	definition *anyFormDefinition,
	formSubmitContext *ctxform.Erased,
	validationOptions *options.FieldValidation,
	state *formstate.State,
) *formLifecycle {
	return newFormLifecycle(
		definition,
		formSubmitContext.CloneForState(state),
		validationOptions,
		state,
	)
}

func (flm *formLifecycle) stateValues(path string) []string {
	if flm.State != nil {
		if value, ok := flm.State.Get(path); ok {
			switch value.Kind() {
			case formstate.KindPresent:
				return value.Values()
			case formstate.KindInvalid:
				return value.Raw()
			case formstate.KindNull:
				return []string{""}
			}
		}
	}
	return nil
}

func (flm *formLifecycle) displayStateValues(node *FormNode) []string {
	if node == nil || node.ResolvableField == nil || flm.FormCtx == nil {
		return nil
	}
	values := flm.FormCtx.FormValues()
	path := node.ResolvableField.Node().DataPath()
	if path == "" {
		path = node.FullPath
	}
	if current, ok := lookupFormValue(values, path); ok {
		return current
	}
	return flm.stateValues(node.FullPath)
}

func lookupFormValue(values url.Values, path string) ([]string, bool) {
	if values == nil {
		return nil, false
	}
	items, ok := values[path]
	if !ok {
		return nil, false
	}
	return append([]string(nil), items...), true
}

// CanonicalizeModelState converts trusted model values before they become the
// draft. The canonical representation is what the checkpoint and baseline
// retain; display formatting is applied only to the render projection.
func (flm *formLifecycle) CanonicalizeModelState() error {
	record, err := flm.FormCtx.Record()
	if err != nil {
		return err
	}
	for path, node := range flm.FlatForm {
		codec, ok := stateCodecOf(node.ResolvableField)
		if !ok {
			continue
		}
		value, exists := flm.State.Get(path)
		if !exists || !value.IsPresent() {
			continue
		}
		canonical, err := flm.stateFromModel(node, codec, record, value.Values())
		if err != nil {
			return err
		}
		if err := flm.State.SetPresent(path, canonical); err != nil {
			return err
		}
	}
	return nil
}

// stateFromModel converts values, the form values of the field at node as
// read from model, into the field's canonical state.
func (flm *formLifecycle) stateFromModel(node *FormNode, codec *field.AnyStateCodec, model any, values []string) ([]string, error) {
	if isTimeField(node.ResolvableField) {
		values = exactTimes(appLocation(flm.FormCtx), model, node.FullPath, values)
	}
	return codec.StateFromModel(values, flm.createFieldLevelContext(node))
}

// CanonicalizeBrowserState converts only the paths proposed by the browser.
// Invalid input remains visible as KindInvalid instead of being silently
// treated as a valid raw string.
func (flm *formLifecycle) CanonicalizeBrowserState(paths []string) error {
	seen := make(map[string]struct{}, len(paths))
	for _, path := range paths {
		if path == "" {
			continue
		}
		if _, exists := seen[path]; exists {
			continue
		}
		seen[path] = struct{}{}
		node, exists := flm.FlatForm[path]
		if !exists || node == nil {
			continue
		}
		codec, ok := stateCodecOf(node.ResolvableField)
		if !ok {
			continue
		}
		value, exists := flm.State.Get(path)
		if !exists || !value.IsPresent() {
			continue
		}
		browser := value.Values()
		canonical, err := codec.StateFromBrowser(browser, flm.createFieldLevelContext(node))
		if err != nil {
			if invalidErr := flm.State.SetInvalid(path, browser, err); invalidErr != nil {
				return invalidErr
			}
			continue
		}
		if err := flm.State.SetPresent(path, canonical); err != nil {
			return err
		}
	}
	return nil
}

func (flm *formLifecycle) syncDisplayValues() error {
	values := make(url.Values)
	for path, value := range flm.State.View().Values() {
		switch value.Kind() {
		case formstate.KindPresent:
			values[path] = value.Values()
		case formstate.KindNull:
			values[path] = []string{""}
		case formstate.KindInvalid:
			values[path] = value.Raw()
		}
	}
	for path, node := range flm.FlatForm {
		value, exists := flm.State.Get(path)
		if !exists || !value.IsPresent() {
			continue
		}
		codec, ok := stateCodecOf(node.ResolvableField)
		if !ok {
			continue
		}
		display, err := codec.StateForDisplay(value.Values(), flm.createFieldLevelContext(node))
		if err != nil {
			return fmt.Errorf("display state for %s (%q): %w", path, value.Values(), err)
		}
		values[path] = display
	}
	flm.FormCtx.SetFormValuesOverride(values)
	return nil
}

func sameStateValue(left, right formstate.Value) bool {
	if left.Kind() != right.Kind() || left.ErrorMessage() != right.ErrorMessage() {
		return false
	}
	switch left.Kind() {
	case formstate.KindPresent:
		return slicesEqual(left.Values(), right.Values())
	case formstate.KindInvalid:
		return slicesEqual(left.Raw(), right.Raw())
	default:
		return true
	}
}

func slicesEqual(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}

func (flm *formLifecycle) setFieldState(path string, values []string) error {
	if _, exists := flm.State.Get(path); !exists && len(values) == 0 {
		return nil
	}
	return flm.State.SetPresent(path, values)
}

// setBrowserFieldState accepts the representation produced by a field hook or
// the typed Set API, then immediately moves it back to canonical state.
func (flm *formLifecycle) setBrowserFieldState(path string, values []string) error {
	if slicesEqual(flm.stateValues(path), values) {
		return nil
	}
	if err := flm.State.SetPresent(path, values); err != nil {
		return err
	}
	return flm.CanonicalizeBrowserState([]string{path})
}

// RetainDeclaredState removes model properties that are not represented by
// this form's field graph before any browser checkpoint is issued. Record data
// is trusted server input, but it is still outside this form's retention
// policy unless a declared field owns the path.
func (flm *formLifecycle) RetainDeclaredState() error {
	if flm == nil || flm.State == nil {
		return errors.New("form state is unavailable")
	}
	declared := make(map[string]struct{}, len(flm.FlatForm))
	for path, node := range flm.FlatForm {
		addDeclaredStatePath(declared, path)
		if node != nil && node.ResolvableField != nil {
			if dataPath := node.ResolvableField.Node().DataPath(); dataPath != "" {
				addDeclaredStatePath(declared, dataPath)
			}
		}
	}
	retained := make(map[string]formstate.Value)
	for path, value := range flm.State.View().Values() {
		if _, ok := declared[path]; ok {
			retained[path] = value
		}
	}
	return flm.State.Replace(retained)
}

func addDeclaredStatePath(declared map[string]struct{}, path string) {
	if path == "" {
		return
	}
	declared[path] = struct{}{}

	// ParseTypeToValues encodes plain slices and arrays under their base key,
	// while the form fields address individual entries as name[index]. Keep
	// that model-shaped key inside the declared retention boundary.
	start := strings.LastIndex(path, "[")
	if start == -1 || !strings.HasSuffix(path, "]") {
		return
	}
	if _, err := strconv.Atoi(path[start+1 : len(path)-1]); err == nil {
		declared[path[:start]] = struct{}{}
	}
}

// currentFormModel returns the model the draft holds, and pointers to its
// fields whose zero value the form shows: a switch that is off, a 0 that was
// typed. A field left empty isn't one of them.
func (flm *formLifecycle) currentFormModel() (model any, zeros []any, err error) {
	if flm.currentResults == nil {
		flm.modelMissed = true
		return nil, nil, errors.New("form model is unavailable before the form has been resolved")
	}
	if flm.State == nil || flm.resolvedGeneration != flm.State.Generation() {
		// A state write from a lifecycle callback invalidates the previous
		// projection. Re-resolve the current field graph before projecting it;
		// never consume validation results from an earlier generation.
		flm.refreshDefinition()
		if err := flm.syncDisplayValues(); err != nil {
			return nil, nil, err
		}
		flm.resolveForm()
		if flm.State == nil || flm.resolvedGeneration != flm.State.Generation() {
			return nil, nil, errors.New("form model could not be revalidated after state changes")
		}
	}
	if !flm.currentResults.AllValidationPassed {
		return nil, nil, errors.New("form model is unavailable while validation is failing")
	}

	allowedFields := collections.SetOf[string]()
	for path, node := range flm.FlatForm {
		concrete, exists := flm.currentResults.FieldsMap[path]
		if !exists || concrete == nil || concrete.HasFailedValidation() || flm.keepsRecordValue(node, concrete) {
			continue
		}
		allowedFields.Add(path)
	}
	stateValues := flm.State.View().Values()
	collections := flm.State.Collections()
	// Repeater rows are rebuilt wholesale from the draft (the record's rows are
	// dropped below so a deleted row cannot come back). A field the draft may
	// not change there (hidden, disabled, read-only) therefore cannot fall back
	// to the record's value as it does elsewhere, and was saved empty; use its
	// server-owned draft value, which was loaded from the record and moves
	// with its row.
	inCollection := func(key string) bool {
		for _, collection := range collections {
			if strings.HasPrefix(key, collection.Path+"[") {
				return true
			}
		}
		return false
	}
	modelData := make(url.Values, len(stateValues))
	for key, value := range stateValues {
		if !allowedFields.Contains(key) && !inCollection(key) {
			continue
		}
		switch value.Kind() {
		case formstate.KindPresent:
			modelData[key] = value.Values()
		case formstate.KindNull:
			modelData[key] = []string{""}
		case formstate.KindInvalid:
			return nil, nil, errors.New("form model contains invalid field input")
		}
	}

	// Unedited indexed controls may still live only in the sealed base
	// array. Project their positions before rebuilding the owned collection.
	for path := range allowedFields {
		if _, exists := modelData[path]; exists {
			continue
		}
		start := strings.Index(path, "[")
		if start < 0 || !strings.HasSuffix(path, "]") {
			continue
		}
		index, err := strconv.Atoi(path[start+1 : len(path)-1])
		base, exists := stateValues[path[:start]]
		if err != nil || index < 0 || !exists || !base.IsPresent() {
			continue
		}
		values := base.Values()
		if index < len(values) {
			modelData[path] = []string{values[index]}
		}
	}

	for path, node := range flm.FlatForm {
		state, exists := modelData[path]
		if !exists {
			continue
		}
		fieldCtx := flm.createFieldLevelContext(node)
		if codec, ok := stateCodecOf(node.ResolvableField); ok {
			converted, err := codec.StateForModel(state, fieldCtx)
			if err != nil {
				return nil, nil, err
			}
			state = converted
		}
		if converted, normalizes, err := node.ResolvableField.NormalizeStateForModel(state, fieldCtx); normalizes {
			if err != nil {
				return nil, nil, err
			}
			state = converted
		}
		if len(state) == 0 {
			delete(modelData, path)
			continue
		}
		modelData[path] = state
	}

	recordData := make(url.Values)
	record, err := flm.FormCtx.Record()
	if err != nil {
		return nil, nil, err
	}
	if record != nil {
		recordData, err = parseModelToValues(appLocation(flm.FormCtx), record)
		if err != nil {
			return nil, nil, err
		}
	}

	// The model paths this form writes. Layouts own no value of their own, and
	// a JSON document left as it was stays the record's. One in a row is
	// compared with the row it came from (editableRowFields).
	owned := newOwnedPaths()
	for path := range allowedFields {
		if _, isLayout := flm.currentResults.FieldsMap[path].(field.IFormLayout); isLayout {
			continue
		}
		if !strings.Contains(path, "[") && holdsJSON(flm.FormCtx.ModelType, path) && slicesEqual(modelData[path], recordData[path]) {
			continue
		}
		owned.add(path)
	}
	for _, collection := range collections {
		owned.add(collection.Path)
	}

	for path := range allowedFields {
		start := strings.Index(path, "[")
		if start < 0 || !strings.HasSuffix(path, "]") {
			continue
		}
		if _, err := strconv.Atoi(path[start+1 : len(path)-1]); err != nil {
			continue
		}
		base := path[:start]
		// Indexed controls own their positions. Hidden and undeclared
		// positions keep the current record, or the sealed fill model.
		if values, exists := recordData[base]; exists {
			modelData[base] = append([]string(nil), values...)
		} else if _, exists := modelData[base]; !exists {
			if value, exists := stateValues[base]; exists && value.IsPresent() {
				modelData[base] = value.Values()
			}
		}
	}
	storedValues := maps.Clone(recordData)
	for path := range allowedFields {
		delete(recordData, path)
		if start := strings.Index(path, "["); start >= 0 && strings.HasSuffix(path, "]") {
			delete(recordData, path[:start])
		}
	}

	// A persisted record may still contain rows that the current draft removed.
	// Replace every collection-owned subtree before overlaying the candidate so
	// a trailing numeric key cannot recreate a deleted repeater item.
	for _, collection := range collections {
		prefix := collection.Path + "["
		for key := range recordData {
			if key == collection.Path || strings.HasPrefix(key, prefix) {
				delete(recordData, key)
			}
		}
	}
	// Record values outside the owned paths are copied from the record below;
	// only the rest of a map the form partly edits is needed here.
	for key := range recordData {
		if !owned.covers(key) {
			delete(recordData, key)
		}
	}
	modelData = AutoBindArrays(allowedFields, modelData)
	for key, values := range modelData {
		recordData[key] = append([]string(nil), values...)
	}

	model, err = formValuesToModel(appLocation(flm.FormCtx), flm.FormCtx.ModelType, recordData)
	if err != nil {
		return nil, nil, err
	}
	if record != nil {
		model = overlayOwnedFields(record, model, owned)
	}
	// A row whose values are all empty has no key in the draft, and the
	// decoder sizes a slice by its highest key, so trailing empty rows were
	// dropped. Give each repeater's slice one element per row.
	for _, collection := range collections {
		fieldutil.PadModelCollection(model, collection.Path, collection.Len())
		// Decoded from form values, a list with no rows is nil, which a JSON
		// column stores as null: keep the record's empty list.
		if record != nil && collection.Len() == 0 {
			fieldutil.KeepEmptyCollection(model, record, collection.Path)
		}
	}
	// The repeater writes only the row fields the user may change. Each row
	// loaded from the record keeps the rest of its stored row (its own ID,
	// timestamps, fields tagged `form:"-"`, and its fields locked now)
	// instead of losing them on every save.
	if record != nil {
		for _, collection := range collections {
			restoreRecordRows(flm.rowKeySecret(), record, model, collection, flm.State.ItemOrigin, func(index, origin int) *ownedPaths {
				return flm.editableRowFields(collection.Path, index, origin, allowedFields, modelData, storedValues)
			})
		}
	}
	// A record-backed form saves into the record its route loaded. A form
	// field on the ID (a tagged ID, or a key the create form lets users
	// choose) must never point the save at another record, so the ID is the
	// record's own, copied as it is (any key type, a UUID too). Without a
	// stored ID, the route's is parsed.
	if *flm.FormCtx.TargetID != "" {
		if record == nil || core.GetIDOf(record) == "" || !core.CopyIDOf(model, record) {
			if modelHasID(model) {
				if err := core.SetIDOf(model, *flm.FormCtx.TargetID); err != nil {
					return nil, nil, err
				}
			}
		}
		// A key that only GetID reads, with no SetID or field named ID to
		// put the record's key back in, is whatever the form's fields hold:
		// refuse a save that would write it over the record it now names.
		if record != nil {
			if id, now := core.GetIDOf(record), core.GetIDOf(model); id != "" && now != id {
				return nil, nil, fmt.Errorf("form: the save of record %q would move it to %q: %T reads its key with GetID and has no SetID to keep it, so implement core.IDAware or lock the key's field", id, now, model)
			}
		}
	}
	for path, values := range modelData {
		if noValues(values) {
			continue
		}
		if value, ok := fieldutil.ModelValue(model, path); ok && value.CanAddr() && value.CanInterface() && value.IsZero() {
			zeros = append(zeros, value.Addr().Interface())
		}
	}
	return model, zeros, nil
}

// refused reports whether the field at path holds input that isn't one of its
// values: a date typed wrongly (CanonicalizeBrowserState), or text too long for
// the draft. It fails on the field until the user corrects it, and no callback
// that takes the field's value runs on it.
func (flm *formLifecycle) refused(path string) bool {
	value, _ := flm.State.Get(path)
	return value.IsInvalid()
}

// refusal returns what words why the input the field at node holds is refused,
// or nil for one of the field's values.
func (flm *formLifecycle) refusal(node *FormNode) func(ctx any) string {
	if !flm.refused(node.FullPath) {
		return nil
	}
	if size := flm.State.TooLong(node.FullPath); size > 0 {
		limit := erasedConfig(flm.FormCtx).FormStateLimits.StringBytes()
		return func(ctx any) string { return rules.TooLongMessage(ctx, size, limit) }
	}
	key := "validation.invalid_value"
	if isTimeField(node.ResolvableField) {
		key = "validation.datetime"
	}
	return func(ctx any) string { return rules.Message(ctx, key) }
}

// isTimeField reports whether f holds its values as a time field does.
func isTimeField(f *field.AnyFormField) bool {
	if f == nil {
		return false
	}
	descriptor, ok := f.Typed().(field.IFieldStateDescriptor)
	return ok && descriptor.StateCodecID() == fields.TimeStateCodecID
}

// unreadable reports whether the field at path holds text it can't read, such
// as a date typed wrongly. Unlike text that is only too long, it is no value of
// the field's type, so a callback that reads the field without its rules reads
// it as empty.
func (flm *formLifecycle) unreadable(path string) bool {
	return flm.refused(path) && flm.State.TooLong(path) == 0
}

// failUnreadableValue records a field whose value a typed callback could not
// read as its Go type, as a validation message on that field, and reports
// whether err was such a failure.
func (flm *formLifecycle) failUnreadableValue(path string, err error) bool {
	var parseErr *fieldutil.StateParseError
	if !errors.As(err, &parseErr) {
		return false
	}
	flm.failFieldValue(path)
	return true
}

// failUndecodableFields records each field whose value the model decoder
// rejected, as a validation message on that field. It reports false when err
// is not a decoding failure or names a value no field of this form owns.
func (flm *formLifecycle) failUndecodableFields(err error) bool {
	var decodeErrs goform.DecodeErrors
	if !errors.As(err, &decodeErrs) || len(decodeErrs) == 0 {
		return false
	}
	paths := make([]string, 0, len(decodeErrs))
	for namespace := range decodeErrs {
		path, ok := flm.fieldForNamespace(namespace)
		if !ok {
			return false
		}
		paths = append(paths, path)
	}
	for _, path := range paths {
		flm.failFieldValue(path)
	}
	return true
}

// fieldForNamespace finds the field that owns a decoder namespace: the field
// at that path, or for a plain array field ("Tags[1]") the field at its base.
func (flm *formLifecycle) fieldForNamespace(namespace string) (string, bool) {
	if _, ok := flm.FlatForm[namespace]; ok {
		return namespace, true
	}
	if start := strings.LastIndex(namespace, "["); start > 0 && strings.HasSuffix(namespace, "]") {
		base := namespace[:start]
		for path := range flm.FlatForm {
			if path == base || strings.HasPrefix(path, base+"[") && !strings.Contains(path[len(base):], ".") {
				return path, true
			}
		}
	}
	return "", false
}

// failFieldValue adds the "not a valid value" message to a field once.
func (flm *formLifecycle) failFieldValue(path string) {
	message := i18n.T(flm.FormCtx.Typed, "validation.invalid_value")
	for _, existing := range flm.fieldFailures[path] {
		if existing == message {
			return
		}
	}
	flm.fieldFailures[path] = append(flm.fieldFailures[path], message)
}

// editableRowFields returns the model paths, relative to the row, that the
// repeater at path writes for its row at index (e.g. "Note" for
// "Items[0].Note"): the row's fields among allowed, the ones the user may
// change now. Layouts own no value of their own. A JSON document stays the
// record's while its text is the same in draft as in stored, the record's
// values, where the row is at origin.
func (flm *formLifecycle) editableRowFields(path string, index, origin int, allowed collections.Set[string], draft, stored url.Values) *ownedPaths {
	owned := newOwnedPaths()
	prefix := path + "[" + strconv.Itoa(index) + "]."
	storedPrefix := path + "[" + strconv.Itoa(origin) + "]."
	for key := range allowed {
		relative, found := strings.CutPrefix(key, prefix)
		if !found || relative == "" {
			continue
		}
		if _, isLayout := flm.currentResults.FieldsMap[key].(field.IFormLayout); isLayout {
			continue
		}
		if holdsJSON(flm.FormCtx.ModelType, key) && slicesEqual(draft[key], stored[storedPrefix+relative]) {
			continue
		}
		owned.add(relative)
	}
	return owned
}

// modelHasID reports whether core.SetID can write the model's ID, through a
// SetID method or an ID field.
func modelHasID(model any) bool {
	if _, ok := model.(interface{ SetID(string) }); ok {
		return true
	}
	t := reflect.TypeOf(model)
	if t == nil || t.Kind() != reflect.Pointer {
		return false
	}
	return core.IDFieldNameOf(t.Elem()) != ""
}

// reconcileSavedModel replaces the persisted portion of the draft with the
// model returned by the driver. Drivers may normalise values, assign IDs, or
// apply database defaults; the clean baseline must represent that result, not
// the pre-save browser proposal. A field the saved model has no value for is
// reset, so the next lifecycle fills it again from the record or its default.
func (flm *formLifecycle) reconcileSavedModel(model any) error {
	if flm == nil || flm.State == nil || flm.currentResults == nil || model == nil {
		return errors.New("saved form state cannot be reconciled")
	}
	savedValues, err := parseModelToValues(appLocation(flm.FormCtx), model)
	if err != nil {
		return err
	}

	allowed := make(map[string]*FormNode)
	for path, node := range flm.FlatForm {
		concrete, exists := flm.currentResults.FieldsMap[path]
		if !exists || concrete == nil || concrete.HasFailedValidation() ||
			effectiveFieldHidden(flm, node, flm.currentResults) ||
			effectiveFieldDisabled(flm, node, flm.currentResults) ||
			(effectiveFieldReadOnly(flm, node, flm.currentResults) && !concrete.IsDehydrated()) {
			continue
		}
		allowed[path] = node
	}

	for path, node := range allowed {
		values, exists := savedValues[path]
		if !exists {
			if err := flm.resetUnsaved(path); err != nil {
				return err
			}
			continue
		}
		canonical := values
		if codec, ok := stateCodecOf(node.ResolvableField); ok {
			canonical, err = flm.stateFromModel(node, codec, model, values)
			if err != nil {
				return err
			}
		}
		if err := flm.State.SetPresent(path, canonical); err != nil {
			return err
		}
	}
	// The saved rows are the record's rows now, in the draft's order. Point
	// each repeater row at its new stored position, so a later save from a
	// form that stays open finds the right stored row.
	if err := flm.rebaseRecordItemIDs(model); err != nil {
		return err
	}
	flm.stateCanonical = true
	// The draft now holds what was stored. Later reads in this request
	// (FormModel, the rendered response) show it without running the rules
	// again: a rule that checks the store ("already taken") now sees the saved
	// record and would report the completed save as a failed submission.
	flm.ValidationOptions = options.NewIgnoreAllFieldValidation()
	return flm.syncDisplayValues()
}

// resetUnsaved resets a field the saved model has no value for. While the
// form's Action runs, a field the model has no field for (a select of related
// IDs, say) keeps the user's value until the Action returns, so the Action can
// still read it after saving.
func (flm *formLifecycle) resetUnsaved(path string) error {
	if _, hadValue := flm.State.Get(path); !hadValue {
		return nil
	}
	if flm.actionRunning {
		if _, onModel := fieldutil.ModelFieldType(flm.FormCtx.ModelType, path); !onModel {
			return flm.State.DeferReset(path)
		}
	}
	return flm.State.Reset(path)
}

// runAction runs the form's Action, then resets what a save inside it left
// for later (resetUnsaved), so the form shown after it is the same as for a
// save outside an Action.
func (flm *formLifecycle) runAction() error {
	flm.actionRunning = true
	err := flm.FormHooks.Action(flm.FormCtx.Typed)
	flm.actionRunning = false
	reset := flm.State.ApplyDeferredResets()
	if len(reset) == 0 {
		return err
	}
	// The values shown were taken while the fields still had theirs. With no
	// such projection, FormValues reads the state, which no longer has them.
	shown := flm.FormCtx.FormValues()
	pruned := false
	for _, path := range reset {
		if _, ok := shown[path]; ok {
			delete(shown, path)
			pruned = true
		}
	}
	if pruned {
		flm.FormCtx.SetFormValuesOverride(shown)
	}
	return err
}

// rebaseRecordItemIDs points every repeater row of a saved model at the
// stored row it now is. Rows keep their item IDs, so a change the browser
// queued during the save still names them.
func (flm *formLifecycle) rebaseRecordItemIDs(saved any) error {
	for _, collection := range flm.State.Collections() {
		rows, ok := fieldutil.ModelCollection(saved, collection.Path)
		if !ok || rows.Len() != collection.Len() {
			continue
		}
		for index, itemID := range collection.ItemIDs {
			origin := formstate.RecordOrigin{Index: index, KeyFingerprint: rowKeyFingerprint(flm.rowKeySecret(), rows.Index(index))}
			if err := flm.State.SetItemOrigin(itemID, origin); err != nil {
				return err
			}
		}
	}
	return nil
}

// halt records a Halt(msg) request from a user callback and returns the
// resulting error so the callback can `return ctx.Halt(...)`. The first message
// wins; later calls are ignored so the original cause survives. The message is
// surfaced to the user as a danger notification immediately (rather than in the
// resolver) so the feedback fires regardless of how the stage unwinds.
func (flm *formLifecycle) halt(msg string) error {
	flm.halted = true
	if flm.haltErr == nil {
		flm.haltErr = &HaltError{Msg: msg}
		flm.haltNotification(msg).Send(flm.FormCtx.Custom)
	}
	return flm.haltErr
}

// haltNotification is the danger toast a Halt shows. A halted submit says its
// action failed; a live update, load or upload ran no action, so its toast is
// titled with the halt's own message.
func (flm *formLifecycle) haltNotification(msg string) *notification.Notification {
	if flm.submitting {
		return notification.New(i18n.T(flm.FormCtx.Custom, "ui.request.action_failed")).
			Danger().
			Description(msg)
	}
	return notification.New(msg).Danger()
}

// checkHalt returns the recorded halt error (and logs it) when a callback has
// called ctx.Halt this request, else the error of a builder callback that
// failed the request (a field's LabelFn, say; see callbackerr), else nil.
// Lifecycle stages call this after running user callbacks and return the
// error to short-circuit, so nothing is validated, acted on or shown from
// the zero value a failed callback left.
func (flm *formLifecycle) checkHalt() error {
	if flm.halted {
		logger.Error("form lifecycle halted by callback: %v", flm.haltErr)
		return flm.haltErr
	}
	return callbackerr.Err(requestContext(flm.FormCtx.Base))
}

func (flm *formLifecycle) RunLoadLifecycle() (*field.FormResolutionResult, error) {
	if err := flm.prepareModelState(); err != nil {
		return nil, err
	}
	if err := flm.syncDisplayValues(); err != nil {
		return nil, err
	}
	if flm.FormHooks.FillState != nil {
		beforeFill := flm.State.View().Values()
		if err := flm.FormHooks.FillState(flm.FormCtx.Typed); err != nil {
			return nil, err
		}
		for path, value := range flm.State.View().Values() {
			previous, existed := beforeFill[path]
			if !existed || !sameStateValue(previous, value) {
				flm.stateFilledPaths[path] = struct{}{}
			}
		}
	}
	flm.refreshDefinition()
	if err := flm.syncDisplayValues(); err != nil {
		return nil, err
	}

	if flm.FormHooks.MutateStateBeforeFill != nil {
		if err := flm.FormHooks.MutateStateBeforeFill(flm.FormCtx.Typed); err != nil {
			return nil, err
		}
		flm.refreshDefinition()
		if err := flm.syncDisplayValues(); err != nil {
			return nil, err
		}
	}

	// Resolve once before field mutators so field defaults become part of the
	// draft before a mutator reads the field's current value. The resolve after
	// the mutators produces the rendered result then; when none runs, and this
	// one wrote no default, this one does.
	// That first resolve also drops values a field can't hold, such as a stored
	// value that is not one of a select's options. A fill mutator may translate
	// exactly such a value into one the field accepts, so a field that loaded a
	// value hands the mutator that value; the final resolve still drops
	// whatever the mutator leaves invalid.
	loaded, generation := flm.State.View().Values(), flm.State.Generation()
	results := flm.resolveForm()
	again := flm.State.Generation() != generation || flm.modelMissed

	// Run field mutators after the form-level hook has finalized the fill state.
	for path, node := range flm.FlatForm {
		if node != nil {
			if fn := node.ResolvableField.MutateStateBeforeFill(); fn != nil {
				again = true
				fieldCtx := flm.createFieldLevelContext(node)
				currentState := flm.stateValues(path)
				if value, ok := loaded[path]; ok && value.Kind() == formstate.KindPresent && !noValues(value.Values()) {
					currentState = value.Values()
				}
				newState, err := fn(currentState, fieldCtx)
				if err != nil {
					return nil, err
				}
				if err := flm.setBrowserFieldState(path, newState); err != nil {
					return nil, err
				}
			}
		}
	}
	if err := flm.checkHalt(); err != nil {
		return nil, err
	}
	if again {
		flm.refreshDefinition()
		if err := flm.syncDisplayValues(); err != nil {
			return nil, err
		}
		results = flm.resolveForm()
	}

	// Past this point results is rendered, so a halt returns it alongside the
	// error: the resolver re-renders the form (with the danger toast already
	// shown) instead of surfacing a 500.
	if err := flm.checkHalt(); err != nil {
		return results, err
	}

	if flm.FormHooks.AfterFill != nil {
		if err := flm.FormHooks.AfterFill(flm.FormCtx.Typed); err != nil {
			return nil, err
		}
	}

	if err := flm.checkHalt(); err != nil {
		return results, err
	}
	if flm.State.Generation() != flm.resolvedGeneration {
		flm.refreshDefinition()
		if err := flm.syncDisplayValues(); err != nil {
			return nil, err
		}
		results = flm.resolveForm()
	}

	return results, nil
}

func (flm *formLifecycle) RunActionValidationLifecycle() (*field.FormResolutionResult, error) {
	return flm.runActionLifecycle(false)
}

func (flm *formLifecycle) RunPreparedActionLifecycle() (*field.FormResolutionResult, error) {
	if flm.preparedResults == nil {
		return nil, errors.New("form action lifecycle has not been prepared")
	}
	return flm.runPreparedActionLifecycle()
}

func (flm *formLifecycle) RunActionLifecycle() (*field.FormResolutionResult, error) {
	return flm.runActionLifecycle(true)
}

func (flm *formLifecycle) runActionLifecycle(runAction bool) (*field.FormResolutionResult, error) {
	flm.submitting = true
	if err := flm.prepareSubmission(); err != nil {
		return nil, err
	}
	if flm.FormHooks.MutateStateBeforeValidation != nil {
		if err := flm.FormHooks.MutateStateBeforeValidation(flm.FormCtx.Typed); err != nil {
			return nil, err
		}
		flm.refreshDefinition()
		if err := flm.syncDisplayValues(); err != nil {
			return nil, err
		}
	}

	// Keep a list of touched fields. During an action request, all fields must be marked as touched,
	// and therefore will revalidate after every request here-after.
	touched := collections.SetOf[string]()

	mutated := false
	for path, node := range flm.FlatForm {
		if node == nil {
			continue
		}
		touched.Add(path)
		if flm.refused(path) {
			continue
		}
		if fn := node.ResolvableField.MutateStateBeforeValidation(); fn != nil {
			mutated = true
			fieldCtx := flm.createFieldLevelContext(node)
			newState, err := fn(flm.stateValues(path), fieldCtx)
			if err != nil {
				if flm.failUnreadableValue(path, err) {
					continue
				}
				return nil, err
			}
			if err := flm.setBrowserFieldState(path, newState); err != nil {
				return nil, err
			}
		}
	}

	if err := flm.checkHalt(); err != nil {
		return nil, err
	}

	if mutated {
		flm.refreshDefinition()
		if err := flm.syncDisplayValues(); err != nil {
			return nil, err
		}
	}
	results := flm.resolveForm()

	// Past this point results is rendered, so a halt returns it alongside the
	// error so the resolver can re-render the form (the danger toast has
	// already been shown) rather than surfacing a 500.
	if err := flm.checkHalt(); err != nil {
		return results, err
	}

	// If any field didn't pass validation, early exit.
	if !results.AllValidationPassed {
		return results, nil
	}

	// Build the effective state now so malformed model data fails before any
	// action hook executes. A value the model field's type cannot hold ("abc"
	// or 12.5 for an int) is the user's input: it fails on its field.
	if _, err := flm.FormCtx.FormModel(); err != nil {
		if flm.failUndecodableFields(err) {
			// The failure shows only where fields are validated; otherwise
			// the request still fails as it did.
			if failed := flm.resolveForm(); !failed.AllValidationPassed {
				failed.TouchedFields = touched
				return failed, nil
			}
		}
		return nil, err
	}
	for path := range flm.FlatForm {
		touched.Add(path)
	}
	flm.preparedResults = results
	flm.preparedTouched = touched
	if !runAction {
		return results, nil
	}
	return flm.runPreparedActionLifecycle()
}

func (flm *formLifecycle) runPreparedActionLifecycle() (*field.FormResolutionResult, error) {
	flm.submitting = true
	results := flm.preparedResults
	// A callback that failed while the form was prepared fails the request
	// before any action hook runs.
	if err := flm.checkHalt(); err != nil {
		return results, err
	}

	if flm.FormHooks.BeforeAction != nil {
		if err := flm.FormHooks.BeforeAction(flm.FormCtx.Typed); err != nil {
			return actionFailure(results, err)
		}
	}
	if err := flm.checkHalt(); err != nil {
		return results, err
	}
	// BeforeAction is allowed to derive additional state, but Action may only
	// consume a projection validated after those writes. FormModel performs the
	// generation check and refreshes the resolved result when necessary.
	if _, err := flm.FormCtx.FormModel(); err != nil {
		// A callback that failed while the form was refreshed fails the
		// request: the validation it left is of zero values.
		if failed := callbackerr.Err(requestContext(flm.FormCtx.Base)); failed != nil {
			return results, failed
		}
		if flm.currentResults != nil && !flm.currentResults.AllValidationPassed {
			flm.currentResults.TouchedFields = flm.preparedTouched
			return flm.currentResults, nil
		}
		return nil, err
	}
	if flm.currentResults != nil {
		results = flm.currentResults
	}

	if err := flm.checkHalt(); err != nil {
		return results, err
	}

	if flm.actionPreparation != nil {
		undo, err := flm.actionPreparation()
		if errors.Is(err, errActionFilesRefused) {
			failed := flm.resolveForm()
			if failed.AllValidationPassed {
				// The field did not show the refusal; never report a save.
				return nil, formstate.NewFailure(formstate.FailureInvalid)
			}
			failed.TouchedFields = flm.preparedTouched
			return failed, nil
		}
		if err != nil {
			return actionFailure(results, err)
		}
		flm.actionPreparationUndo = undo
	}

	if flm.FormHooks.Action != nil {
		if err := flm.runAction(); err != nil {
			flm.undoActionPreparation()
			return actionFailure(results, err)
		}
	}

	if err := flm.checkHalt(); err != nil {
		flm.undoActionPreparation()
		return results, err
	}

	// The action has completed, so the submission was accepted, whether the
	// action stored the model with ctx.Save or through its own code. Keep its
	// promoted uploads: the stored record may reference them, and removing
	// them would leave it pointing at missing files. Later reads (FormModel in
	// AfterAction, the rendered response) show the result without running the
	// rules again (ctx.Save has already stopped them): a rule that checks the
	// store ("already taken") now sees the new record and would report the
	// completed save as a failed submission.
	flm.commitActionPreparation()
	flm.ValidationOptions = options.NewIgnoreAllFieldValidation()

	if flm.FormHooks.AfterAction != nil {
		if err := flm.FormHooks.AfterAction(flm.FormCtx.Typed); err != nil {
			return actionFailure(results, err)
		}
	}

	if err := flm.checkHalt(); err != nil {
		return results, err
	}
	if flm.State.Generation() != flm.resolvedGeneration {
		flm.refreshDefinition()
		if err := flm.syncDisplayValues(); err != nil {
			return nil, err
		}
		if flm.staysAfterAction == nil || flm.staysAfterAction() {
			results = flm.resolveForm()
		}
	}

	// An Action that returns without error has completed the submit, so the
	// accepted draft is clean. ctx.Save() already does this; a custom action
	// that persists some other way must not leave the form reporting unsaved
	// changes. This runs after the staged uploads are committed, so their
	// handling is unchanged.
	if flm.FormHooks.Action != nil && !flm.FormCtx.StateCleanRequested() && flm.State != nil {
		if err := flm.FormCtx.MarkStateClean(); err != nil {
			return nil, err
		}
	}

	if !flm.SuccessNotificationDisabled {
		successNotification := flm.SuccessNotification
		if successNotification == nil {
			successNotification = defaultSuccessNotification(ctxbase.RequestContext(flm.FormCtx.Custom))
		}
		if successNotification != nil {
			successNotification.Send(flm.FormCtx.Custom)
		}
	}

	return results, nil
}

// arrayEntry keeps an indexed control value at its declared position.
type arrayEntry struct {
	index int
	value string
}

// AutoBindArrays converts indexed form fields (e.g. larry[0], larry[1]) into a
// flat multi-value key (larry = ["a", "b"]) so the go-playground/form decoder
// maps them into a []string struct field.
//
// Each indexed value replaces its own position in the key's existing values
// (the stored record's or the sealed form state's), and nothing shifts: a
// position without a submitted value keeps the existing one, or is empty when
// there is none, so larry[0] and larry[2] alone give ["a", "", "c"]. Every
// declared control owns its position, value or not: with larry[0] to
// larry[2] declared, larry[0] alone gives ["a", "", ""], so a switch left off
// (not in the draft, as it shows the zero value) decodes as false instead of
// shortening the slice. The existing values must come from the server (the
// record or the form state), never from the request: a submitted "larry"
// would fill the positions no control covers, hidden ones included.
//
// Only keys that match the pure array pattern — i.e. the key ends immediately
// after the closing bracket — are touched.  Repeater-style keys such as
// Items[0].Name contain content after ']' and are intentionally skipped;
// they are already in the correct gorilla-shaped format for the decoder.
//
// Abuse note: only fields present in allowedFields (the set of registered,
// non-disabled, non-hidden form fields) are processed, so a user cannot inject
// extra elements by submitting indices the developer never declared.
func AutoBindArrays(allowedFields collections.Set[string], data map[string][]string) map[string][]string {
	// First pass: group entries by base field name, parsing and validating the
	// numeric index so we can emit values in declared order.
	groups := map[string][]arrayEntry{}
	// lengths holds one past each array's highest declared index.
	lengths := map[string]int{}

	for _, c := range allowedFields.ToSlice() {
		start := strings.Index(c, "[")
		if start == -1 {
			continue
		}
		end := strings.Index(c, "]")
		if end == -1 || end <= start {
			continue
		}

		// Skip repeater/nested keys like Items[0].Name — anything with content
		// after the closing bracket is not a plain array field.
		if end != len(c)-1 {
			continue
		}

		// Parse the index — reject non-numeric indices entirely.
		idxStr := c[start+1 : end]
		idx, err := strconv.Atoi(idxStr)
		if err != nil || idx < 0 {
			continue
		}
		fieldName := c[:start]
		lengths[fieldName] = max(lengths[fieldName], idx+1)

		// Guard against blank submissions: if the browser didn't send this
		// field at all (or sent it with no values), treat it as absent rather
		// than panicking on a nil/empty slice.
		vals, ok := data[c]
		if !ok || len(vals) == 0 {
			delete(data, c)
			continue
		}

		groups[fieldName] = append(groups[fieldName], arrayEntry{index: idx, value: vals[0]})
		delete(data, c)
	}

	// Second pass: replace declared positions without shifting hidden entries.
	for fieldName, length := range lengths {
		values := append([]string(nil), data[fieldName]...)
		if len(values) < length {
			values = append(values, make([]string, length-len(values))...)
		}
		for _, entry := range groups[fieldName] {
			values[entry.index] = entry.value
		}
		data[fieldName] = values
	}

	return data
}

func (flm *formLifecycle) RunLiveLifecycle(changedFieldPath string) (*field.FormResolutionResult, error) {
	return flm.RunLiveLifecycleBatch([]string{changedFieldPath})
}

// RunLiveLifecycleBatch runs eligible live callbacks in the order their
// changed paths were observed. The first path is the request's live trigger
// and must remain eligible; other changed fields are retained in state but do
// not fail the request merely because they have no live callback.
func (flm *formLifecycle) RunLiveLifecycleBatch(changedFieldPaths []string) (*field.FormResolutionResult, error) {
	return flm.runLiveLifecycleBatch(changedFieldPaths, true)
}

// runLiveRequestLifecycleBatch is the live route's variant. The browser renders
// the trigger from the previous response, so by the time the request arrives
// the trigger may no longer be live (a LiveFn now returns false) or a changed
// path may no longer exist (a removed repeater item). Those paths keep their
// submitted state and the form is re-rendered instead of failing the request.
func (flm *formLifecycle) runLiveRequestLifecycleBatch(changedFieldPaths []string) (*field.FormResolutionResult, error) {
	return flm.runLiveLifecycleBatch(changedFieldPaths, false)
}

func (flm *formLifecycle) runLiveLifecycleBatch(changedFieldPaths []string, strictTrigger bool) (*field.FormResolutionResult, error) {
	if err := flm.prepareSubmission(); err != nil {
		return nil, err
	}
	seen := make(map[string]struct{}, len(changedFieldPaths))
	for index, changedFieldPath := range changedFieldPaths {
		if changedFieldPath == "" {
			continue
		}
		if _, exists := seen[changedFieldPath]; exists {
			continue
		}
		seen[changedFieldPath] = struct{}{}
		if flm.refused(changedFieldPath) {
			// The callbacks of the fields changed with it still run.
			flm.touchedFields.Add(changedFieldPath)
			continue
		}

		node, exists := flm.FlatForm[changedFieldPath]
		if !exists {
			if strictTrigger {
				return nil, errors.New("field not found")
			}
			logger.Debug("live request: %q is no longer part of the form; re-rendering", changedFieldPath)
			continue
		}
		if !node.ResolvableField.CanRunLiveCallback(flm.createFieldLevelContext(node)) {
			if strictTrigger && index == 0 {
				return nil, errors.New("live callback not permitted for field")
			}
			if index == 0 {
				logger.Debug("live request: %q is no longer live; re-rendering", changedFieldPath)
			}
			continue
		}

		flm.touchedFields.Add(changedFieldPath)
		if hook := node.ResolvableField.AfterStateUpdated(); hook != nil {
			flm.activeSets.Add(changedFieldPath)

			f, err := flm.ResolveTarget(node.FullPath)
			if err != nil {
				// This is a field validation failure, not a hard server error.
				// Render the form back with messages visible and skip the hook.
				var validationErr *FieldValidationError
				if errors.As(err, &validationErr) {
					// The failed target is retained as raw invalid state so the
					// browser can correct it. Refresh the render projection before
					// resolving the form, otherwise the field may be rendered from
					// the previous accepted projection and lose the user's input.
					if err := flm.syncDisplayValues(); err != nil {
						return nil, err
					}
					results := flm.resolveForm()
					results.TouchedFields = flm.touchedFields
					return results, nil
				}

				return nil, err
			}
			if err := flm.State.SetPresent(changedFieldPath, f.GetValue()); err != nil {
				return nil, err
			}
			if err := flm.CanonicalizeBrowserState([]string{changedFieldPath}); err != nil {
				return nil, err
			}
			if err := flm.syncDisplayValues(); err != nil {
				return nil, err
			}
			fieldCtx := flm.createFieldLevelContext(node)

			newState, err := hook(f.GetValue(), fieldCtx)
			if err != nil {
				if flm.failUnreadableValue(changedFieldPath, err) {
					flm.refreshDefinition()
					continue
				}
				var halt *HaltError
				if errors.As(err, &halt) {
					return flm.haltedLiveResult(err)
				}
				return nil, err
			}
			if err := flm.State.SetPresent(changedFieldPath, newState); err != nil {
				return nil, err
			}
			if err := flm.CanonicalizeBrowserState([]string{changedFieldPath}); err != nil {
				return nil, err
			}
			flm.refreshDefinition()
			if err := flm.syncDisplayValues(); err != nil {
				return nil, err
			}
		}
	}
	if err := flm.CanonicalizeBrowserState(changedFieldPaths); err != nil {
		return nil, err
	}

	if err := flm.checkHalt(); err != nil {
		if !flm.halted {
			return nil, err
		}
		return flm.haltedLiveResult(err)
	}

	// Resolve the final form post modification from AfterStateUpdated hooks.
	// The definition was resolved again after each of them.
	if err := flm.syncDisplayValues(); err != nil {
		return nil, err
	}
	results := flm.resolveForm()

	if err := flm.checkHalt(); err != nil {
		return results, err
	}

	// Keep the user-updated field in the form's touched set for later requests.
	results.TouchedFields = flm.touchedFields

	return results, nil
}

// haltedLiveResult re-renders the form after a live callback called
// ctx.Halt, as a halted action does: the halt's toast is the feedback, and the
// user's change stays in the form.
func (flm *formLifecycle) haltedLiveResult(halt error) (*field.FormResolutionResult, error) {
	flm.refreshDefinition()
	if err := flm.syncDisplayValues(); err != nil {
		return nil, err
	}
	results := flm.resolveForm()
	results.TouchedFields = flm.touchedFields
	return results, halt
}

func (flm *formLifecycle) RunFileUploadLifecycle(fileUploader *fields.FileUploadConcrete, fileHeaders map[string][]*multipart.FileHeader) (uuid string, err error) {
	// get the files from the file header map that match the field name
	fs, ok := fileHeaders[fileUploader.GetFormName()]
	if !ok {
		return "", errors.New("No files found for field: " + fileUploader.GetFormName())
	}

	// Extract metadata from files
	metaFiles, err := files.ExtractMetadata(fs)
	if err != nil {
		return "", err
	}

	targetedFieldNode, ok := flm.FlatForm[fileUploader.GetFormName()]
	if !ok {
		return "", errors.New(fmt.Sprintf("Unable to resolved targeted field %s apart of the current form", fileUploader.GetFormName()))
	}
	// Run the driver implementation in the authenticated draft namespace. A
	// temporary file must not be claimable merely because another form uses the
	// same storage path.
	owner := ""
	if flm.State != nil {
		owner = flm.State.Identity().DraftID
	}
	if owner == "" {
		return "", errors.New("file upload has no form draft to own it")
	}

	// The limits count the draft's stored uploads, so no other upload of
	// this draft may store a file between the check and this one's store.
	defer lockDraftUploads(owner)()
	fctx := flm.createFieldLevelContext(targetedFieldNode)
	// The field resolved on another context: its limits word their
	// refusals as the field does (ValidationMessages) on this one too.
	if setter, ok := fctx.(interface{ SetValidationMessages(map[string]string) }); ok {
		setter.SetValidationMessages(fileUploader.ValidationMessagesMap)
	}
	passed, err := fileUploader.Validate(fctx.(ctxrules.ICtxRule), metaFiles, owner)
	if err != nil {
		return "", err
	}
	if !passed {
		return "", errors.New("File validation failed for field: " + fileUploader.GetFormName())
	}
	// The field's limits come from its callbacks: one that failed left a
	// zero limit, so nothing is stored.
	if err := callbackerr.Err(requestContext(flm.FormCtx.Base)); err != nil {
		return "", err
	}
	uuid, err = fileUploader.Driver.Process(requestContext(flm.FormCtx.Base), metaFiles, fileUploader.PathStr, owner)
	if err != nil {
		return "", err
	}

	return uuid, nil
}

func (flm *formLifecycle) RunFileLoadLifecycle(fileUploader *fields.FileUploadConcrete, uuid string, targetedPath string) (err error) {
	changedFieldPath := fileUploader.GetFormName()
	if _, ok := flm.FlatForm[fileUploader.GetFormName()]; !ok {
		return errors.New("No field found for file upload: " + changedFieldPath)
	}
	return fileUploader.Driver.Load(flm.FormCtx.Base.Writer, flm.FormCtx.Base.Request, uuid, targetedPath)
}

// ResolveTarget allows the form to resolve a single targeted field. This is useful for working with targeted parts of your form
// where the form does not require a full resolution. For example, resolving your file_upload resolvable component
// to handle file uploads.
func (flm *formLifecycle) ResolveTarget(name string) (field.IField, error) {
	targetedFieldNode, ok := flm.FlatForm[name]
	if !ok {
		return nil, errors.New(fmt.Sprintf("Unable to resolved targeted field %s apart of the current form", name))
	}
	if flm.activeValidations.Contains(targetedFieldNode.FullPath) {
		return flm.ResolveTargetNoValidation(name)
	}

	validationOptions := flm.ValidationOptions
	validateLockedFields := flm.validateLockedFields
	flm.ValidationOptions = options.NewCustomFieldValidation(targetedFieldNode.FullPath)
	flm.validateLockedFields = true
	defer func() {
		flm.ValidationOptions = validationOptions
		flm.validateLockedFields = validateLockedFields
	}()

	flm.activeValidations.Add(targetedFieldNode.FullPath)
	defer flm.activeValidations.Delete(targetedFieldNode.FullPath)
	flm.activeResolutions.Add(targetedFieldNode.FullPath)
	defer flm.activeResolutions.Delete(targetedFieldNode.FullPath)

	fctx := flm.createFieldLevelContext(targetedFieldNode)
	resolved, failedValidation := targetedFieldNode.Resolve(fctx)
	if resolved == nil {
		return nil, fmt.Errorf("field %s did not resolve", name)
	}
	if failedValidation {
		return nil, &FieldValidationError{
			Field:    name,
			Messages: resolved.GetValidationMessages(),
		}
	}
	return resolved, nil
}

func ResolveTypedTarget[FormType core.Model, Target field.IField](lifecycle *FormLifecycleManager[FormType], name string) (Target, error) {
	var zero Target
	x, err := lifecycle.ResolveTarget(name)
	if err != nil {
		return zero, err
	}
	c, ok := x.(Target)
	if !ok {
		return zero, errors.New("Could not properly cast field to target type")
	}
	return c, nil
}

func (flm *formLifecycle) ResolveTargetNoValidation(name string) (field.IField, error) {
	targetedFieldNode, ok := flm.FlatForm[name]
	if !ok {
		return nil, errors.New(fmt.Sprintf("Unable to resolved targeted field %s apart of the current form", name))
	}
	validationOptions := flm.ValidationOptions
	flm.ValidationOptions = options.NewIgnoreAllFieldValidation()
	defer func() {
		flm.ValidationOptions = validationOptions
	}()
	flm.activeResolutions.Add(targetedFieldNode.FullPath)
	defer flm.activeResolutions.Delete(targetedFieldNode.FullPath)

	fctx := flm.createFieldLevelContext(targetedFieldNode)
	resolved, _ := targetedFieldNode.Resolve(fctx)
	if resolved == nil {
		return nil, fmt.Errorf("field %s did not resolve", name)
	}
	return resolved, nil
}

// createFieldLevelContext builds the context a callback of the field at node
// receives: the field's typed *ctxform.Field[M].
func (flm *formLifecycle) createFieldLevelContext(node *FormNode) any {
	fieldCtx, _ := flm.newFieldContext(node, false)
	return fieldCtx
}

// newFieldContext builds the context a callback of the field at node
// receives, formatting state when formatState is set, and returns the hooks
// it was given.
func (flm *formLifecycle) newFieldContext(node *FormNode, formatState bool) (any, ctxform.FieldHooks) {
	requiresValidation := flm.ValidationOptions.RequiresValidation(node.FullPath)

	getArrFn := func(path string, validate bool) ([]string, error) {
		targetNode, err := node.GetNode(path)
		if err != nil {
			// A path that doesn't resolve to a field is a programmer error (a
			// typo, or a reference to a field that isn't on this form), not a
			// runtime condition. Assert so it panics in development and is
			// loudly logged (then degrades to the returned error) in production.
			// A missing repeater row depends on the data and is only returned.
			if !errors.Is(err, errMissingRow) {
				logger.Assert("Get: no field found at path %q on form. Check the path string.", path)
			}
			return []string{}, err
		}
		// Recursive Gets just return the current value (as in Gets directed at the parent component inside
		// one of its callbacks, or a field reading its own value), validating or not.
		recursive := flm.activeResolutions.Contains(targetNode.FullPath) ||
			(validate && flm.activeValidations.Contains(targetNode.FullPath))
		if flm.unreadable(targetNode.FullPath) && (recursive || !validate) {
			return []string{""}, nil
		}
		if recursive {
			return flm.displayStateValues(targetNode), nil
		}
		if len(flm.activeResolutions) >= MAX_GET_CHAIN_DEPTH {
			return []string{}, fmt.Errorf("Get: %d fields are already being resolved while reading %s; check the callbacks that read other fields' values", MAX_GET_CHAIN_DEPTH, targetNode.FullPath)
		}

		var f field.IField
		if validate {
			f, err = flm.ResolveTarget(targetNode.FullPath)
		} else {
			f, err = flm.ResolveTargetNoValidation(targetNode.FullPath)
		}
		if err != nil {
			return []string{}, err
		}
		return f.GetValue(), nil
	}

	// Set field implementation
	setArrFn := func(path string, value []string) error {
		if flm.resolutionReadOnly {
			return errors.New("form state is read-only during resolution")
		}
		targetNode, err := node.GetNode(path)
		if err != nil {
			// Same rationale as getArrFn: an unresolvable Set path is a
			// programmer error — panic in dev, log + return the error in prod.
			if !errors.Is(err, errMissingRow) {
				logger.Assert("Set: no field found at path %q on form. Check the path string.", path)
			}
			return err
		}

		// Check for recursion/cycles
		if flm.activeSets.Contains(targetNode.FullPath) {
			return fmt.Errorf("circular dependency detected! Field %s is already being updated in this chain. Aborting the loop...", targetNode.FullPath)
		}

		// Check for max depth
		if len(flm.activeSets) >= MAX_SET_CHAIN_DEPTH {
			return fmt.Errorf("max set chain depth of %d reached at field %s. You've chained too many methods together!", MAX_SET_CHAIN_DEPTH, targetNode.FullPath)
		}

		if err := flm.checkSetValue(targetNode, value); err != nil {
			return err
		}

		flm.activeSets.Add(targetNode.FullPath)
		defer func() {
			flm.activeSets.Delete(targetNode.FullPath)
		}()

		if err := flm.State.SetPresent(targetNode.FullPath, value); err != nil {
			return err
		}

		if targetNode.ResolvableField != nil {
			afterStateUpdatedFn := targetNode.ResolvableField.AfterStateUpdated()
			if afterStateUpdatedFn != nil {
				// Create a recursive context (allows relative pathing as a user jumps between nodes)
				targetCtx := flm.createFieldLevelContext(targetNode)
				updatedState, err := afterStateUpdatedFn(value, targetCtx)
				if err != nil {
					return err
				}
				if err := flm.State.SetPresent(targetNode.FullPath, updatedState); err != nil {
					return err
				}
			}
		}
		if err := flm.CanonicalizeBrowserState([]string{targetNode.FullPath}); err != nil {
			return err
		}
		if err := flm.syncDisplayValues(); err != nil {
			return err
		}
		return nil
	}

	var codecParameters map[string]string
	if parameters, ok := flm.codecParameters[node.FullPath]; ok {
		codecParameters = parameters
		if codecParameters == nil {
			codecParameters = map[string]string{}
		}
	}

	// The typed context is built last, from these hooks; the hooks that hand
	// it to the field's codec read it through fieldCtx.
	var fieldCtx any
	hooks := ctxform.FieldHooks{
		Path: node.FullPath,
		SetFn: func(path string, value string) error {
			return setArrFn(path, []string{value})
		},
		SetArrFn: setArrFn,
		GetFn: func(path string, validate bool) (string, error) {
			val, err := getArrFn(path, validate)
			if err != nil {
				return "", err
			}
			if len(val) > 0 {
				return val[0], nil
			}
			return "", errors.New("Could not find value or default value for field at path: " + path)
		},
		GetArrFn: getArrFn,
		PathOfFn: func(dataPath string) (string, error) {
			target, ok := flm.FlatForm[dataPath]
			// A presentational layout (a grid, a section) holds no value and
			// is keyed by its tree path, which can look like a data path at
			// the top of a form.
			if !ok || target.ResolvableField == nil ||
				target.ResolvableField.Node().IsLayout() && !target.ResolvableField.Node().IsDataShaping() {
				return "", fmt.Errorf("no field at data path %q: %w", dataPath, ctxform.ErrNoField)
			}
			return node.pathTo(target), nil
		},
		LabelFn: func(path string) (string, bool) {
			targetNode, err := node.GetNode(path)
			if err != nil {
				return "", false
			}
			// A field asking for its own label while it is being resolved
			// would resolve itself again, forever.
			if flm.activeResolutions.Contains(targetNode.FullPath) || len(flm.activeResolutions) >= MAX_GET_CHAIN_DEPTH {
				return "", false
			}
			target, err := flm.ResolveTargetNoValidation(targetNode.FullPath)
			if err != nil || target == nil || target.GetLabel() == "" {
				return "", false
			}
			return target.GetLabel(), true
		},
		WillValidateBool: requiresValidation,
		// A repeater row is saved whole from the draft, which may hold a
		// value refused while a now disabled or read-only row field was
		// editable, so such a field keeps its rules.
		ValidateLockedFieldsBool: flm.validateLockedFields || flm.savedFromDraft(node.FullPath),
		FormatStateBool:          formatState,
		// Fail records a validation message against THIS node's path on the
		// manager, so it survives the per-callback context rebuilds and is
		// merged into the field's validation result by RunFieldValidation.
		FailFn: func(msg string) {
			flm.fieldFailures[node.FullPath] = append(flm.fieldFailures[node.FullPath], msg)
		},
		PendingFailuresFn: func() []string {
			return flm.fieldFailures[node.FullPath]
		},
		TakenFn: func(value string, holders ctxform.HoldersFunc) (bool, error) {
			return flm.takenByAnother(node.FullPath, value, holders)
		},
		RefusalFn: flm.refusal(node),
	}

	if codec, ok := stateCodecOf(node.ResolvableField); ok {
		hooks.ParseStateFn = func(state []string, target reflect.Type) (any, bool, error) {
			if !codec.SupportsStateType(target) {
				return nil, false, nil
			}
			value, err := codec.ParseState(state, fieldCtx, target)
			return value, true, err
		}
		hooks.SerializeStateFn = func(value any) ([]string, bool, error) {
			target := reflect.TypeOf(value)
			if !codec.SupportsStateType(target) {
				return nil, false, nil
			}
			state, err := codec.SerializeState(value, fieldCtx)
			return state, true, err
		}
	}

	hooks.SerializeTargetFn = func(path string, value any) ([]string, bool, error) {
		targetNode, err := node.GetNode(path)
		if err != nil {
			// SetArr reports the path.
			return nil, false, nil
		}
		codec, ok := stateCodecOf(targetNode.ResolvableField)
		if !ok || !codec.SupportsStateType(reflect.TypeOf(value)) {
			return nil, false, nil
		}
		state, err := codec.SerializeState(value, flm.createFieldLevelContext(targetNode))
		return state, true, err
	}

	hooks.ParseTargetFn = func(path string, state []string, target reflect.Type) (any, bool, error) {
		targetNode, err := node.GetNode(path)
		if err != nil {
			return nil, false, err
		}
		codec, ok := stateCodecOf(targetNode.ResolvableField)
		if !ok || !codec.SupportsStateType(target) {
			return nil, false, nil
		}
		value, err := codec.ParseState(state, flm.createFieldLevelContext(targetNode), target)
		return value, true, err
	}

	fieldCtx = flm.FormCtx.NewField(hooks, codecParameters)
	return fieldCtx, hooks
}

// stateCodecOf returns f's state codec, and false when it has none.
func stateCodecOf(f *field.AnyFormField) (*field.AnyStateCodec, bool) {
	if f == nil {
		return nil, false
	}
	codec := f.StateCodec()
	return codec, codec != nil
}

// checkSetValue returns an error when value, set on the field at node as the
// browser would send it, is one the field can't hold: a time field can't read
// it, it isn't the field's value type ("abc" for an Integer() input), or the
// model field the field saves to would refuse it on save.
func (flm *formLifecycle) checkSetValue(node *FormNode, value []string) error {
	if node.ResolvableField == nil {
		return nil
	}
	refuse := func(err error) error {
		return fmt.Errorf("Set: %s cannot hold %q: %w", node.FullPath, value, err)
	}
	ctx := flm.createFieldLevelContext(node)
	state := value
	codec, hasCodec := stateCodecOf(node.ResolvableField)
	if hasCodec {
		canonical, err := codec.StateFromBrowser(value, ctx)
		if err != nil {
			return refuse(err)
		}
		state = canonical
	}
	if checks, err := node.ResolvableField.CheckValueState(state, ctx); checks && err != nil {
		return refuse(err)
	}
	// A codec's state is not what the model decoder reads; the codec has
	// read it above.
	if !hasCodec {
		if _, err := formValuesToModel(appLocation(flm.FormCtx), flm.FormCtx.ModelType, url.Values{node.FullPath: state}); err != nil {
			return refuse(err)
		}
	}
	return nil
}

// resolveForm resolves a form. It will return all resolved fields and a status result struct
// resolveForm becomes the entry point
func (flm *formLifecycle) resolveForm() *field.FormResolutionResult {
	fieldsMap := make(map[string]field.IField)
	allPassed := true

	// We delegate the heavy lifting to a recursive function
	resolvedFields := flm.resolveNodes(flm.Form.Root.SubFields.Values(), &fieldsMap, &allPassed, false)

	result := &field.FormResolutionResult{
		Fields:              resolvedFields,
		FieldsMap:           fieldsMap,
		AllValidationPassed: allPassed,
	}
	flm.lockStoredKeys(result)
	flm.currentResults = result
	flm.resolvedGeneration = flm.State.Generation()
	return result
}

func (flm *formLifecycle) resolveFormReadOnly() *field.FormResolutionResult {
	var result *field.FormResolutionResult
	flm.withStateReadOnly(func() { result = flm.resolveForm() })
	return result
}

// resolveOnly resolves the fields at paths and the layouts around them, for a
// check that asks about no others, such as whether each can be changed. It
// writes nothing, and the lifecycle's last resolution of the whole form stays
// what it was.
func (flm *formLifecycle) resolveOnly(paths ...string) *field.FormResolutionResult {
	result := &field.FormResolutionResult{FieldsMap: make(map[string]field.IField)}
	flm.withStateReadOnly(func() {
		for _, path := range paths {
			if node := flm.FlatForm[path]; node != nil && result.FieldsMap[path] == nil {
				flm.resolveNodes([]*FormNode{node}, &result.FieldsMap, &result.AllValidationPassed, false)
			}
		}
		for _, path := range paths {
			for node := flm.FlatForm[path]; node != nil; node = node.ParentNode {
				if node.ResolvableField == nil || result.FieldsMap[node.FullPath] != nil {
					continue
				}
				if layout, _ := node.Resolve(flm.createFieldLevelContext(node)); layout != nil {
					result.FieldsMap[node.FullPath] = layout
				}
			}
		}
	})
	flm.lockStoredKeys(result)
	return result
}

func (flm *formLifecycle) withStateReadOnly(fn func()) {
	previous := flm.resolutionReadOnly
	flm.resolutionReadOnly = true
	defer func() { flm.resolutionReadOnly = previous }()
	flm.FormCtx.WithStateReadOnly(fn)
}

// resolveNodes handles the recursive step for any slice of fields. locked
// marks nodes under a hidden or disabled layout.
func (flm *formLifecycle) resolveNodes(nodes []*FormNode, fieldsMap *map[string]field.IField, allPassed *bool, locked bool) []field.IField {
	var resolved []field.IField

	for _, node := range nodes {
		fctx, hooks := flm.newFieldContext(node, true)
		if hooks.WillValidateBool {
			flm.activeValidations.Add(node.FullPath)
		}
		resolvedNode, failedValidation := node.Resolve(fctx)
		if hooks.WillValidateBool {
			flm.activeValidations.Delete(node.FullPath)
		}
		if resolvedNode == nil {
			// Its resolver failed, which fails the request: go on without it.
			continue
		}
		if hooks.FormatStateBool && hooks.RefusalFn == nil {
			formatFn := node.ResolvableField.FormatStateUsing()
			if formatFn == nil {
				logger.Warn("format state requested but no format function set for field %s", node.FullPath)
			} else {
				formattedValue, err := formatFn(resolvedNode.GetValue(), fctx)
				if err != nil {
					logger.Error("format state failed for field %s: %v", node.FullPath, err)
				} else {
					resolvedNode.SetValue(formattedValue)
				}
			}
		}

		// A hidden field, or one under a hidden or disabled layout, cannot be
		// seen or changed and a save keeps the record's value, so its rules
		// do not hold the form back. A repeater and its rows are saved whole
		// from the draft, which may hold a value refused while the field was
		// shown or editable, so their rules still count (disabled and
		// read-only row fields validate for the same reason).
		kept := (locked || resolvedNode.IsHidden()) && !flm.savedFromDraft(node.FullPath)
		if failedValidation && !kept {
			*allPassed = false
		}

		// If it's a layout, resolve its children recursively
		if layout, ok := resolvedNode.(field.IFormLayout); ok {
			// Resolve children of this specific layout
			childLocked := locked || layout.IsHidden() || layout.IsDisabled()
			childResolved := flm.resolveNodes(node.SubFields.Values(), fieldsMap, allPassed, childLocked)

			// A disabled layout disables everything nested beneath it. The
			// child subtree is already fully resolved at this point, so we can
			// recursively force-disable every descendant. This is done on the
			// per-request concretes (never the shared resolvables), so a
			// DisabledFn that resolves false on a later request is unaffected.
			if layout.IsDisabled() {
				disableFieldTree(childResolved)
			}

			layout.SetFields(childResolved)

			// Constrain each child's column span against THIS layout's own
			// grid (not the outer form's). This is also where ColumnSpanFull
			// resolves: a child whose span map was left empty by ColumnSpanFull
			// is expanded to the layout's full column count here. Without this,
			// such children fall through to col-span-1.
			constrainLayoutChildren(layout)
		}

		// Track the resolved node
		(*fieldsMap)[node.FullPath] = resolvedNode
		resolved = append(resolved, resolvedNode)
	}

	return resolved
}

// savedFromDraft reports whether a save takes the value at path from the
// draft whatever its field's state: a repeater and its rows are rebuilt
// whole from it (see currentFormModel).
func (flm *formLifecycle) savedFromDraft(path string) bool {
	if flm.State == nil {
		return false
	}
	for _, collection := range flm.State.Collections() {
		if path == collection.Path || strings.HasPrefix(path, collection.Path+"[") {
			return true
		}
	}
	return false
}

// keepsRecordValue reports whether a save leaves the field's value in the
// record as it is: the field is hidden, disabled, or read-only without
// Dehydrated. A repeater row added in the draft has no record value to keep
// and is saved whole all the same (see inAddedRow).
func (flm *formLifecycle) keepsRecordValue(node *FormNode, concrete field.IField) bool {
	return effectiveFieldHidden(flm, node, flm.currentResults) ||
		effectiveFieldDisabled(flm, node, flm.currentResults) ||
		(effectiveFieldReadOnly(flm, node, flm.currentResults) && !concrete.IsDehydrated())
}

// createsRecord reports whether the form's record is yet to be stored. A model
// from FillModel is one to start from when the form's driver has given it no
// key: any other may come from where the Action stores it again.
func (flm *formLifecycle) createsRecord() bool {
	if *flm.FormCtx.TargetID != "" {
		return false
	}
	if flm.FormHooks.FillModel == nil {
		return true
	}
	record, err := flm.FormCtx.Record()
	id := core.GetIDOf(record)
	return err == nil && flm.FormCtx.HasDriver() && (id == "" || id == core.ZeroIDOf(flm.FormCtx.ModelType))
}

// inAddedRow reports whether path lies in a repeater row that was added in
// the draft, rather than loaded from the record.
func (flm *formLifecycle) inAddedRow(path string) bool {
	for _, collection := range flm.State.Collections() {
		rest, found := strings.CutPrefix(path, collection.Path+"[")
		if !found {
			continue
		}
		indexText, _, _ := strings.Cut(rest, "]")
		index, err := strconv.Atoi(indexText)
		if err != nil || index < 0 || index >= len(collection.ItemIDs) {
			continue
		}
		_, stored := flm.State.ItemOrigin(collection.ItemIDs[index])
		return !stored
	}
	return false
}

// constrainLayoutChildren clamps every direct child of a layout to the
// layout's own grid column count and resolves ColumnSpanFull (empty span map)
// to that full count. Children of type IField satisfy fieldutil.HasColumnSpan
// via GetColumnSpan/SetColumnSpan.
func constrainLayoutChildren(layout field.IFormLayout) {
	gridCols := layout.GetGridColumns()
	for _, child := range layout.GetFields() {
		fieldutil.ConstrainColumnSpans(gridCols, child)
	}
}

// disableFieldTree force-disables every field in the slice and, for any field
// that is itself a layout, recurses into its (already-resolved) children. Used
// to propagate a disabled layout's state down through the whole subtree.
func disableFieldTree(fields []field.IField) {
	for _, f := range fields {
		f.SetDisabled(true)
		if layout, ok := f.(field.IFormLayout); ok {
			disableFieldTree(layout.GetFields())
		}
	}
}
