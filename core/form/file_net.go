package form

import (
	"net/http"
	"reflect"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/files/util"
	"github.com/iridiumgo/iridium/core/form/options"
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

		// Resolve driver
		dCtx := ctxDriver.NewResolveContext(w, r)
		d, err := v.FormDefinition.ModelDriver.Resolve(dCtx)
		if err != nil {
			http.Error(w, i18n.T(r.Context(), coreNet.ErrorTranslationKey(err)), coreNet.ErrorStatus(err))
			return
		}
		op := v.FormDefinition.OperationStr.Get(new(context.NewContext(r, w)))

		// create context
		model, targetID, err := driver.GetModelFromRequest(r, v.RecordParamStr, d)
		if err != nil {
			http.Error(w, i18n.T(r.Context(), coreNet.ErrorTranslationKey(err)), coreNet.ErrorStatus(err))
			return
		}
		ctx := ctxForm.NewFormSubmitContextWithTargetID[T](r, w, model, op, targetID, d)
		ctx.RecordParamStr = v.RecordParamStr

		// Resolve form
		formDefinition := v.FormDefinition.Resolve(ctx)

		if formDefinition.DisabledBool {
			http.Error(w, i18n.T(ctx, "errors.forbidden"), http.StatusBadRequest)
			return
		}

		// TODO - this should be renamed to Upload-FIELD-Name
		uploadFieldName := ctx.Request.Header.Get("Upload-File-Name")
		// Ensure chosen field exists in form definition
		if _, ok := formDefinition.FieldsMap[uploadFieldName]; !ok {
			http.Error(w, i18n.T(ctx, "errors.internal"), http.StatusBadRequest)
			return
		}

		// Create lifecycle manager
		data, err := helpers.GetFormData(ctx.Request)
		if err != nil {
			http.Error(w, i18n.T(ctx, "errors.bad_request"), http.StatusBadRequest)
			return
		}
		t := reflect.TypeFor[T]()
		if t.Kind() == reflect.Ptr {
			t = t.Elem()
		}
		switch t.Kind() {
		case reflect.Struct:
			data.Values.Set(core.GetIDFieldName[T](), ctx.TargetID)
		}

		lifecycleManager := NewFormLifecycleManager(
			formDefinition, data.Values, ctx, options.NewCustomFieldValidation(data.GetFieldsToValidate(uploadFieldName)...),
		)

		// Resolve concrete file uploader
		concreteFileUploader, err := ResolveTypedTarget[T, *components.FileUploadConcrete](lifecycleManager, uploadFieldName)
		if err != nil || concreteFileUploader == nil {
			http.Error(w, i18n.T(ctx, "errors.internal"), http.StatusInternalServerError)
			return
		}
		if concreteFileUploader.DisabledBool || concreteFileUploader.ReadOnlyBool {
			http.Error(w, i18n.T(ctx, "errors.forbidden"), http.StatusBadRequest)
			return
		}

		// get storage page
		targetedPath := concreteFileUploader.PathStr

		switch r.Method {
		case http.MethodPost:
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
			// The problem with the download button is that it doesnt include
			// the form in the request, which means you never get here since it
			// fails to find the driver located above!
			// We need to fork the download gitub project, and insert our own button that is
			// similar to the download button, include the form, and headers, etc.
			fileUID := r.URL.Query().Get("id")

			if !util.ValidateFilenameOnly(fileUID) {
				i18n.Error(r.Context(), w, "errors.file_path_invalid", http.StatusBadRequest)
				return
			}
			if fileUID == "" {
				i18n.Error(r.Context(), w, "errors.file_id_missing", http.StatusBadRequest)
				return
			}

			if err := lifecycleManager.RunFileLoadLifecycle(concreteFileUploader, fileUID, targetedPath); err != nil {
				logger.Error("file load failed: " + err.Error())
				http.Error(w, i18n.T(ctx, "errors.internal"), http.StatusInternalServerError)
				return
			}

		case http.MethodDelete:
			fileUID := r.URL.Query().Get("id")
			if !util.ValidateFilenameOnly(fileUID) {
				i18n.Error(r.Context(), w, "errors.file_path_invalid", http.StatusBadRequest)
				return
			}
			if fileUID == "" {
				i18n.Error(r.Context(), w, "errors.file_id_missing", http.StatusBadRequest)
				return
			}
			// The client may ask us to delete a file that currently lives in either
			// the processed-files path (Delete) or the pending-upload path (Revert).
			// Attempt both; succeed if either one reports deletion, so the caller
			// gets a 200 regardless of which side the file ended up on.
			deleteErr := concreteFileUploader.Driver.Delete(fileUID, targetedPath)
			revertErr := concreteFileUploader.Driver.Revert(fileUID, targetedPath)
			if deleteErr != nil && revertErr != nil {
				logger.Error("file delete failed: " + deleteErr.Error() + "; revert failed: " + revertErr.Error())
				http.Error(w, i18n.T(ctx, "errors.internal"), http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusOK)
		}
	}
}
