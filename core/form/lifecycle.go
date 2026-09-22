package form

import (
	"errors"
	"fmt"
	"mime/multipart"
	"net/url"
	"reflect"
	"sort"
	"strconv"
	"strings"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/fieldUtil"
	"github.com/iridiumgo/iridium/core/files"
	"github.com/iridiumgo/iridium/core/form/formConfig"
	"github.com/iridiumgo/iridium/core/form/options"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/notification"
)

// frameworkBookkeepingSuffixes lists key-suffix patterns that the
// framework's JS or templ layer emits for its own bookkeeping (repeater
// counts, drag-reorder permutations, etc.) and that have no corresponding
// model attribute — so they must be stripped before the gorilla/form
// decoder sees the data.
var frameworkBookkeepingSuffixes = []string{
	"._Count",  // Repeater card count
	".Order[]", // Repeater drag-reorder permutation
}

// frameworkBookkeepingKeys lists exact key matches for top-level
// framework bookkeeping that aren't suffix patterns.
var frameworkBookkeepingKeys = map[string]struct{}{
	"_touched":            {}, // form-level "user has interacted with this field" set
	confirmationFieldName: {}, // one-shot client confirmation marker
	recordObservedAtField: {}, // advisory record-change observation time
	recordInstanceIDField: {}, // advisory record-change origin identifier
}

// isFrameworkBookkeepingKey reports whether a form-data key is internal
// framework state (vs. a real model attribute).  Catches three classes:
//
//   - Layouts in the resolved field tree (FormTabs, FormFieldSet,
//     FormRepeater, FormCard, etc.).  These are structural — their
//     hidden inputs post under the layout's identifier with no model
//     attribute behind them.
//   - Tree-path-only keys (anything containing "::") — these are
//     internal addresses, never gorilla/form-shaped.
//   - Known repeater bookkeeping suffixes (._Count, .Order[]) and the
//     form-level _touched marker.  Belt-and-suspenders against the
//     allowed-fields filter missing one of them.
//
// Letting any of these reach gorilla risks the decoder mis-projecting
// an empty value onto a real model field (typically a slice), which
// panics with "index out of range [0] with length 0".
func isFrameworkBookkeepingKey[T core.Model](key string, flatForm map[string]*FormNode[T]) bool {
	if _, isReserved := frameworkBookkeepingKeys[key]; isReserved {
		return true
	}
	if strings.Contains(key, formConfig.NestedDelimiter) {
		return true
	}
	for _, suffix := range frameworkBookkeepingSuffixes {
		if strings.HasSuffix(key, suffix) {
			return true
		}
	}
	if node, ok := flatForm[key]; ok && node != nil && node.ResolvableField != nil {
		if _, isLayout := node.ResolvableField.(field.IFormFieldLayoutResolvable[T]); isLayout {
			return true
		}
	}
	return false
}

// MAX_SET_CHAIN_DEPTH is the maximum number of AfterStateUpdated callbacks that can be chained together.
// This is a safety mechanism.
const MAX_SET_CHAIN_DEPTH = 20

// FormLifecycleHooks defines all form-level lifecycle hooks. These hooks run sequentially and failures short-circuit the lifecycle.
// For example, your form's Action hook will never run if validation failed or any prior hooks returned errors.
// Not all hooks run on each request. A `save` or `action` request will run them all, but a `Live` request skips all action hooks
// instead just running the Fill & Validation hooks.
type FormLifecycleHooks[T core.Model] struct {
	defaultFill bool

	// Data Hooks //
	// Fill is an optional callback that will provide an inital source of values for the form parsing.
	// For example, when on an edit page, we need to provide some values to populate the values of our form by reading a model via a driver.
	// On a create page, we'd end up setting this to an empty set of url.Values since all fields should be null (baring any defaults the user set which is handled elsewhere)
	Fill      func(ctx *ctxForm.FormSubmit[T]) (url.Values, error)
	FillModel func(ctx *ctxForm.FormSubmit[T]) (*T, error)

	// Validation Hooks //
	// MutateFormDataBeforeValidation allows users to change the current values apart of the form's submission before they are validated
	MutateFormDataBeforeValidation func(data url.Values, ctx *ctxForm.FormSubmit[T]) error

	// Fill Hooks //
	// MutateFormDataBeforeFill allows users to change the current values apart of the form submission prior to validation & hydrating each field's values
	MutateFormDataBeforeFill func(data url.Values, ctx *ctxForm.FormSubmit[T]) error
	// AfterFill is a hook that allows users to take an action after all form fields have had their values inserted
	AfterFill func(ctx *ctxForm.FormSubmit[T]) error

	// Action Hooks //
	// BeforeAction is a hook that runs before running the form's Action callback.
	BeforeAction func(ctx *ctxForm.FormSubmit[T]) error
	// Action is the core action of the form after fields have been filled and validation has passed.
	// FormModel returns the effective form state, while Save persists it through the configured driver.
	Action func(ctx *ctxForm.FormSubmit[T]) error
	// AfterAction is a simple hook that runs after the form's Action has completed successfully.
	AfterAction func(ctx *ctxForm.FormSubmit[T]) error
}

func NewFormLifecycleHooks[T core.Model]() *FormLifecycleHooks[T] {
	xs := &FormLifecycleHooks[T]{
		defaultFill: true,
		Action: func(ctx *ctxForm.FormSubmit[T]) error {
			_, err := ctx.Save()
			return err
		},
	}
	xs.Fill = func(ctx *ctxForm.FormSubmit[T]) (url.Values, error) { return fillFromModel(xs, ctx) }

	return xs
}

func fillFromModel[T core.Model](hooks *FormLifecycleHooks[T], ctx *ctxForm.FormSubmit[T]) (url.Values, error) {
	if hooks.FillModel != nil {
		ctx.SetRecordResolver(func() (*T, error) {
			return hooks.FillModel(ctx)
		})
	}

	var err error
	targetModel, err := ctx.Record()
	if err != nil {
		return url.Values{}, err
	}
	if targetModel == nil {
		if hooks.FillModel == nil {
			if ctx.TargetID != "" {
				return url.Values{}, fmt.Errorf("model is nil for target %q", ctx.TargetID)
			}
			return url.Values{}, nil
		}
		targetModel, err = hooks.FillModel(ctx)
		if err != nil || targetModel == nil {
			return url.Values{}, errors.New("model is nil after using FillModel callback. Check your custom method")
		}
	}
	ctx.SetRecord(targetModel)
	data, err := ParseTypeToValues[T](targetModel)
	if err != nil {
		return url.Values{}, err
	}
	return data, nil
}

// FormLifecycleManager orchestrates the entire form lifecycle
type FormLifecycleManager[T core.Model] struct {
	Form                        *FormRoot[T]
	FlatForm                    map[string]*FormNode[T]
	FormHooks                   *FormLifecycleHooks[T]
	Data                        url.Values
	ValidationOptions           *options.FieldValidation
	FormCtx                     *ctxForm.FormSubmit[T]
	SuccessNotification         *notification.Notification
	SuccessNotificationDisabled bool
	// activeSets tracks the stack of fields currently being "Set" in a single AfterStateUpdated chain.
	// This is to prevent stack overflows from circular dependencies.
	activeSets collections.Set[string]
	// activeValidations tracks fields currently being resolved with validation.
	// Validating ctx.Get calls can point back to the same field, and should not
	// recursively validate that field forever.
	activeValidations collections.Set[string]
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

	preparedResults *field.FormResolutionResult
	preparedTouched collections.Set[string]
	currentResults  *field.FormResolutionResult
}

func NewFormLifecycleManager[T core.Model](
	definition *FormDefinitionConcrete[T],
	data url.Values,
	formSubmitContext *ctxForm.FormSubmit[T],
	validationOptions *options.FieldValidation,
) *FormLifecycleManager[T] {
	f := NewFormTree[T](definition.FieldsArr, formSubmitContext)

	// Perform component level value mutations. Used often with the file-uploader to convert a UUID to a path
	// for convienent access by the user

	flm := &FormLifecycleManager[T]{
		Form:                        f,
		FlatForm:                    f.FlattenNodes(),
		FormHooks:                   definition.FormHooksArr,
		FormCtx:                     formSubmitContext,
		ValidationOptions:           validationOptions,
		SuccessNotification:         definition.SuccessNotificationObj,
		SuccessNotificationDisabled: definition.SuccessNotificationDisabled,
		activeSets:                  collections.SetOf[string](),
		activeValidations:           collections.SetOf[string](),
		touchedFields:               collections.SetOf[string](),
		fieldFailures:               map[string][]string{},
	}
	flm.setData(data)

	// Wire Halt onto the form context so form-level hooks can abort the
	// lifecycle. Field contexts copy this FormSubmit (including the closure) in
	// createFieldLevelContext, so Halt works from field callbacks too — the
	// closure always targets this same manager.
	formSubmitContext.HaltFn = flm.halt
	formSubmitContext.ReplaceDataFn = flm.setData
	if definition.FormHooksArr.FillModel != nil {
		formSubmitContext.SetRecordResolver(func() (*T, error) {
			return definition.FormHooksArr.FillModel(formSubmitContext)
		})
	}
	formSubmitContext.SetFormModelResolver(flm.currentFormModel)

	return flm
}

func (flm *FormLifecycleManager[T]) setData(data url.Values) {
	if data == nil {
		data = make(url.Values)
	}
	flm.Data = data
	if flm.FormCtx != nil {
		flm.FormCtx.Data = data
	}
}

func (flm *FormLifecycleManager[T]) currentFormModel() (*T, error) {
	if flm.currentResults == nil {
		return nil, errors.New("form model is unavailable before the form has been resolved")
	}
	if !flm.currentResults.AllValidationPassed {
		return nil, errors.New("form model is unavailable while validation is failing")
	}

	allowedFields := flm.currentResults.GetValidFields()
	modelData := make(url.Values, len(flm.Data))
	for key, values := range flm.Data {
		if allowedFields.Contains(key) && !isFrameworkBookkeepingKey[T](key, flm.FlatForm) && len(values) > 0 {
			modelData[key] = append([]string(nil), values...)
		}
	}

	for path, node := range flm.FlatForm {
		state, exists := modelData[path]
		if !exists {
			continue
		}
		fieldCtx := flm.createFieldLevelContext(node)
		if codec, ok := node.ResolvableField.(field.IFieldStateCodec[T]); ok {
			converted, err := codec.StateForModel(state, fieldCtx)
			if err != nil {
				return nil, err
			}
			state = converted
		}
		if normalizer, ok := node.ResolvableField.(field.IFieldModelStateNormalizer[T]); ok {
			converted, err := normalizer.NormalizeStateForModel(state, fieldCtx)
			if err != nil {
				return nil, err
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
		return nil, err
	}
	if record != nil {
		recordData, err = ParseTypeToValues(record)
		if err != nil {
			return nil, err
		}
	}

	for path := range allowedFields {
		delete(recordData, path)
		if start := strings.Index(path, "["); start >= 0 && strings.HasSuffix(path, "]") {
			delete(recordData, path[:start])
		}
	}
	modelData = AutoBindArrays(allowedFields, modelData)
	for key, values := range modelData {
		recordData[key] = append([]string(nil), values...)
	}
	if idField := core.GetIDFieldName[T](); idField != "" && flm.FormCtx.TargetID != "" {
		recordData[idField] = []string{flm.FormCtx.TargetID}
	}

	return FormValuesToType[T](recordData)
}

// halt records a Halt(msg) request from a user callback and returns the
// resulting error so the callback can `return ctx.Halt(...)`. The first message
// wins; later calls are ignored so the original cause survives. The message is
// surfaced to the user as a danger notification immediately (rather than in the
// resolver) so the feedback fires regardless of how the stage unwinds.
func (flm *FormLifecycleManager[T]) halt(msg string) error {
	flm.halted = true
	if flm.haltErr == nil {
		flm.haltErr = &HaltError{Msg: msg}
		notification.New("Action failed").
			Danger().
			Description(msg).
			Send(flm.FormCtx)
	}
	return flm.haltErr
}

// checkHalt returns the recorded halt error (and logs it) when a callback has
// called ctx.Halt this request, else nil. Lifecycle stages call this after
// running user callbacks and return the error to short-circuit.
func (flm *FormLifecycleManager[T]) checkHalt() error {
	if flm.halted {
		logger.Error("form lifecycle halted by callback: %v", flm.haltErr)
		return flm.haltErr
	}
	return nil
}

func (flm *FormLifecycleManager[T]) RunLoadLifecycle() (*field.FormResolutionResult, error) {
	// Convert model-backed values into each field's display state before user
	// fill hooks run. Values written by those hooks are already form state and
	// must not be interpreted as storage-timezone values a second time.
	for path, node := range flm.FlatForm {
		if node == nil {
			continue
		}
		if codec, ok := node.ResolvableField.(field.IFieldStateCodec[T]); ok {
			currentState, exists := flm.Data[path]
			if exists {
				state, err := codec.StateForDisplay(currentState, flm.createFieldLevelContext(node))
				if err != nil {
					return nil, err
				}
				flm.Data[path] = state
			}
		}
	}

	if flm.FormHooks.MutateFormDataBeforeFill != nil {
		if err := flm.FormHooks.MutateFormDataBeforeFill(flm.Data, flm.FormCtx); err != nil {
			return nil, err
		}
	}

	// Resolve once before field mutators so they can observe defaults. Defaults
	// belong to the resolved field value until a mutator explicitly writes them
	// into form data; keeping that distinction preserves explicit empty input.
	resolved := flm.resolveForm()

	// Run field mutators after the form-level hook has finalized the fill data.
	for path, node := range flm.FlatForm {
		if node != nil {
			fieldCtx := flm.createFieldLevelContext(node)
			if fn := node.ResolvableField.GetMutateStateBeforeFill(); fn != nil {
				currentState, exists := flm.Data[path]
				resolvedField, resolvedOK := resolved.FieldsMap[path]
				if (!exists || currentState == nil) && resolvedOK {
					currentState = resolvedField.GetValue()
				}
				newState, err := fn(currentState, fieldCtx)
				if err != nil {
					return nil, err
				}
				// Same "don't register empty slices" guard as in
				// RunActionLifecycle — see that loop for the rationale.
				if len(newState) > 0 {
					flm.Data[path] = newState
				} else {
					delete(flm.Data, path)
				}
			}
		}
	}

	if err := flm.checkHalt(); err != nil {
		return nil, err
	}

	// Resolve the form
	results := flm.resolveForm()

	// Past this point results is rendered, so a halt returns it alongside the
	// error: the resolver re-renders the form (with the danger toast already
	// shown) instead of surfacing a 500.
	if err := flm.checkHalt(); err != nil {
		return results, err
	}

	if flm.FormHooks.AfterFill != nil {
		if err := flm.FormHooks.AfterFill(flm.FormCtx); err != nil {
			return nil, err
		}
	}

	if err := flm.checkHalt(); err != nil {
		return results, err
	}

	return results, nil
}

func (flm *FormLifecycleManager[T]) RunActionValidationLifecycle() (*field.FormResolutionResult, error) {
	return flm.runActionLifecycle(false)
}

func (flm *FormLifecycleManager[T]) RunPreparedActionLifecycle() (*field.FormResolutionResult, error) {
	if flm.preparedResults == nil {
		return nil, errors.New("form action lifecycle has not been prepared")
	}
	return flm.runPreparedActionLifecycle()
}

func (flm *FormLifecycleManager[T]) RunActionLifecycle() (*field.FormResolutionResult, error) {
	return flm.runActionLifecycle(true)
}

func (flm *FormLifecycleManager[T]) runActionLifecycle(runAction bool) (*field.FormResolutionResult, error) {
	if flm.FormHooks.MutateFormDataBeforeValidation != nil {
		if err := flm.FormHooks.MutateFormDataBeforeValidation(flm.Data, flm.FormCtx); err != nil {
			return nil, err
		}
	}

	// keep a list of _touched fields. During an action request, all fields must be marked as touched,
	// and therefore will revalidate after every request here-after.
	touched := collections.SetOf[string]()

	for path, node := range flm.FlatForm {
		if node == nil {
			continue
		}
		touched.Add(path)
		if fn := node.ResolvableField.GetMutateStateBeforeValidate(); fn != nil {
			fieldCtx := flm.createFieldLevelContext(node)
			newState, err := fn(flm.Data[path], fieldCtx)
			if err != nil {
				return nil, err
			}
			// Only register the field in form data if the hook produced
			// an actual value.
			if len(newState) > 0 {
				flm.Data[path] = newState
			} else {
				delete(flm.Data, path)
			}
		}
	}

	if err := flm.checkHalt(); err != nil {
		return nil, err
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

	// Clear the data of any field values that are not allowed based on resolution
	// This is a security measure to prevent crafty users guessing the struct type
	// and crafting a targeted form POST to attempt to update fields they shouldnt.
	allowedFields := results.GetValidFields()
	for key, _ := range flm.Data {
		if !allowedFields.Contains(key) {
			delete(flm.Data, key)
		}
	}

	// Strip framework-internal keys before the gorilla decoder sees the
	// data.  Three overlapping classes of bookkeeping are at risk of
	// leaking through:
	//
	//   1. Layout identifiers (the repeater's hidden live-trigger input,
	//      tab/fieldset/card containers, etc.).  These post under the
	//      layout's tree path with empty values and have no model
	//      attribute — letting them through panics gorilla when the
	//      corresponding model field is a slice.
	//   2. Tree-path-only keys (anything containing "::").  Tree paths
	//      use "::" as a separator; gorilla expects "." for nested
	//      paths and "[i]" for indices, so any "::" key has no chance
	//      of matching the model — but a malformed key with empty
	//      values can still trip the decoder's array-index access.
	//   3. Repeater bookkeeping suffixes ("._Count", ".Order[]") and
	//      the form-level "_touched" marker.  These are emitted by the
	//      JS / templ layer for the framework's own use and are never
	//      model attributes.  Belt-and-suspenders against the allowed-
	//      fields filter missing one of them.
	for key := range flm.Data {
		if isFrameworkBookkeepingKey[T](key, flm.FlatForm) {
			delete(flm.Data, key)
		}
	}

	// Re-attach the target record's ID after the allowed-fields filter (potentially) strips
	// it. This is a tad kludgy, but there can't be many other methods here.
	// We need to carry the ID of a record through to the driver layer if we want to update
	// the correct model, and if the user doesn't include a literal FormInput("ID") on their form
	// then it won't be present, and will default to 0, thus always updating the 0'th model.
	t := reflect.TypeFor[T]()
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	switch t.Kind() {
	case reflect.Struct:
		if idField := core.GetIDFieldName[T](); idField != "" && flm.FormCtx.TargetID != "" {
			flm.Data[idField] = []string{flm.FormCtx.TargetID}
		}
	}

	// Clear any length of zero values from the data to avoid some potential panics
	// ive seen with the form decorder and nil values
	for key, vals := range flm.Data {
		if len(vals) == 0 {
			delete(flm.Data, key)
		}
	}
	// Build the effective state now so malformed model data fails before any
	// action hook executes. Callbacks can rebuild it after changing ctx.Data.
	if _, err := flm.FormCtx.FormModel(); err != nil {
		return nil, err
	}
	flm.preparedResults = results
	flm.preparedTouched = touched
	if !runAction {
		results.TouchedFields = touched
		return results, nil
	}
	return flm.runPreparedActionLifecycle()
}

func (flm *FormLifecycleManager[T]) runPreparedActionLifecycle() (*field.FormResolutionResult, error) {
	results := flm.preparedResults

	if flm.FormHooks.BeforeAction != nil {
		if err := flm.FormHooks.BeforeAction(flm.FormCtx); err != nil {
			return nil, err
		}
	}

	if err := flm.checkHalt(); err != nil {
		return results, err
	}

	if flm.FormHooks.Action != nil {
		if err := flm.FormHooks.Action(flm.FormCtx); err != nil {
			return nil, err
		}
	}

	if err := flm.checkHalt(); err != nil {
		return results, err
	}

	if flm.FormHooks.AfterAction != nil {
		if err := flm.FormHooks.AfterAction(flm.FormCtx); err != nil {
			return nil, err
		}
	}

	if err := flm.checkHalt(); err != nil {
		return results, err
	}

	if !flm.SuccessNotificationDisabled {
		successNotification := flm.SuccessNotification
		if successNotification == nil {
			successNotification = getDefaultFormSuccessNotification()
		}
		if successNotification != nil {
			successNotification.Send(flm.FormCtx)
		}
	}

	// Attach a list of all fields, so that all are marked touched, and hence all must be validated now.
	results.TouchedFields = flm.preparedTouched

	return results, nil
}

// arrayEntry holds a single collected value for an array-style form field
// together with its explicit index so entries can be sorted before appending.
type arrayEntry struct {
	index int
	value string
}

// AutoBindArrays converts indexed form fields (e.g. larry[0], larry[1]) into a
// flat multi-value key (larry = ["a", "b"]) so the go-playground/form decoder
// maps them into a []string struct field.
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

		// Guard against blank submissions: if the browser didn't send this
		// field at all (or sent it with no values), treat it as absent rather
		// than panicking on a nil/empty slice.
		vals, ok := data[c]
		if !ok || len(vals) == 0 {
			delete(data, c)
			continue
		}

		fieldName := c[:start]
		groups[fieldName] = append(groups[fieldName], arrayEntry{index: idx, value: vals[0]})
		delete(data, c)
	}

	// Second pass: sort each group by its declared index so the resulting
	// slice respects larry[0] < larry[1] regardless of map iteration order.
	for fieldName, entries := range groups {
		sort.Slice(entries, func(i, j int) bool {
			return entries[i].index < entries[j].index
		})
		for _, e := range entries {
			data[fieldName] = append(data[fieldName], e.value)
		}
	}

	return data
}

func (flm *FormLifecycleManager[T]) RunLiveLifecycle(changedFieldPath string) (*field.FormResolutionResult, error) {
	// get the node being updated
	node, exists := flm.FlatForm[changedFieldPath]
	if !exists {
		return nil, errors.New("field not found")
	}
	if !node.ResolvableField.CanRunLiveCallback(flm.createFieldLevelContext(node)) {
		return nil, errors.New("live callback not permitted for field")
	}

	// Run After State Updated hook
	if hook := node.ResolvableField.GetAfterStateUpdated(); hook != nil {
		flm.touchedFields.Add(changedFieldPath)
		flm.activeSets.Add(changedFieldPath)
		fieldCtx := flm.createFieldLevelContext(node)

		f, err := flm.ResolveTarget(node.FullPath)
		if err != nil {
			// This is a field validation failure, not a hard server error. Render
			// the form back with messages visible and skip AfterStateUpdated.
			var validationErr *FieldValidationError
			if errors.As(err, &validationErr) {
				results := flm.resolveForm()
				results.TouchedFields = flm.touchedFields
				return results, nil
			}

			return nil, err
		}
		flm.Data[changedFieldPath] = f.GetValue()

		newState, err := hook(f.GetValue(), fieldCtx)
		if err != nil {
			return nil, err
		}
		flm.Data[changedFieldPath] = newState
	}

	if err := flm.checkHalt(); err != nil {
		return nil, err
	}

	// Resolve the final form post modification from AfterStateUpdated hooks
	results := flm.resolveForm()

	if err := flm.checkHalt(); err != nil {
		return results, err
	}

	// Keep the user-updated field in the form's _touched list for later requests.
	results.TouchedFields = flm.touchedFields

	return results, nil
}

func (flm *FormLifecycleManager[T]) RunFileUploadLifecycle(fileUploader *components.FileUploadConcrete, fileHeaders map[string][]*multipart.FileHeader) (uuid string, err error) {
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
	fctx := flm.createFieldLevelContext(targetedFieldNode)
	passed, err := fileUploader.Validate(fctx, metaFiles)
	if err != nil {
		return "", err
	}
	if !passed {
		return "", errors.New("File validation failed for field: " + fileUploader.GetFormName())
	}

	// Run the driver implementation
	uuid, err = fileUploader.Driver.Process(metaFiles, fileUploader.PathStr)
	if err != nil {
		return "", err
	}

	return uuid, nil
}

func (flm *FormLifecycleManager[T]) RunFileLoadLifecycle(fileUploader *components.FileUploadConcrete, uuid string, targetedPath string) (err error) {
	changedFieldPath := fileUploader.GetFormName()
	if _, ok := flm.FlatForm[fileUploader.GetFormName()]; !ok {
		return errors.New("No field found for file upload: " + changedFieldPath)
	}
	return fileUploader.Driver.Load(flm.FormCtx.Writer, flm.FormCtx.Request, uuid, targetedPath)
}

// ResolveTarget allows the form to resolve a single targeted field. This is useful for working with targeted parts of your form
// where the form does not require a full resolution. For example, resolving your file_upload resolvable component
// to handle file uploads.
func (flm *FormLifecycleManager[T]) ResolveTarget(name string) (field.IField, error) {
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

	fctx := flm.createFieldLevelContext(targetedFieldNode)
	resolved, failedValidation := targetedFieldNode.Resolve(fctx)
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

func (flm *FormLifecycleManager[T]) ResolveTargetNoValidation(name string) (field.IField, error) {
	targetedFieldNode, ok := flm.FlatForm[name]
	if !ok {
		return nil, errors.New(fmt.Sprintf("Unable to resolved targeted field %s apart of the current form", name))
	}
	validationOptions := flm.ValidationOptions
	flm.ValidationOptions = options.NewIgnoreAllFieldValidation()
	defer func() {
		flm.ValidationOptions = validationOptions
	}()

	fctx := flm.createFieldLevelContext(targetedFieldNode)
	resolved, _ := targetedFieldNode.Resolve(fctx)
	return resolved, nil
}

func (flm *FormLifecycleManager[T]) createFieldLevelContext(node *FormNode[T]) *ctxForm.Field[T] {
	requiresValidation := flm.ValidationOptions.RequiresValidation(node.FullPath)

	getArrFn := func(path string, validate bool) ([]string, error) {
		targetNode, err := node.GetNode(path)
		if err != nil {
			// A path that doesn't resolve to a field is a programmer error (a
			// typo, or a reference to a field that isn't on this form), not a
			// runtime condition. Assert so it panics in development and is
			// loudly logged (then degrades to the returned error) in production.
			logger.Assert("Get: no field found at path %q on form. Check the path string.", path)
			return []string{}, err
		}
		// Recursive Gets just return the current value (as in Gets directed at the parent component inside
		// one of its callbacks).
		if validate && flm.activeValidations.Contains(targetNode.FullPath) {
			return flm.Data[targetNode.FullPath], nil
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
		targetNode, err := node.GetNode(path)
		if err != nil {
			// Same rationale as getArrFn: an unresolvable Set path is a
			// programmer error — panic in dev, log + return the error in prod.
			logger.Assert("Set: no field found at path %q on form. Check the path string.", path)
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

		flm.activeSets.Add(targetNode.FullPath)
		defer func() {
			flm.activeSets.Delete(targetNode.FullPath)
		}()

		flm.Data[targetNode.FullPath] = value

		if targetNode.ResolvableField != nil {
			afterStateUpdatedFn := targetNode.ResolvableField.GetAfterStateUpdated()
			if afterStateUpdatedFn != nil {
				// Create a recursive context (allows relative pathing as a user jumps between nodes)
				targetCtx := flm.createFieldLevelContext(targetNode)
				updatedState, err := afterStateUpdatedFn(value, targetCtx)
				if err != nil {
					return err
				}
				flm.Data[targetNode.FullPath] = updatedState
			}
		}
		return nil
	}

	formSubmit := *flm.FormCtx
	formSubmit.Data = flm.Data
	formSubmit.ReplaceDataFn = flm.setData

	// 3. Return the Context using the closures above
	fieldCtx := &ctxForm.Field[T]{
		FormSubmit: formSubmit,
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
		GetArrFn:                 getArrFn,
		WillValidateBool:         requiresValidation,
		ValidateLockedFieldsBool: flm.validateLockedFields,
		// Fail records a validation message against THIS node's path on the
		// manager, so it survives the per-callback context rebuilds and is
		// merged into the field's validation result by RunFieldValidation.
		FailFn: func(msg string) {
			flm.fieldFailures[node.FullPath] = append(flm.fieldFailures[node.FullPath], msg)
		},
		PendingFailuresFn: func() []string {
			return flm.fieldFailures[node.FullPath]
		},
	}

	if codec, ok := node.ResolvableField.(field.IFieldStateCodec[T]); ok {
		fieldCtx.ParseStateFn = func(state []string, target reflect.Type) (any, bool, error) {
			if !codec.SupportsStateType(target) {
				return nil, false, nil
			}
			value, err := codec.ParseState(state, fieldCtx, target)
			return value, true, err
		}
		fieldCtx.SerializeStateFn = func(value any) ([]string, bool, error) {
			target := reflect.TypeOf(value)
			if !codec.SupportsStateType(target) {
				return nil, false, nil
			}
			state, err := codec.SerializeState(value, fieldCtx)
			return state, true, err
		}
	}

	fieldCtx.ParseTargetFn = func(path string, state []string, target reflect.Type) (any, bool, error) {
		targetNode, err := node.GetNode(path)
		if err != nil {
			return nil, false, err
		}
		codec, ok := targetNode.ResolvableField.(field.IFieldStateCodec[T])
		if !ok || !codec.SupportsStateType(target) {
			return nil, false, nil
		}
		value, err := codec.ParseState(state, flm.createFieldLevelContext(targetNode), target)
		return value, true, err
	}

	return fieldCtx
}

// resolveForm resolves a form. It will return all resolved fields and a status result struct
// resolveForm becomes the entry point
func (flm *FormLifecycleManager[T]) resolveForm() *field.FormResolutionResult {
	fieldsMap := make(map[string]field.IField)
	allPassed := true

	// We delegate the heavy lifting to a recursive function
	resolvedFields := flm.resolveNodes(flm.Form.Root.SubFields.Values(), &fieldsMap, &allPassed)

	result := &field.FormResolutionResult{
		Fields:              resolvedFields,
		FieldsMap:           fieldsMap,
		AllValidationPassed: allPassed,
	}
	flm.currentResults = result
	return result
}

// resolveNodes handles the recursive step for any slice of fields
func (flm *FormLifecycleManager[T]) resolveNodes(nodes []*FormNode[T], fieldsMap *map[string]field.IField, allPassed *bool) []field.IField {
	var resolved []field.IField

	for _, node := range nodes {
		fctx := flm.createFieldLevelContext(node)
		fctx.FormatStateBool = true
		if fctx.WillValidate() {
			flm.activeValidations.Add(node.FullPath)
		}
		resolvedNode, failedValidation := node.Resolve(fctx)
		if fctx.WillValidate() {
			flm.activeValidations.Delete(node.FullPath)
		}
		if fctx.ShouldFormatState() {
			formatFn := node.ResolvableField.GetFormatStateUsing()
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

		if failedValidation {
			*allPassed = false
		}

		// If it's a layout, resolve its children recursively
		if layout, ok := resolvedNode.(field.IFormLayout); ok {
			// Resolve children of this specific layout
			childResolved := flm.resolveNodes(node.SubFields.Values(), fieldsMap, allPassed)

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

// constrainLayoutChildren clamps every direct child of a layout to the
// layout's own grid column count and resolves ColumnSpanFull (empty span map)
// to that full count. Children of type IField satisfy fieldUtil.HasColumnSpan
// via GetColumnSpan/SetColumnSpan.
func constrainLayoutChildren(layout field.IFormLayout) {
	gridCols := layout.GetGridColumns()
	for _, child := range layout.GetFields() {
		fieldUtil.ConstrainColumnSpans(gridCols, child)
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
