package form

import (
	"errors"
	"net/http"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/files/util"
	"github.com/iridiumgo/iridium/core/form/options"
	"github.com/iridiumgo/iridium/core/formstate"
	"github.com/iridiumgo/iridium/core/logger"
	coreNet "github.com/iridiumgo/iridium/core/net"
	"github.com/iridiumgo/iridium/i18n"
	"github.com/iridiumgo/iridium/network/helpers"
)

func RunFileUploadCallback[T core.Model](v *FormResolvable[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Properly mark the method - delete requested required to be marked POST to retain form content across network.
		if r.Method == http.MethodPost && r.URL.Query().Get("_method") == http.MethodDelete {
			r.Method = http.MethodDelete
		}

		// Create a context without resolving the dynamic driver. Upload routes
		// carry an authenticated checkpoint, so driver and record resolution are
		// deliberately deferred until after that checkpoint is opened below.
		ctx, err := newFormSubmitContext(w, r, v, false)
		if err != nil {
			writeFormError(r, w, err)
			return
		}
		runFileUpload(w, r, ctxForm.Erase(ctx), handleOf(v))
	}
}

// runFileUpload answers a file upload, load or removal of the upload field
// the request names, for the request context ctx of the form v.
func runFileUpload(w http.ResponseWriter, r *http.Request, ctx *ctxForm.Erased, v *formHandle) {

	// TODO - this should be renamed to Upload-FIELD-Name
	uploadFieldName := ctx.Base.Request.Header.Get("Upload-File-Name")
	data, err := helpers.GetFormData(ctx.Base.Request)
	if err != nil {
		writeFormError(r, w, err)
		return
	}
	candidateFEID := checkpointFEID(ctx, v)
	restoredState, err := openFormState(ctx, v, data.StateToken, candidateFEID)
	if err != nil {
		writeFormError(r, w, err)
		return
	}
	ctx.SetState(restoredState)
	_, err = resolveRestoredFEID(ctx, v, restoredState)
	if err != nil {
		writeFormError(r, w, err)
		return
	}

	// Current driver and record policy are evaluated only after the form
	// binding has been authenticated. This keeps dynamic callbacks from
	// observing unauthenticated upload requests.
	if err := v.loadRequestRecord(ctx, w, r); err != nil {
		http.Error(w, i18n.T(r.Context(), coreNet.ErrorTranslationKey(err)), coreNet.ErrorStatus(err))
		return
	}

	// Resolve the current form only after the checkpoint has been
	// authenticated. The upload field and its storage path are current
	// server policy, never client-selected data.
	formDefinition := resolveFormDefinitionReadOnly(ctx, v)
	if err := validateCurrentStateSchema(formDefinition, ctx, restoredState); err != nil {
		writeFormError(r, w, err)
		return
	}
	fieldPath, ok := statePathForControl(restoredState, uploadFieldName)
	if !ok || !contractContainsPath(restoredState, fieldPath) {
		writeFormError(r, w, formstate.NewFailure(formstate.FailureInvalid))
		return
	}

	lifecycleManager := newFormLifecycle(
		formDefinition, ctx, options.NewCustomFieldValidation(fieldPath), restoredState,
	)

	// Resolve concrete file uploader
	concreteFieldName := fieldPath
	if _, exists := lifecycleManager.FlatForm[concreteFieldName]; !exists {
		concreteFieldName = uploadFieldName
	}
	resolvedFields := lifecycleManager.resolveFormReadOnly()
	resolvedUploader, exists := resolvedFields.FieldsMap[concreteFieldName]
	concreteFileUploader, isUploader := resolvedUploader.(*components.FileUploadConcrete)
	if !exists || !isUploader || concreteFileUploader == nil {
		writeFormError(r, w, formstate.NewFailure(formstate.FailureInvalid))
		return
	}
	// get storage page
	targetedPath := concreteFileUploader.PathStr
	fieldNode := lifecycleManager.FlatForm[concreteFieldName]
	if fieldNode == nil {
		fieldNode = lifecycleManager.FlatForm[fieldPath]
	}
	fieldHidden := fieldNode == nil || effectiveFieldHidden(lifecycleManager, fieldNode, resolvedFields)
	fieldWriteBlocked := fieldHidden ||
		effectiveFieldDisabled(lifecycleManager, fieldNode, resolvedFields) ||
		effectiveFieldReadOnly(lifecycleManager, fieldNode, resolvedFields)

	switch r.Method {
	case http.MethodPost:
		if formDefinition.DisabledBool || fieldWriteBlocked || !contractAcceptsPath(restoredState, fieldPath) {
			http.Error(w, i18n.T(ctx.Typed, "errors.forbidden"), http.StatusBadRequest)
			return
		}
		uuid, err := lifecycleManager.RunFileUploadLifecycle(concreteFileUploader, data.Files)
		if err != nil {
			// A limit's refusal says why; the uploader shows the body.
			var refused *components.UploadRefusedError
			if errors.As(err, &refused) {
				http.Error(w, refused.Error(), http.StatusBadRequest)
				return
			}
			logger.Error("file upload failed: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(i18n.T(ctx.Typed, "errors.bad_request")))
			return
		}
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte(uuid))
		return

	case http.MethodGet:
		if fieldHidden || !contractContainsPath(restoredState, fieldPath) {
			i18n.Error(r.Context(), w, "errors.file_path_invalid", http.StatusBadRequest)
			return
		}
		fileUID := r.URL.Query().Get("id")

		if !util.ValidateFilenameOnly(fileUID) {
			i18n.Error(r.Context(), w, "errors.file_path_invalid", http.StatusBadRequest)
			return
		}
		if fileUID == "" {
			i18n.Error(r.Context(), w, "errors.file_id_missing", http.StatusBadRequest)
			return
		}
		if !fileReferenceInStorage(concreteFileUploader, fileUID, targetedPath) {
			i18n.Error(r.Context(), w, "errors.file_path_invalid", http.StatusBadRequest)
			return
		}
		if !fileReferenceOwnedByRecord(ctx, concreteFileUploader.GetFormName(), fileUID) {
			i18n.Error(r.Context(), w, "errors.file_path_invalid", http.StatusBadRequest)
			return
		}
		if !concreteFileUploader.FileVisible(fileUID) {
			i18n.Error(r.Context(), w, "errors.forbidden", http.StatusForbidden)
			return
		}

		// The file is private to whoever passed these checks, whichever
		// driver serves it, so no shared cache may keep it.
		if w.Header().Get("Cache-Control") == "" {
			w.Header().Set("Cache-Control", "private, no-store")
		}
		if err := lifecycleManager.RunFileLoadLifecycle(concreteFileUploader, fileUID, targetedPath); err != nil {
			logger.Error("file load failed: " + err.Error())
			http.Error(w, i18n.T(ctx.Typed, "errors.internal"), http.StatusInternalServerError)
			return
		}

	case http.MethodDelete:
		if formDefinition.DisabledBool || fieldWriteBlocked || !contractAcceptsPath(restoredState, fieldPath) {
			http.Error(w, i18n.T(ctx.Typed, "errors.forbidden"), http.StatusBadRequest)
			return
		}
		fileUID := r.URL.Query().Get("id")
		if !util.ValidateFilenameOnly(fileUID) {
			i18n.Error(r.Context(), w, "errors.file_path_invalid", http.StatusBadRequest)
			return
		}
		if fileUID == "" {
			i18n.Error(r.Context(), w, "errors.file_id_missing", http.StatusBadRequest)
			return
		}
		belongs := fileReferenceBelongsToFieldForOwner(concreteFileUploader, fileUID, targetedPath, restoredState.Identity().DraftID)
		owned := fileReferenceOwnedByRecord(ctx, concreteFileUploader.GetFormName(), fileUID)
		// The record's own file that has left storage: nothing is deleted,
		// and the save clears the reference.
		if !belongs && owned {
			w.WriteHeader(http.StatusOK)
			return
		}
		if !belongs || (fileReferenceInStorage(concreteFileUploader, fileUID, targetedPath) && !owned) {
			i18n.Error(r.Context(), w, "errors.file_path_invalid", http.StatusBadRequest)
			return
		}
		// The record's stored file only leaves the draft here. It is deleted
		// once a save stores the record without it, so leaving the form (or
		// a save that fails) keeps the file the record still references. A
		// field that isn't deletable keeps it.
		if fileReferenceInStorage(concreteFileUploader, fileUID, targetedPath) {
			if !concreteFileUploader.DeletableBool {
				http.Error(w, i18n.T(ctx.Typed, "errors.forbidden"), http.StatusBadRequest)
				return
			}
			w.WriteHeader(http.StatusOK)
			return
		}
		// A pending upload of this draft is removed at once.
		scopedUploader, scoped := concreteFileUploader.Driver.(interface {
			RevertForOwner(string, string, string) error
		})
		if !scoped {
			http.Error(w, i18n.T(ctx.Typed, "errors.internal"), http.StatusInternalServerError)
			return
		}
		if err := scopedUploader.RevertForOwner(fileUID, targetedPath, restoredState.Identity().DraftID); err != nil {
			logger.Error("file revert failed: " + err.Error())
			http.Error(w, i18n.T(ctx.Typed, "errors.internal"), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}
}
