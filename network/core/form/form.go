package form

import (
	"net/http"
	"reflect"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/files/util"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/form/options"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/network/helpers"
	"github.com/iridiumgo/iridium/network/wrapper"
)

func RegisterRoutes[T core.Model](fp *form.FormResolvable[T], mux wrapper.IMux) {
	mux.Handle(fp.FormRoute, RunRoute(fp))
	mux.Handle(fp.LiveRoute, RunLiveCallback(fp))
	mux.Handle(fp.ActionRoute, RunActionCallback(fp))
	mux.Handle(fp.FileUploadRoute, RunFileUploadCallback(fp))

}

func RegisterRoutesWithView[T core.Model](fp *form.FormResolvable[T], mux wrapper.IMux, viewName string) {
	mux.Handle(fp.FormRoute, RunRoute(fp, viewName))
	mux.Handle(fp.LiveRoute, RunLiveCallback(fp, viewName))
	mux.Handle(fp.ActionRoute, RunActionCallback(fp, viewName))
	mux.Handle(fp.FileUploadRoute, RunFileUploadCallback(fp))

}

func RunRoute[T core.Model](cf *form.FormResolvable[T], view ...string) http.HandlerFunc {
	var viewName = views.FormViewBase
	if len(view) > 0 {
		viewName = view[0]
	}
	return func(w http.ResponseWriter, r *http.Request) {
		comp, err := bootstrap.ResolveComponentFromResolvableWithRequest[*form.FormResolvable[T], *form.FormConcrete, *ctxPage.FormSubmit[T]](
			w, r, resolvers.FormResolverFill, viewName, cf,
		)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if comp == nil {
			logger.Assert(err.Error())
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		err = comp.Render(r.Context(), w)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}
}

func RunLiveCallback[T core.Model](cf *form.FormResolvable[T], view ...string) http.HandlerFunc {
	var viewName = views.FormViewBase
	if len(view) > 0 {
		viewName = view[0]
	}
	return func(w http.ResponseWriter, r *http.Request) {
		comp, err := bootstrap.ResolveComponentFromResolvableWithRequest[*form.FormResolvable[T], *form.FormConcrete, *ctxPage.FormSubmit[T]](
			w, r, resolvers.FormResolverLive, viewName, cf,
		)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if comp == nil {
			logger.Assert(err.Error())
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		err = comp.Render(r.Context(), w)
		if err != nil {
			logger.Assert(err.Error())
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}
}

func RunActionCallback[T core.Model](cf *form.FormResolvable[T], view ...string) http.HandlerFunc {
	var viewName = views.FormViewBase
	if len(view) > 0 {
		viewName = view[0]
	}
	return func(w http.ResponseWriter, r *http.Request) {
		comp, err := bootstrap.ResolveComponentFromResolvableWithRequest[*form.FormResolvable[T], *form.FormConcrete, *ctxPage.FormSubmit[T]](
			w, r, resolvers.FormResolverAction, viewName, cf,
		)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err != nil {
			logger.Assert(err.Error())
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		if comp != nil {
			err = comp.Render(r.Context(), w)
			if err != nil {
				logger.Assert(err.Error())
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}
		}
	}
}

func RunFileUploadCallback[T core.Model](v *form.FormResolvable[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Properly mark the method - delete requested required to be marked POST to retain form content across network.
		if r.Method == "POST" && r.URL.Query().Get("_method") == "DELETE" {
			r.Method = "DELETE"
		}

		// create context
		model, targetId, _ := driver.GetModelFromRequest(r, v.FormDefinition.ModelDriver)
		ctx := ctxPage.NewFormSubmitContextWithTargetId[T](r, w, model, v.OperationConst, targetId, v.FormDefinition.ModelDriver)

		// Resolve form
		formDefinition := v.FormDefinition.Resolve(ctx)

		if formDefinition.DisabledBool {
			http.Error(w, "Form is disabled", http.StatusBadRequest)
			return
		}

		// get the targeted field
		// TODO - this should be renmaed to Upload-FIELD-Name
		uploadFieldName := ctx.Request.Header.Get("Upload-File-Name")

		var ut field.IFormFieldResolvable[T]
		var ok bool
		if ut, ok = formDefinition.FieldsMap[uploadFieldName]; !ok {
			http.Error(w, "File field not found", http.StatusBadRequest)
			return
		}

		// convert to a file uploader type
		var fileUploader field.IFieldFileUpload[T]
		if fileUploader, ok = ut.(field.IFieldFileUpload[T]); !ok {
			http.Error(w, "Targeted field is not a file uploader... "+uploadFieldName, http.StatusBadRequest)
			return
		}

		// Create lifecycle manager
		data, err := helpers.GetFormData(ctx.Request)
		if reflect.TypeFor[T]() != reflect.TypeFor[any]() {
			data.Values.Set(core.GetIDFieldName[T](), ctx.TargetId)
		}
		changedFieldName := fileUploader.GetFormPathNameStr()

		lifecycleManager := form.NewFormLifecycleManager(
			formDefinition, data.Values, ctx, options.NewCustomFieldValidation(data.GetFieldsToValidate(changedFieldName)...),
		)

		// Resolve concrete file uploader
		ff, err := lifecycleManager.ResolveTarget(changedFieldName)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		var concreteFileUploader *components.FileUploadConcrete
		if concreteFileUploader, ok = ff.(*components.FileUploadConcrete); !ok {
			http.Error(w, "Targeted field is not a file uploader... "+changedFieldName, http.StatusBadRequest)
			return
		}

		if concreteFileUploader.DisabledBool || concreteFileUploader.ReadOnlyBool {
			http.Error(w, "", http.StatusBadRequest)
			return
		}

		// get storage page
		targetedPath := concreteFileUploader.PathStr

		switch r.Method {
		case http.MethodPost:
			uuid, err := lifecycleManager.RunFileUploadLifecycle(concreteFileUploader, data.Files)
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte(err.Error()))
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

			// 2. Call the load method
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
