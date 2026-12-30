package form

import (
	stdctx "context"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/context/ctxrules"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/fieldutil"
	"github.com/goiridium/iridium/core/files"
	util2 "github.com/goiridium/iridium/core/files/util"
	"github.com/goiridium/iridium/core/form/options"
	"github.com/goiridium/iridium/core/formstate"
	"github.com/goiridium/iridium/core/iridium/id"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/core/rules"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/network/helpers"
	"github.com/goiridium/iridium/network/sse"
)

// resolveAndStashFEID resolves this render's effective front-end id once and
// stashes it on the request context (ctxkeys.FEIDResolved) before the form
// lifecycle runs. The per-field live routes are generated mid-lifecycle and
// read that stashed value (see attributes.liveFEID) so a live update echoes the
// SAME id the form was rendered with — preserving any grouping prefix instead
// of collapsing to a bare host override. Returns the concrete FEIDable to embed
// in the rendered instance.
func resolveAndStashFEID(ctx *ctxform.Erased, v *formHandle) *id.FEIDable {
	feid := v.FEIDable.ResolveFEID(ctx.Base)
	if ctx.Base.Request != nil {
		ctx.Base.Request = ctx.Base.Request.WithContext(stdctx.WithValue(ctx.Base.Request.Context(), ctxkeys.FEIDResolved, feid))
	}
	return id.StaticFEIDable(feid)
}

func checkpointFEID(ctx *ctxform.Erased, v *formHandle) string {
	if ctx != nil && ctx.Base.Request != nil {
		if feid := id.SanitizeFEID(ctx.Base.Request.URL.Query().Get("feid")); feid != "" {
			return feid
		}
	}
	if v == nil || v.FEIDable == nil {
		return ""
	}
	if v.FEIDable.FEID.Resolver == nil && ctx != nil && ctx.Base.Request != nil {
		if override, ok := ctx.Base.Request.Context().Value(ctxkeys.FEIDOverride).(string); ok {
			if override = id.SanitizeFEID(override); override != "" {
				if v.FEIDable.Prefix != "" {
					return v.FEIDable.Prefix + "-" + override
				}
				return override
			}
		}
	}
	return id.SanitizeFEID(v.FEIDable.GetFEID())
}

func resolveRestoredFEID(ctx *ctxform.Erased, v *formHandle, state *formstate.State) (*id.FEIDable, error) {
	if ctx == nil || v == nil || v.FEIDable == nil || state == nil {
		return nil, formstate.NewFailure(formstate.FailureInvalid)
	}
	resolved := resolveAndStashFEID(ctx, v)
	if resolved.GetFEID() != state.Identity().FEID {
		return nil, formstate.NewFailure(formstate.FailureInvalid)
	}
	return resolved, nil
}

// errActionFilesRefused reports a save that brings in an upload its field's
// rules refuse. The refusal is recorded on the field, so the form is shown
// again with the message.
var errActionFilesRefused = errors.New("an upload the save claims is refused by its field's rules")

type actionFilePromotion struct {
	uploader *fields.FileUploadConcrete
	fileID   string
	path     string
	// file and node are set on a pending upload the save promotes.
	file *files.FileReadData
	node *FormNode
}

// checkPromotedStorage holds the files a save promotes to each field's
// storage directory limit. Every upload was checked against the directory as
// it was then, and other drafts may have filled it since, so the limit counts
// the directory now and every file this save adds to it.
func checkPromotedStorage(flm *formLifecycle, planned []actionFilePromotion, stored map[string]map[string]*files.FileReadData) error {
	incoming := make(map[string][]rules.FileRuleData)
	for _, item := range planned {
		if item.file != nil {
			incoming[item.path] = append(incoming[item.path], item.file)
		}
	}
	checked := make(map[*fields.FileUploadConcrete]bool)
	for _, item := range planned {
		limit := item.uploader.MaxStorageDirSizeBytesInt
		if item.file == nil || item.node == nil || limit <= 0 || checked[item.uploader] {
			continue
		}
		checked[item.uploader] = true
		directory := make([]rules.FileRuleData, 0, len(stored[item.path])+len(incoming[item.path]))
		for _, file := range stored[item.path] {
			directory = append(directory, file)
		}
		directory = append(directory, incoming[item.path]...)
		ruleCtx, ok := flm.createFieldLevelContext(item.node).(ctxrules.ICtxRule)
		if !ok {
			return errors.New("file upload field has no rule context")
		}
		if err := rules.MaxDirSizeBytes(limit).ValidationCallback(ruleCtx, directory); err != nil {
			var invalid *rules.ValidationError
			if errors.As(err, &invalid) {
				return flm.halt(invalid.Error())
			}
			return err
		}
	}
	return nil
}

// prepareActionFileReferences validates every file reference against the
// current resolved field graph before the action callback can call Save. Only
// references in the authenticated draft namespace are promoted; existing
// stored references must already belong to the current record at that field.
// The returned undo function removes the promoted files again when the action
// fails without having saved.
func prepareActionFileReferences(ctx *ctxform.Erased, lifecycleManager *formLifecycle) (func(), error) {
	if ctx == nil || lifecycleManager == nil || lifecycleManager.State == nil || lifecycleManager.currentResults == nil {
		return nil, formstate.NewFailure(formstate.FailureInvalid)
	}

	owner := lifecycleManager.State.Identity().DraftID
	if owner == "" {
		return nil, formstate.NewFailure(formstate.FailureInvalid)
	}
	reqCtx := requestContext(ctx.Base)

	// The record's stored files as loaded, so the files the submission drops
	// can be deleted once the saved record no longer references them.
	var recordValues map[string][]string
	if record, err := ctx.Record(); err == nil && record != nil {
		recordValues, _ = parseModelToValues(appLocation(ctx), record)
	}
	dropped := make([]actionFilePromotion, 0)

	planned := make([]actionFilePromotion, 0)
	plannedKeys := make(map[string]struct{})
	storedByPath := make(map[string]map[string]*files.FileReadData)
	refused := false
	result := lifecycleManager.currentResults
	for path, resolved := range result.FieldsMap {
		uploader, ok := resolved.(*fields.FileUploadConcrete)
		if !ok || uploader == nil || uploader.Driver == nil {
			continue
		}

		statePath, ok := statePathForControl(lifecycleManager.State, path)
		if !ok {
			statePath, ok = statePathForControl(lifecycleManager.State, uploader.GetFormName())
		}
		if !ok {
			continue
		}
		value, present := lifecycleManager.State.Get(statePath)
		if !present {
			continue
		}
		if value.IsInvalid() {
			return nil, formstate.NewFailure(formstate.FailureInvalid)
		}
		node := lifecycleManager.FlatForm[path]
		if node == nil {
			node = lifecycleManager.FlatForm[statePath]
		}
		// The record keeps its files in a field the save doesn't write. The
		// draft can still hold others: an upload that came before the change
		// that hid or locked the field.
		if node != nil && lifecycleManager.keepsRecordValue(node, resolved) && !lifecycleManager.inAddedRow(statePath) {
			continue
		}
		kept := make(map[string]struct{}, len(value.Values()))
		for _, fileID := range value.Values() {
			kept[fileID] = struct{}{}
		}
		var droppedHere []actionFilePromotion
		for _, fileID := range recordValues[uploader.GetFormName()] {
			if _, ok := kept[fileID]; fileID != "" && !ok {
				droppedHere = append(droppedHere, actionFilePromotion{uploader: uploader, fileID: fileID, path: uploader.PathStr})
			}
		}
		// A field that isn't deletable keeps its stored files; the uploader
		// offers no remove, so a submission without one is refused. A
		// reference to a file that has left storage can still be cleared.
		if !uploader.DeletableBool && len(droppedHere) > 0 {
			droppedIDs := make([]string, 0, len(droppedHere))
			for _, item := range droppedHere {
				droppedIDs = append(droppedIDs, item.fileID)
			}
			stored, err := files.StoredFiles(reqCtx, uploader.Driver, uploader.PathStr, droppedIDs...)
			if err != nil {
				return nil, err
			}
			for _, item := range droppedHere {
				if _, exists := stored[item.fileID]; exists {
					return nil, formstate.NewFailure(formstate.FailureInvalid)
				}
			}
		}
		dropped = append(dropped, droppedHere...)
		if !value.IsPresent() || len(value.Values()) == 0 {
			continue
		}

		// The submitted files are looked up one at a time; a limit on the
		// whole directory's size needs its listing.
		var stored map[string]*files.FileReadData
		var err error
		if uploader.MaxStorageDirSizeBytesInt > 0 {
			stored, err = uploader.Driver.ListStorageFiles(reqCtx, uploader.PathStr)
			if err == nil {
				storedByPath[uploader.PathStr] = stored
			}
		} else {
			stored, err = files.StoredFiles(reqCtx, uploader.Driver, uploader.PathStr, value.Values()...)
		}
		if err != nil {
			return nil, err
		}
		var temporary map[string]*files.FileReadData
		temporaryLoaded := false
		var claimed []rules.FileRuleData
		var referenced []rules.FileRuleData
		seen := make(map[string]struct{}, len(value.Values()))

		for _, fileID := range value.Values() {
			if fileID == "" {
				continue
			}
			if !util2.ValidateFilenameOnly(fileID) {
				return nil, formstate.NewFailure(formstate.FailureInvalid)
			}
			_, repeated := seen[fileID]
			seen[fileID] = struct{}{}
			if file, exists := stored[fileID]; exists {
				if !fileReferenceOwnedByRecord(ctx, uploader.GetFormName(), fileID) {
					return nil, formstate.NewFailure(formstate.FailureInvalid)
				}
				if file != nil && !repeated {
					referenced = append(referenced, file)
				}
				continue
			}
			// The record's own reference to a file that has left storage is
			// kept as it is, so the record can still be saved. While the
			// uploader still shows the file the user can remove it (the
			// upload route accepts that removal), and the save then clears
			// the reference. Any other missing id is refused.
			if fileReferenceOwnedByRecord(ctx, uploader.GetFormName(), fileID) {
				continue
			}
			if node == nil {
				return nil, formstate.NewFailure(formstate.FailureInvalid)
			}
			if !temporaryLoaded {
				temporary, err = uploader.Driver.ListTempFiles(reqCtx, uploader.PathStr, owner)
				if err != nil {
					return nil, err
				}
				temporaryLoaded = true
			}
			upload, exists := temporary[fileID]
			if !exists {
				return nil, formstate.NewFailure(formstate.FailureInvalid)
			}
			// The upload route sees the extension in lower case.
			if upload != nil {
				lowered := *upload
				lowered.Extension = strings.ToLower(lowered.Extension)
				claimed = append(claimed, &lowered)
				if !repeated {
					referenced = append(referenced, &lowered)
				}
			}

			key := uploader.PathStr + "\x00" + fileID
			if _, exists := plannedKeys[key]; exists {
				continue
			}
			plannedKeys[key] = struct{}{}
			planned = append(planned, actionFilePromotion{
				uploader: uploader,
				fileID:   fileID,
				path:     uploader.PathStr,
				file:     temporary[fileID],
				node:     node,
			})
		}

		// Each upload was checked against the limits of the field and form
		// it was sent to, and against the files of that moment; this field's
		// limits for the submitted form and the files it saves decide. The
		// stored files of a field the user can't change stay as they are.
		locked := node == nil || effectiveFieldHidden(lifecycleManager, node, result) ||
			fieldLocked(lifecycleManager, node, result)
		if node != nil && (!locked || len(claimed) > 0) {
			fieldCtx, ok := lifecycleManager.createFieldLevelContext(node).(ctxrules.ICtxRule)
			if !ok {
				return nil, formstate.NewFailure(formstate.FailureInvalid)
			}
			if err := uploader.ValidateSave(fieldCtx, claimed, referenced); err != nil {
				var invalid *rules.ValidationError
				if !errors.As(err, &invalid) {
					return nil, err
				}
				lifecycleManager.fieldFailures[node.FullPath] = append(lifecycleManager.fieldFailures[node.FullPath], invalid.Message)
				refused = true
			}
		}
	}
	if refused {
		return nil, errActionFilesRefused
	}
	if err := checkPromotedStorage(lifecycleManager, planned, storedByPath); err != nil {
		return nil, err
	}

	promoted := make([]actionFilePromotion, 0, len(planned))
	for _, item := range planned {
		err := item.uploader.Driver.MoveProcessed(reqCtx, item.fileID, item.path, owner)
		if errors.Is(err, files.ErrAlreadyStored) {
			// Another submission of this draft stored it, and its record may
			// reference it: this save must never delete it.
			continue
		}
		if err != nil {
			for index := len(promoted) - 1; index >= 0; index-- {
				previous := promoted[index]
				if cleanupErr := previous.uploader.Driver.Delete(reqCtx, previous.fileID, previous.path); cleanupErr != nil {
					logger.Error("file promotion cleanup failed: " + cleanupErr.Error())
				}
			}
			return nil, err
		}
		promoted = append(promoted, item)
	}

	// A dropped file is deleted only when the record the action leaves no
	// longer references it: an action that did not store the record keeps
	// it (a leak, never a record pointing at a missing file).
	lifecycleManager.actionPreparationCommit = func() {
		if len(dropped) == 0 {
			return
		}
		// An action may store the record through its own code, so the
		// request's copy can still be the record as loaded: read it again,
		// once. If it can't be read, every dropped file is kept.
		if record, err := ctx.Record(); err == nil && record != nil {
			if _, err := ctx.RefreshRecord(); err != nil {
				logger.Error("removed file cleanup: the record could not be read again, its removed files are kept: " + err.Error())
				return
			}
		}
		for _, item := range dropped {
			if recordReferencesFile(ctx, item.fileID) {
				continue
			}
			if err := item.uploader.Driver.Delete(reqCtx, item.fileID, item.path); err != nil {
				logger.Error("removed file cleanup failed: " + err.Error())
			}
		}
	}

	return func() {
		for index := len(promoted) - 1; index >= 0; index-- {
			item := promoted[index]
			if err := item.uploader.Driver.Delete(reqCtx, item.fileID, item.path); err != nil {
				logger.Error("file promotion cleanup failed: " + err.Error())
			}
		}
	}, nil
}

// refusesSubmissions reports whether the form takes no live update or
// submit: it is disabled, or its operation is a view, which renders every
// field disabled and no submit button. A view can share its definition, and
// its Action, with the edit page, so the server refuses it, not only the
// page.
func refusesSubmissions(definition *anyFormDefinition) bool {
	return definition.DisabledBool || definition.OperationStr == enum.FormOperationView.String()
}

func resolveFormDefinitionReadOnly(ctx *ctxform.Erased, v *formHandle) *anyFormDefinition {
	var definition *anyFormDefinition
	ctx.WithStateReadOnly(func() {
		definition = v.resolveDefinition(ctx)
	})
	return definition
}

// createdRecordOutsideRoute reports whether this request was a create whose
// save moved the draft to a new record that the form's route cannot address
// (the route has no record parameter, or what it names isn't this form's
// record), so the draft cannot continue there.
func createdRecordOutsideRoute(ctx *ctxform.Erased) bool {
	return *ctx.Operation == enum.FormOperationCreate.String() &&
		*ctx.TargetID != "" &&
		(*ctx.CreatesRecord || ctx.Base.Request.PathValue(*ctx.RecordParamStr) == "")
}

func hasNavigationResponse(header http.Header) bool {
	return header.Get("HX-Location") != "" ||
		header.Get("HX-Redirect") != "" ||
		header.Get("Location") != ""
}

// markHaltResponse marks a response to a request a callback stopped with
// ctx.Halt, so a client can tell a halted submit from a validation failure:
// both answer 422 with X-Iridium-Validation, which the client needs to swap
// the form back in. Call it before the status is written.
func markHaltResponse(ctx *ctxform.Erased) {
	if ctx == nil || ctx.Base == nil || ctx.Base.Writer == nil {
		return
	}
	ctx.Base.Writer.Header().Set("X-Iridium-Halt", "true")
}

func markValidationResponse(ctx *ctxform.Erased) {
	if ctx.Base.Writer == nil {
		return
	}

	ctx.Base.Writer.Header().Set("X-Iridium-Validation", "true")
	ctx.Base.Writer.WriteHeader(http.StatusUnprocessableEntity)
}

func newFormSubmitContext[T core.Model](
	w http.ResponseWriter,
	r *http.Request,
	v *FormResolvable[T],
	loadRecord bool,
) (*ctxform.FormSubmit[T], error) {
	var (
		dr  driver.IDriver[T]
		err error
	)
	if loadRecord {
		dr, err = v.FormDefinition.ModelDriver.Resolve(ctxdriver.NewResolveContext(w, r))
		if err != nil {
			return nil, err
		}
	}
	op := v.FormDefinition.OperationStr.GetStatic()
	if loadRecord && v.FormDefinition.OperationStr.Resolver != nil {
		op = v.FormDefinition.OperationStr.Get(new(ctxbase.NewContext(r, w)))
	}
	creates := op == enum.FormOperationCreate.String()
	if op == "" {
		if !loadRecord && v.FormDefinition.OperationStr.Resolver != nil {
			// The operation is authenticated from the checkpoint header before
			// the current dynamic definition is resolved.
			op = ""
		} else {
			op = enum.FormOperationCreate.String()
		}
	}
	relationships := tools.MapStrKeysArr(v.FormDefinition.FieldRelationships)
	targetID := r.PathValue(v.RecordParamStr)

	var model *T
	fillModel := v.FormDefinition.FormHooksArr.FillModel
	if creates {
		// On a row's action the route names the row, whose ID may be another
		// record's in the form's own table.
		targetID = ""
	} else if loadRecord && fillModel == nil {
		model, targetID, err = driver.GetModelFromRequest(r, v.RecordParamStr, dr, relationships...)
		if err != nil {
			return nil, err
		}
	}

	ctx := ctxform.NewFormSubmitContextWithTargetID[T](r, w, model, op, targetID, dr, relationships...)
	ctx.RecordParamStr = v.RecordParamStr
	ctx.FieldIDPrefixStr = v.FieldIDPrefixStr
	*ctxform.Erase(ctx).CreatesRecord = creates
	ctx.SetState(formstate.NewWithIdentity(formstate.Identity{Operation: op, RecordID: targetID}))
	if fillModel != nil {
		ctx.SetRecordResolver(func() (*T, error) {
			return fillModel(ctx)
		})
	}
	return ctx, nil
}

func RegisterFormResolver[T core.Model]() {
	registerFormResolverOnce[*FormResolvable[T]](func() {
		registerFormResolver[T]()
	})
}

func registerFormResolver[T core.Model]() {
	registry.RegisterContextFactory[*FormResolvable[T], *ctxform.FormSubmit[T]](
		resolvers.FormResolverFill,
		func(w http.ResponseWriter, r *http.Request, v *FormResolvable[T]) (*ctxform.FormSubmit[T], error) {
			return newFormSubmitContext(w, r, v, true)
		},
	)
	registry.RegisterContextFactory[*FormResolvable[T], *ctxform.FormSubmit[T]](
		resolvers.FormResolverLive,
		func(w http.ResponseWriter, r *http.Request, v *FormResolvable[T]) (*ctxform.FormSubmit[T], error) {
			return newFormSubmitContext(w, r, v, false)
		},
	)
	registry.RegisterContextFactory[*FormResolvable[T], *ctxform.FormSubmit[T]](
		resolvers.FormResolverRefresh,
		func(w http.ResponseWriter, r *http.Request, v *FormResolvable[T]) (*ctxform.FormSubmit[T], error) {
			return newFormSubmitContext(w, r, v, false)
		},
	)
	registry.RegisterContextFactory[*FormResolvable[T], *ctxform.FormSubmit[T]](
		resolvers.FormResolverAction,
		func(w http.ResponseWriter, r *http.Request, v *FormResolvable[T]) (*ctxform.FormSubmit[T], error) {
			return newFormSubmitContext(w, r, v, false)
		},
	)

	// Main form render
	registry.RegisterContextResolver[*FormResolvable[T], *FormConcrete, *ctxform.FormSubmit[T]](
		resolvers.FormResolverFill,
		func(ctx *ctxform.FormSubmit[T], v *FormResolvable[T]) (*FormConcrete, error) {
			return resolveFormFill(ctxform.Erase(ctx), handleOf(v))
		},
	)

	// Draft-preserving self-refresh. This is used by advisory record changes
	// and other form-local refreshes; it never refills from the persisted
	// record and therefore cannot erase an accepted dirty draft.
	registry.RegisterContextResolver[*FormResolvable[T], *FormConcrete, *ctxform.FormSubmit[T]](
		resolvers.FormResolverRefresh,
		func(ctx *ctxform.FormSubmit[T], v *FormResolvable[T]) (*FormConcrete, error) {
			return resolveFormRefresh(ctxform.Erase(ctx), handleOf(v))
		},
	)

	// Live handler
	registry.RegisterContextResolver[*FormResolvable[T], *FormConcrete, *ctxform.FormSubmit[T]](
		resolvers.FormResolverLive,
		func(ctx *ctxform.FormSubmit[T], v *FormResolvable[T]) (*FormConcrete, error) {
			return resolveFormLive(ctxform.Erase(ctx), handleOf(v))
		},
	)

	// Action submit
	registry.RegisterContextResolver[*FormResolvable[T], *FormConcrete, *ctxform.FormSubmit[T]](
		resolvers.FormResolverAction,
		func(ctx *ctxform.FormSubmit[T], v *FormResolvable[T]) (*FormConcrete, error) {
			return resolveFormAction(ctxform.Erase(ctx), handleOf(v))
		},
	)

	registry.RegisterContextResolver[*FormDefinitionResolvable[T], *FormDefinitionConcrete[T], *ctxform.FormSubmit[T]](
		resolvers.FormDefinitionResolver, func(ctx *ctxform.FormSubmit[T], v *FormDefinitionResolvable[T]) (*FormDefinitionConcrete[T], error) {
			if v.WarnOnRecordChangeBool && !v.HasExplicitFEIDBool {
				return nil, errors.New("WarnOnRecordChange requires an explicit FEID")
			}
			modelDriver := ctx.Driver
			var err error
			if modelDriver == nil {
				modelDriver, err = v.ModelDriver.Resolve(&ctxdriver.Resolve{Context: ctx.Context})
				if err != nil {
					return nil, err
				}
			}
			// Dynamic driver resolution is part of the current authorized
			// definition. Non-initial requests reach this point only after their
			// checkpoint has been authenticated, and field configuration callbacks
			// can now load the current record through the selected driver.
			ctx.Driver = modelDriver
			fields, fieldsMap := v.resolveFieldsAndMap(ctx)
			operation := v.OperationStr.Get(&ctx.Context)
			if operation == "" {
				operation = enum.FormOperationCreate.String()
			}
			r := &FormDefinitionConcrete[T]{
				FormDefinitionSettings: resolveDefinitionSettings(ctx, &v.definitionOptions, v.Actionable, operation),
				FieldsArr:              fields,
				FieldsMap:              fieldsMap,
				FormHooksArr:           v.FormHooksArr,
				ModelDriver:            modelDriver,
			}
			// Disable all fields if form is disabled
			if r.DisabledBool {
				for _, f := range r.FieldsMap {
					field.Disable(f)
				}
			}

			return r, nil
		},
	)
}

func resolveFormFill(ctx *ctxform.Erased, v *formHandle) (*FormConcrete, error) {
	record, err := ctx.Record()
	if err != nil {
		return nil, err
	}
	if record == nil && v.hasFillModel() {
		return nil, errors.New("model is nil after using FillModel callback")
	}
	initialValues := url.Values{}
	if record != nil {
		initialValues, err = parseModelToValues(appLocation(ctx), record)
		if err != nil {
			return nil, err
		}
	}
	state := formstate.NewWithIdentity(formstate.Identity{Operation: *ctx.Operation, RecordID: *ctx.TargetID})
	ctx.SetState(state)
	// A new create form has no record, so its fields start empty. A record,
	// loaded from the route or by FillModel, shows as it is, zeros included,
	// whatever the operation: a field it wants empty is a nil pointer or an
	// empty value.
	if err := ctx.ReplaceState(initialValuesToState(initialValues)); err != nil {
		return nil, err
	}

	// Resolve form instance
	formDefinition := resolveFormDefinitionReadOnly(ctx, v)

	// Resolve the feid once and stash it before the lifecycle runs so the
	// fields' live routes echo the same id (see resolveAndStashFEID).
	feIDable := resolveAndStashFEID(ctx, v)
	recordMetadata := resolveRecordChangeMetadata(ctx)

	lifecycleManager := newFormLifecycle(
		formDefinition, ctx, options.NewIgnoreAllFieldValidation(), state,
	)
	lifecycleManager.setDefinitionResolver(func() *anyFormDefinition {
		return resolveFormDefinitionReadOnly(ctx, v)
	})
	lifecycleManager.markStateCanonical()
	if err := lifecycleManager.RetainDeclaredState(); err != nil {
		return nil, err
	}
	if err := lifecycleManager.CanonicalizeModelState(); err != nil {
		return nil, err
	}

	result, err := lifecycleManager.RunLoadLifecycle()

	if err != nil {
		// A Halt is a soft, operational abort: ctx.Halt already showed
		// the user a danger toast. Re-render the (resolved) form rather
		// than bubbling a 500 into the HTMX target. Any other error is a
		// genuine internal failure and still bubbles.
		var he *HaltError
		if !errors.As(err, &he) || result == nil {
			return nil, err
		}
		markHaltResponse(ctx)
	}
	if lifecycleManager.definition != nil {
		formDefinition = lifecycleManager.definition
	}

	submitVisible := formDefinition.OperationStr != enum.FormOperationView.String()

	actionRoute, liveRoute, dataRoute, err := v.ResolveSlugs(ctx.Custom)
	if err != nil {
		return nil, err
	}

	// Get Slugs

	// Bound the field's columns to the grid's max columns
	for _, field := range result.Fields {
		fieldutil.ConstrainColumnSpans(formDefinition.GridColumnsMap, field)
	}
	concrete := withResolvedRecordChangeMetadata(&FormConcrete{
		FEIDable:                 feIDable,
		FieldsArr:                result.Fields,
		ActionRouteStr:           actionRoute,
		LiveRouteStr:             liveRoute,
		DataRouteStr:             dataRoute,
		SubmitVisibleBool:        submitVisible,
		GridColumnsMap:           formDefinition.GridColumnsMap,
		DisabledBool:             formDefinition.DisabledBool,
		CardBool:                 formDefinition.CardBool,
		HideFooterBool:           formDefinition.HideFooterBool,
		ModalHeaderObj:           v.modalHeaderFor(ctx.Base.Request),
		SubmitLabelStr:           v.resolveSubmitLabelFor(ctx.Base.Request, formDefinition.SubmitLabelStr),
		SubmitTooltipStr:         v.resolveSubmitTooltip(formDefinition.SubmitTooltipStr),
		SubmitButtonComponent:    formDefinition.SubmitButtonComponent,
		RequiresConfirmationBool: formDefinition.RequiresConfirmationBool,
		ConfirmationTitleStr:     formDefinition.ConfirmationTitleStr,
		ConfirmationMessageStr:   formDefinition.ConfirmationMessageStr,
		WarnOnUnsavedChangesBool: formDefinition.WarnOnUnsavedChangesBool,
	}, recordMetadata)
	return attachFormState(ctx, v, lifecycleManager, result, feIDable.GetFEID(), concrete, false, nil)
}

func resolveFormRefresh(ctx *ctxform.Erased, v *formHandle) (*FormConcrete, error) {
	data, err := helpers.GetFormData(ctx.Base.Request)
	if err != nil {
		return nil, err
	}
	candidateFEID := checkpointFEID(ctx, v)
	candidateState, formDefinition, changedPaths, err := prepareStatefulSubmission(ctx, v, data, candidateFEID, false)
	if err != nil {
		return nil, err
	}
	feIDable, err := resolveRestoredFEID(ctx, v, candidateState)
	if err != nil {
		return nil, err
	}
	// A form that became disabled while open (the record was locked
	// meanwhile) re-renders disabled; its fields refuse further edits.
	// The fields the user changed or touched are validated, as a live update
	// validates them, so a refresh keeps the errors a refused save showed.
	lifecycleManager := newFormLifecycle(
		formDefinition, ctx, options.NewCustomFieldValidation(append(changedPaths, data.Meta.Touched...)...), candidateState,
	)
	lifecycleManager.setDefinitionResolver(func() *anyFormDefinition {
		return resolveFormDefinitionReadOnly(ctx, v)
	})
	lifecycleManager.markStateCanonical()
	// Fields render their display values, as on every other route: a
	// time field's canonical state is not what its picker shows or
	// sends back.
	if err := lifecycleManager.syncDisplayValues(); err != nil {
		return nil, err
	}
	results := lifecycleManager.resolveForm()
	if !results.AllValidationPassed {
		markValidationResponse(ctx)
	}

	actionRoute, liveRoute, dataRoute, err := v.ResolveSlugs(ctx.Custom)
	if err != nil {
		return nil, err
	}
	for _, resolvedField := range results.Fields {
		fieldutil.ConstrainColumnSpans(formDefinition.GridColumnsMap, resolvedField)
	}
	recordMetadata := resolveRecordChangeMetadata(ctx)
	concrete := withResolvedRecordChangeMetadata(&FormConcrete{
		FEIDable:                 feIDable,
		FieldsArr:                results.Fields,
		ActionRouteStr:           actionRoute,
		LiveRouteStr:             liveRoute,
		DataRouteStr:             dataRoute,
		SubmitVisibleBool:        formDefinition.OperationStr != enum.FormOperationView.String(),
		GridColumnsMap:           formDefinition.GridColumnsMap,
		DisabledBool:             formDefinition.DisabledBool,
		CardBool:                 formDefinition.CardBool,
		HideFooterBool:           formDefinition.HideFooterBool,
		ModalHeaderObj:           v.modalHeaderFor(ctx.Base.Request),
		SubmitLabelStr:           v.resolveSubmitLabelFor(ctx.Base.Request, formDefinition.SubmitLabelStr),
		SubmitTooltipStr:         v.resolveSubmitTooltip(formDefinition.SubmitTooltipStr),
		SubmitButtonComponent:    formDefinition.SubmitButtonComponent,
		RequiresConfirmationBool: formDefinition.RequiresConfirmationBool,
		ConfirmationTitleStr:     formDefinition.ConfirmationTitleStr,
		ConfirmationMessageStr:   formDefinition.ConfirmationMessageStr,
		WarnOnUnsavedChangesBool: formDefinition.WarnOnUnsavedChangesBool,
	}, recordMetadata)
	return attachFormState(ctx, v, lifecycleManager, results, feIDable.GetFEID(), concrete, false, nil)
}

func resolveFormLive(ctx *ctxform.Erased, v *formHandle) (*FormConcrete, error) {
	data, err := helpers.GetFormData(ctx.Base.Request)
	if err != nil {
		return nil, err
	}

	// Obtain only non-callback FEID binding hints before opening the
	// checkpoint. Dynamic FEID resolution runs after authentication; the
	// FEID is never a substitute for route, session, user, or record
	// authorization.
	candidateFEID := checkpointFEID(ctx, v)
	candidateState, formDefinition, changedPaths, err := prepareStatefulSubmission(ctx, v, data, candidateFEID, false)
	if err != nil {
		return nil, err
	}
	diagnostic := formStateDiagnosticFor(ctx, v, candidateState, data.Meta.Commands)
	feIDable, err := resolveRestoredFEID(ctx, v, candidateState)
	if err != nil {
		return nil, err
	}

	if refusesSubmissions(formDefinition) {
		// Disabled since it was rendered, or a view: refuse it like any
		// stale form.
		return nil, formstate.NewFailure(formstate.FailureInvalid)
	}

	recordMetadata := resolveRecordChangeMetadata(ctx)

	// A live request names the field that changed; one without that
	// header, or with an oversized one, is malformed: a 400, as for a
	// field the form doesn't have.
	changedFieldName := ctx.Base.Request.Header.Get("X-Iridium-Field")
	if changedFieldName == "" {
		failure := formstate.NewFailure(formstate.FailureInvalid)
		diagnostic.rejection("live trigger", "missing_trigger_header", failure)
		return nil, failure
	}
	// Cap client-supplied header length to bound allocations and error-message size.
	const maxTriggerNameLen = 256
	if len(changedFieldName) > maxTriggerNameLen {
		failure := formstate.NewFailure(formstate.FailureInvalid)
		diagnostic.rejection("live trigger", "trigger_header_too_large", failure)
		return nil, failure
	}
	changedFieldPath, ok := statePathForControl(candidateState, changedFieldName)
	if !ok {
		diagnostic.rejection("live trigger", "trigger_not_in_contract", formstate.NewFailure(formstate.FailureInvalid))
		return nil, formstate.NewFailure(formstate.FailureInvalid)
	}
	changedSet := make(map[string]struct{}, len(changedPaths))
	for _, path := range changedPaths {
		changedSet[path] = struct{}{}
	}

	lifecycleManager := newFormLifecycle(
		formDefinition, ctx, options.NewCustomFieldValidation(append(changedPaths, data.Meta.Touched...)...), candidateState,
	)
	lifecycleManager.setDefinitionResolver(func() *anyFormDefinition {
		return resolveFormDefinitionReadOnly(ctx, v)
	})
	lifecycleManager.markStateCanonical()

	liveTriggerPath := changedFieldPath
	for _, item := range candidateState.SubmissionContract().Fields {
		if item.Path == changedFieldPath && item.Codec == "repeater/v1" && item.Parameters["trigger_path"] != "" {
			liveTriggerPath = item.Parameters["trigger_path"]
			break
		}
	}
	livePaths := make([]string, 0, len(changedPaths)+1)
	// The named field may hold the value it had: a letter typed and deleted
	// again before the request was sent. Its callback has nothing to do then,
	// and the request brings what else changed.
	//
	// Structural repeater commands make the repeater itself the live
	// trigger even when the submitted positional controls also changed.
	// Those descendant paths are ordinary inputs and usually are not live;
	// the repeater owns the structural lifecycle for the request.
	if _, changed := changedSet[changedFieldPath]; changed ||
		structuralCommandMatchesTrigger(changedFieldPath, data.Meta.Commands) {
		livePaths = append(livePaths, liveTriggerPath)
	}
	for _, path := range changedPaths {
		if path != changedFieldPath {
			livePaths = append(livePaths, path)
		}
	}
	results, err := lifecycleManager.runLiveRequestLifecycleBatch(livePaths)

	if err != nil {
		// Halt: toast already shown by ctx.Halt; re-render the resolved
		// form instead of a 500. Other errors still bubble.
		var he *HaltError
		if !errors.As(err, &he) || results == nil {
			return nil, err
		}
		markHaltResponse(ctx)
	}
	if lifecycleManager.definition != nil {
		formDefinition = lifecycleManager.definition
	}

	submitVisible := formDefinition.OperationStr != enum.FormOperationView.String()

	actionRoute, liveRoute, dataRoute, err := v.ResolveSlugs(ctx.Custom)
	if err != nil {
		return nil, err
	}

	// Bound the field's columns to the grid's max columns
	for _, field := range results.Fields {
		fieldutil.ConstrainColumnSpans(formDefinition.GridColumnsMap, field)
	}

	if !results.AllValidationPassed {
		markValidationResponse(ctx)
	}

	concrete := withResolvedRecordChangeMetadata(&FormConcrete{
		FEIDable:                 feIDable,
		FieldsArr:                results.Fields,
		ActionRouteStr:           actionRoute,
		LiveRouteStr:             liveRoute,
		DataRouteStr:             dataRoute,
		SubmitVisibleBool:        submitVisible,
		GridColumnsMap:           formDefinition.GridColumnsMap,
		DisabledBool:             formDefinition.DisabledBool,
		CardBool:                 formDefinition.CardBool,
		HideFooterBool:           formDefinition.HideFooterBool,
		ModalHeaderObj:           v.modalHeaderFor(ctx.Base.Request),
		SubmitLabelStr:           v.resolveSubmitLabelFor(ctx.Base.Request, formDefinition.SubmitLabelStr),
		SubmitTooltipStr:         v.resolveSubmitTooltip(formDefinition.SubmitTooltipStr),
		SubmitButtonComponent:    formDefinition.SubmitButtonComponent,
		RequiresConfirmationBool: formDefinition.RequiresConfirmationBool,
		ConfirmationTitleStr:     formDefinition.ConfirmationTitleStr,
		ConfirmationMessageStr:   formDefinition.ConfirmationMessageStr,
		WarnOnUnsavedChangesBool: formDefinition.WarnOnUnsavedChangesBool,
	}, recordMetadata)
	resolved, err := attachFormState(ctx, v, lifecycleManager, results, feIDable.GetFEID(), concrete, false, nil)
	if err != nil {
		diagnostic.rejection("live response", "checkpoint_finalize", err)
		return nil, err
	}
	diagnostic.accepted("live response", lifecycleManager.State.Metadata().Revision, changedFieldPath)
	return resolved, nil
}

func resolveFormAction(ctx *ctxform.Erased, v *formHandle) (*FormConcrete, error) {
	data, err := helpers.GetFormData(ctx.Base.Request)
	if err != nil {
		return nil, err
	}

	// Open and apply the accepted draft before dynamic field definitions
	// run. A definition callback may inspect state, but it must never be
	// the first code to interpret untrusted request values.
	candidateFEID := checkpointFEID(ctx, v)
	candidateState, formDefinition, _, err := prepareStatefulSubmission(ctx, v, data, candidateFEID, true)
	if err != nil {
		return nil, err
	}
	feIDable, err := resolveRestoredFEID(ctx, v, candidateState)
	if err != nil {
		return nil, err
	}
	confirmed := data.Values.Get(confirmationFieldName) == confirmationFieldValue

	if refusesSubmissions(formDefinition) {
		// Disabled since it was rendered, or a view: refuse it like any
		// stale form.
		return nil, formstate.NewFailure(formstate.FailureInvalid)
	}

	recordMetadata := resolveRecordChangeMetadata(ctx)

	lifecycleManager := newFormLifecycle(
		formDefinition, ctx, options.NewIncludeAllFieldValidation(), candidateState,
	)
	lifecycleManager.setDefinitionResolver(func() *anyFormDefinition {
		return resolveFormDefinitionReadOnly(ctx, v)
	})
	lifecycleManager.markStateCanonical()

	results, err := lifecycleManager.RunActionValidationLifecycle()

	halted := false
	if err != nil {
		// Halt: ctx.Halt already showed the user a danger toast. Re-render
		// the form (like a validation failure) so the action's input is
		// kept on screen rather than replaced by a 500. Other errors bubble.
		var he *HaltError
		if !errors.As(err, &he) || results == nil {
			return nil, err
		}
		halted = true
		markHaltResponse(ctx)
	}
	// Mutation hooks may have re-resolved the definition. Refresh it
	// before building the failure response so dynamic-schema metadata
	// matches the fields that were actually resolved.
	if lifecycleManager.definition != nil {
		formDefinition = lifecycleManager.definition
	}
	// Bound the field's columns to the grid's max columns
	for _, field := range results.Fields {
		fieldutil.ConstrainColumnSpans(formDefinition.GridColumnsMap, field)
	}

	if halted || !results.AllValidationPassed {
		results.TouchedFields = checkedFields(lifecycleManager, results)
		actionRoute, liveRoute, dataRoute, err := v.ResolveSlugs(ctx.Custom)
		if err != nil {
			return nil, err
		}

		markValidationResponse(ctx)

		submitVisible := formDefinition.OperationStr != enum.FormOperationView.String()
		concrete := withResolvedRecordChangeMetadata(&FormConcrete{
			FEIDable:                 feIDable,
			FieldsArr:                results.Fields,
			ActionRouteStr:           actionRoute,
			LiveRouteStr:             liveRoute,
			DataRouteStr:             dataRoute,
			SubmitVisibleBool:        submitVisible,
			GridColumnsMap:           formDefinition.GridColumnsMap,
			DisabledBool:             formDefinition.DisabledBool,
			CardBool:                 formDefinition.CardBool,
			HideFooterBool:           formDefinition.HideFooterBool,
			ModalHeaderObj:           v.modalHeaderFor(ctx.Base.Request),
			SubmitLabelStr:           v.resolveSubmitLabelFor(ctx.Base.Request, formDefinition.SubmitLabelStr),
			SubmitTooltipStr:         v.resolveSubmitTooltip(formDefinition.SubmitTooltipStr),
			SubmitButtonComponent:    formDefinition.SubmitButtonComponent,
			RequiresConfirmationBool: formDefinition.RequiresConfirmationBool,
			ConfirmationTitleStr:     formDefinition.ConfirmationTitleStr,
			ConfirmationMessageStr:   formDefinition.ConfirmationMessageStr,
			WarnOnUnsavedChangesBool: formDefinition.WarnOnUnsavedChangesBool,
		}, recordMetadata)
		return attachFormState(ctx, v, lifecycleManager, results, feIDable.GetFEID(), concrete, false, nil)
	}

	requiresConfirmation := v.requiresConfirmation(ctx)
	if requiresConfirmation && !confirmed {
		title := v.confirmationTitle(ctx)
		if title == "" {
			title = i18n.T(ctx.Typed, defaultConfirmationTitleKey)
		}
		message := v.confirmationMessage(ctx)
		if message == "" {
			message = i18n.T(ctx.Typed, defaultConfirmationMessageKey)
		}

		ctx.Base.Trigger(confirmationEventName, map[string]string{
			"title":   title,
			"message": message,
		})
		ctx.Base.Writer.Header().Set("HX-Reswap", "none")
		return attachFormState(ctx, v, lifecycleManager, results, feIDable.GetFEID(), &FormConcrete{FEIDable: feIDable}, true, data.Values)
	}

	lifecycleManager.setActionPreparation(func() (func(), error) {
		// The answer carries the draft. One that is too large for it is
		// refused now, and not once the record is stored.
		codec, err := formStateCodec(erasedConfig(ctx))
		if err != nil {
			return nil, err
		}
		if err := codec.CheckSize(lifecycleManager.State); err != nil {
			return nil, err
		}
		return prepareActionFileReferences(ctx, lifecycleManager)
	})
	stays := func() bool {
		definition := lifecycleManager.definition
		header := ctx.Base.Writer.Header()
		// A hook that refreshes a widget has chosen what the save renders
		// again: the page stays as it is.
		reloads := definition.ReloadAfterSubmitBool && !ctxbase.RefreshesWidget(header)
		return (definition.RerenderAfterSubmitBool || (v.ModalHeaderObj == nil && !reloads)) &&
			!hasNavigationResponse(header)
	}
	lifecycleManager.staysAfterAction = func() bool { return stays() && !createdRecordOutsideRoute(ctx) }
	results, err = lifecycleManager.RunPreparedActionLifecycle()
	if err != nil {
		var he *HaltError
		if !errors.As(err, &he) || results == nil {
			return nil, err
		}
		halted = true
		markHaltResponse(ctx)
	}
	if lifecycleManager.definition != nil {
		formDefinition = lifecycleManager.definition
	}
	// The action may have resolved the fields again, so bind their spans to
	// the grid for every form this response renders, including one that
	// stays after the save.
	for _, resolvedField := range results.Fields {
		fieldutil.ConstrainColumnSpans(formDefinition.GridColumnsMap, resolvedField)
	}
	if halted || !results.AllValidationPassed {
		results.TouchedFields = checkedFields(lifecycleManager, results)
		actionRoute, liveRoute, dataRoute, err := v.ResolveSlugs(ctx.Custom)
		if err != nil {
			return nil, err
		}
		markValidationResponse(ctx)
		concrete := withResolvedRecordChangeMetadata(&FormConcrete{
			FEIDable:                 feIDable,
			FieldsArr:                results.Fields,
			ActionRouteStr:           actionRoute,
			LiveRouteStr:             liveRoute,
			DataRouteStr:             dataRoute,
			SubmitVisibleBool:        formDefinition.OperationStr != enum.FormOperationView.String(),
			GridColumnsMap:           formDefinition.GridColumnsMap,
			DisabledBool:             formDefinition.DisabledBool,
			CardBool:                 formDefinition.CardBool,
			HideFooterBool:           formDefinition.HideFooterBool,
			ModalHeaderObj:           v.modalHeaderFor(ctx.Base.Request),
			SubmitLabelStr:           v.resolveSubmitLabelFor(ctx.Base.Request, formDefinition.SubmitLabelStr),
			SubmitTooltipStr:         v.resolveSubmitTooltip(formDefinition.SubmitTooltipStr),
			SubmitButtonComponent:    formDefinition.SubmitButtonComponent,
			RequiresConfirmationBool: formDefinition.RequiresConfirmationBool,
			ConfirmationTitleStr:     formDefinition.ConfirmationTitleStr,
			ConfirmationMessageStr:   formDefinition.ConfirmationMessageStr,
			WarnOnUnsavedChangesBool: formDefinition.WarnOnUnsavedChangesBool,
		}, recordMetadata)
		return attachFormState(ctx, v, lifecycleManager, results, feIDable.GetFEID(), concrete, false, nil)
	}
	if formDefinition.WarnOnRecordChangeBool && *ctx.TargetID != "" {
		// Only the panel the form belongs to hears about its records;
		// the broker is shared by every panel of the app.
		broker := sse.From(ctxbase.RequestContext(ctx.Custom)).ForPanel(ctx.Custom.PanelPath())
		if prefix := v.FEIDable.Prefix; prefix != "" {
			broker.RecordChangedFromFormByFEIDPrefix(prefix, *ctx.TargetID, recordMetadata.instanceID)
		} else {
			broker.RecordChangedFromForm(feIDable.GetFEID(), *ctx.TargetID, recordMetadata.instanceID)
		}
	}

	navigationResponse := hasNavigationResponse(ctx.Base.Writer.Header())
	var rerendered *FormConcrete
	if stays() && createdRecordOutsideRoute(ctx) {
		// The save moved this create draft to the new record, but the
		// form still posts to a create route that cannot address it.
		// Answer with a fresh create draft instead: a "create another"
		// form. An app that wants to keep editing the new record
		// redirects to its edit page from the action.
		return v.resolveFill(ctx.Base.Writer, ctx.Base.Request)
	}
	if stays() {
		actionRoute, liveRoute, dataRoute, err := v.ResolveSlugs(ctx.Custom)
		if err != nil {
			return nil, err
		}
		submitVisible := formDefinition.OperationStr != enum.FormOperationView.String()
		rerendered = withResolvedRecordChangeMetadata(&FormConcrete{
			FEIDable:                 feIDable,
			FieldsArr:                results.Fields,
			ActionRouteStr:           actionRoute,
			LiveRouteStr:             liveRoute,
			DataRouteStr:             dataRoute,
			SubmitVisibleBool:        submitVisible,
			GridColumnsMap:           formDefinition.GridColumnsMap,
			DisabledBool:             formDefinition.DisabledBool,
			CardBool:                 formDefinition.CardBool,
			HideFooterBool:           formDefinition.HideFooterBool,
			ModalHeaderObj:           v.modalHeaderFor(ctx.Base.Request),
			SubmitLabelStr:           v.resolveSubmitLabelFor(ctx.Base.Request, formDefinition.SubmitLabelStr),
			SubmitTooltipStr:         v.resolveSubmitTooltip(formDefinition.SubmitTooltipStr),
			SubmitButtonComponent:    formDefinition.SubmitButtonComponent,
			RequiresConfirmationBool: formDefinition.RequiresConfirmationBool,
			ConfirmationTitleStr:     formDefinition.ConfirmationTitleStr,
			ConfirmationMessageStr:   formDefinition.ConfirmationMessageStr,
			WarnOnUnsavedChangesBool: formDefinition.WarnOnUnsavedChangesBool,
		}, recordMetadata)
	} else if v.ModalHeaderObj != nil && !navigationResponse {
		// Modal forms normally refresh the table body and let the modal-close
		// trigger hide the dialog. Record-page modals can opt into reloading
		// their hosting page when the changed content is outside a table.
		if formDefinition.ReloadModalParentBool {
			ctx.Base.Reload()
		} else {
			ctx.Base.Writer.Header().Set("HX-Reswap", "none")
			ctx.Base.Trigger("refresh-table", nil)
		}
	} else if formDefinition.ReloadAfterSubmitBool && !navigationResponse {
		ctx.Base.Reload()
	}

	// A successful submit has saved the values that made the form dirty. Close
	// modal forms unless the response is the rerendered form itself; that
	// response intentionally stays visible for previews and summaries.
	if v.ModalHeaderObj != nil && rerendered == nil {
		ctx.Base.Trigger("iridium:modal-close", map[string]bool{"skipUnsaved": true})
	}
	if rerendered != nil {
		// The rerendered form replaces the one in the page, so its
		// contract declares the controls it renders: a row the save
		// added is one the next submission sends.
		return attachFormState(ctx, v, lifecycleManager, results, feIDable.GetFEID(), rerendered, false, nil)
	}
	return attachFormState(ctx, v, lifecycleManager, results, feIDable.GetFEID(), &FormConcrete{
		FEIDable: feIDable,
	}, true, data.Values)
}
