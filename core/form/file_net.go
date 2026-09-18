package form

import (
	"net/http"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/driver"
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

		// TODO - this should be renamed to Upload-FIELD-Name
		uploadFieldName := ctx.Request.Header.Get("Upload-File-Name")
		data, err := helpers.GetFormData(ctx.Request)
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
		dCtx := ctxDriver.NewResolveContext(w, r)
		d, err := v.FormDefinition.ModelDriver.Resolve(dCtx)
		if err != nil {
			http.Error(w, i18n.T(r.Context(), coreNet.ErrorTranslationKey(err)), coreNet.ErrorStatus(err))
			return
		}
		ctx.Driver = d
		model, targetID, err := driver.GetModelFromRequest(r, v.RecordParamStr, d)
		if err != nil {
			http.Error(w, i18n.T(r.Context(), coreNet.ErrorTranslationKey(err)), coreNet.ErrorStatus(err))
			return
		}
		ctx.TargetID = targetID
		ctx.SetRecord(model)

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

		lifecycleManager := NewFormLifecycleManager(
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
				http.Error(w, i18n.T(ctx, "errors.forbidden"), http.StatusBadRequest)
				return
			}
			uuid, err := lifecycleManager.RunFileUploadLifecycle(concreteFileUploader, data.Files)
			if err != nil {
				logger.Error("file upload failed: " + err.Error())
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(i18n.T(ctx, "errors.bad_request")))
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

			if err := lifecycleManager.RunFileLoadLifecycle(concreteFileUploader, fileUID, targetedPath); err != nil {
				logger.Error("file load failed: " + err.Error())
				http.Error(w, i18n.T(ctx, "errors.internal"), http.StatusInternalServerError)
				return
			}

		case http.MethodDelete:
			if formDefinition.DisabledBool || fieldWriteBlocked || !contractAcceptsPath(restoredState, fieldPath) {
				http.Error(w, i18n.T(ctx, "errors.forbidden"), http.StatusBadRequest)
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
			if !fileReferenceBelongsToFieldForOwner(concreteFileUploader, fileUID, targetedPath, restoredState.Identity().DraftID) ||
				(fileReferenceInStorage(concreteFileUploader, fileUID, targetedPath) &&
					!fileReferenceOwnedByRecord(ctx, concreteFileUploader.GetFormName(), fileUID)) {
				i18n.Error(r.Context(), w, "errors.file_path_invalid", http.StatusBadRequest)
				return
			}
			// The client may ask us to delete a file that currently lives in either
			// the processed-files path (Delete) or the pending-upload path (Revert).
			// Attempt both; succeed if either one reports deletion, so the caller
			// gets a 200 regardless of which side the file ended up on.
			deleteErr := concreteFileUploader.Driver.Delete(fileUID, targetedPath)
			scopedUploader, scoped := concreteFileUploader.Driver.(interface {
				RevertForOwner(string, string, string) error
			})
			if !scoped {
				http.Error(w, i18n.T(ctx, "errors.internal"), http.StatusInternalServerError)
				return
			}
			revertErr := scopedUploader.RevertForOwner(fileUID, targetedPath, restoredState.Identity().DraftID)
			if deleteErr != nil && revertErr != nil {
				logger.Error("file delete failed: " + deleteErr.Error() + "; revert failed: " + revertErr.Error())
				http.Error(w, i18n.T(ctx, "errors.internal"), http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusOK)
		}
	}
}
