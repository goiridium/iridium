package form

import (
	"net/http"
	"reflect"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/files/util"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/form/options"
	"github.com/iridiumgo/iridium/i18n"
	"github.com/iridiumgo/iridium/network/helpers"
)

func RunFileUploadCallback[T core.Model](v *form.FormResolvable[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Properly mark the method - delete requested required to be marked POST to retain form content across network.
		if r.Method == "POST" && r.URL.Query().Get("_method") == "DELETE" {
			r.Method = "DELETE"
		}

		// create context
		model, targetId, _ := driver.GetModelFromRequest(r, v.FormDefinition.ModelDriver)
		ctx := ctxForm.NewFormSubmitContextWithTargetId[T](r, w, model, v.OperationConst, targetId, v.FormDefinition.ModelDriver)

		// Resolve form
		formDefinition := v.FormDefinition.Resolve(ctx)

		if formDefinition.DisabledBool {
			http.Error(w, i18n.T("errors.forbidden"), http.StatusBadRequest)
			return
		}

		// TODO - this should be renmaed to Upload-FIELD-Name
		uploadFieldName := ctx.Request.Header.Get("Upload-File-Name")
		// Ensure chosen field exists in form definition
		if _, ok := formDefinition.FieldsMap[uploadFieldName]; !ok {
			http.Error(w, i18n.T("errors.internal"), http.StatusBadRequest)
			return
		}

		// Create lifecycle manager
		data, err := helpers.GetFormData(ctx.Request)
		if reflect.TypeFor[T]() != reflect.TypeFor[any]() {
			data.Values.Set(core.GetIDFieldName[T](), ctx.TargetId)
		}

		lifecycleManager := form.NewFormLifecycleManager(
			formDefinition, data.Values, ctx, options.NewCustomFieldValidation(data.GetFieldsToValidate(uploadFieldName)...),
		)

		// Resolve concrete file uploader
		concreteFileUploader, err := form.ResolveTypedTarget[T, *components.FileUploadConcrete](lifecycleManager, uploadFieldName)
		if err != nil || concreteFileUploader == nil {
			http.Error(w, i18n.T("errors.internal"), http.StatusInternalServerError)
			return
		}
		if concreteFileUploader.DisabledBool || concreteFileUploader.ReadOnlyBool {
			http.Error(w, i18n.T("errors.forbidden"), http.StatusBadRequest)
			return
		}

		// get storage page
		targetedPath := concreteFileUploader.PathStr

		switch r.Method {
		case http.MethodPost:
			uuid, err := lifecycleManager.RunFileUploadLifecycle(concreteFileUploader, data.Files)
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte(i18n.T("errors.bad_request")))
				return
			}
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(uuid))
			w.Header().Set("Content-Type", "text/plain")
			return

		case http.MethodGet:
			// The problem with the download button is that it doesnt include
			// the form in the request, which means you never get here since it
			// fails to find the driver located above!
			// We need to fork the download gitub project, and insert our own button that is
			// similar to the download button, include the form, and headers, etc.
			fileUid := r.URL.Query().Get("id")

			if !util.ValidateFileNameOnly(fileUid) {
				http.Error(w, "Invalid file path", http.StatusBadRequest)
				return
			}
			if fileUid == "" {
				http.Error(w, "File ID missing", http.StatusBadRequest)
				return
			}

			err = lifecycleManager.RunFileLoadLifecycle(concreteFileUploader, fileUid, targetedPath)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			} else {
				w.WriteHeader(http.StatusOK)
			}

		case http.MethodDelete:
			fileUid := r.URL.Query().Get("id")
			if !util.ValidateFileNameOnly(fileUid) {
				http.Error(w, "Invalid file path", http.StatusBadRequest)
				return
			}
			if fileUid == "" {
				http.Error(w, "File ID missing", http.StatusBadRequest)
				return
			}
			// TODO - delete is failing because we're trying to remove it from both places and accepting an error here
			//  need to figure out where it is first because calling one or the other!
			err := concreteFileUploader.Driver.Remove(fileUid, targetedPath)
			err = concreteFileUploader.Driver.Revert(fileUid, targetedPath)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			} else {
				w.WriteHeader(http.StatusOK)
			}
		}
	}
}
