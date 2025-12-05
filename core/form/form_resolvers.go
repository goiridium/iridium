package form

import (
	"fmt"
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	iridiumContext "github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/enum"
	field2 "github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/util"
	"github.com/iridiumgo/iridium/core/form/options"
	"github.com/iridiumgo/iridium/network/helpers"
)

func RegisterFormResolver[T core.Model]() {
	bootstrap.RegisterContextFactory[*FormResolvable[T], *iridiumContext.FormSubmitContext[T]](
		resolvers.FormResolverFill,
		func(w http.ResponseWriter, r *http.Request, v *FormResolvable[T]) (*iridiumContext.FormSubmitContext[T], error) {
			model, targetId, _ := driver.GetModelFromRequest(r, v.FormDefinition.ModelDriver)
			return iridiumContext.NewFormSubmitContextWithTargetId[T](r, w, model, v.OperationConst, targetId), nil
		},
	)
	bootstrap.RegisterContextFactory[*FormResolvable[T], *iridiumContext.FormSubmitContext[T]](
		resolvers.FormResolverLive,
		func(w http.ResponseWriter, r *http.Request, v *FormResolvable[T]) (*iridiumContext.FormSubmitContext[T], error) {
			model, targetId, err := driver.GetModelFromRequest(r, v.FormDefinition.ModelDriver)
			if err != nil {
				return nil, err
			}
			return iridiumContext.NewFormSubmitContextWithTargetId[T](r, w, model, v.OperationConst, targetId), nil
		},
	)
	bootstrap.RegisterContextFactory[*FormResolvable[T], *iridiumContext.FormSubmitContext[T]](
		resolvers.FormResolverAction,
		func(w http.ResponseWriter, r *http.Request, v *FormResolvable[T]) (*iridiumContext.FormSubmitContext[T], error) {
			model, targetId, err := driver.GetModelFromRequest(r, v.FormDefinition.ModelDriver)
			if err != nil {
				return nil, err
			}
			return iridiumContext.NewFormSubmitContextWithTargetId[T](r, w, model, v.OperationConst, targetId), nil
		},
	)

	// Main form render
	bootstrap.RegisterContextResolver[*FormResolvable[T], *FormConcrete, *iridiumContext.FormSubmitContext[T]](
		resolvers.FormResolverFill,
		func(ctx *iridiumContext.FormSubmitContext[T], v *FormResolvable[T]) (*FormConcrete, error) {
			data, err := v.FormDefinition.FormHooksArr.DataSource(ctx)
			lifecycleManager := NewFormLifecycleManager(
				v.FormDefinition, data, ctx, options.NewIgnoreAllFieldValidation(),
			)

			result, err := lifecycleManager.RunLoadLifecycle()

			if err != nil {
				return nil, err
			}

			submitRoute, err := v.SlugResolverFn(ctx.Request)
			submitVisible := v.OperationConst != enum.FormOperationView
			if err != nil && submitVisible {
				return &FormConcrete{}, err
			}
			if err != nil {
				submitRoute = v.FormRoute
			}

			// Bound the field's columns to the grid's max columns
			for _, field := range result.Fields {
				util.ConstrainColumnSpans(v.FormDefinition.GridColumnsMap, field)
			}

			return &FormConcrete{
				FieldsArr:         result.Fields,
				SubmitRouteStr:    submitRoute,
				SubmitVisibleBool: submitVisible,
				GridColumnsMap:    v.FormDefinition.GridColumnsMap,
			}, nil
		},
	)

	// Live handler
	bootstrap.RegisterContextResolver[*FormResolvable[T], *FormConcrete, *iridiumContext.FormSubmitContext[T]](
		resolvers.FormResolverLive,
		func(ctx *iridiumContext.FormSubmitContext[T], v *FormResolvable[T]) (*FormConcrete, error) {
			data, err := helpers.GetFormData(ctx.Request)
			data.Values.Set("ID", ctx.TargetId)
			if err != nil {
				return &FormConcrete{}, err
			}
			changedFieldName := ctx.Request.Header.Get("HX-Trigger-Name")
			if changedFieldName == "" {
				return &FormConcrete{}, fmt.Errorf("missing HX-Trigger header")
			}

			lifecycleManager := NewFormLifecycleManager(
				v.FormDefinition, data.Values, ctx, options.NewCustomFieldValidation(changedFieldName),
			)

			results, err := lifecycleManager.RunLiveLifecycle(changedFieldName)

			if err != nil {
				return nil, err
			}

			submitRoute, err := v.SlugResolverFn(ctx.Request)
			submitVisible := v.OperationConst != enum.FormOperationView
			if err != nil && submitVisible {
				return &FormConcrete{}, err
			}
			if err != nil {
				submitRoute = v.FormRoute
			}

			// Bound the field's columns to the grid's max columns
			for _, field := range results.Fields {
				util.ConstrainColumnSpans(v.FormDefinition.GridColumnsMap, field)
			}

			return &FormConcrete{
				FieldsArr:         results.Fields,
				SubmitRouteStr:    submitRoute,
				SubmitVisibleBool: submitVisible,
				GridColumnsMap:    v.FormDefinition.GridColumnsMap,
			}, nil
		},
	)

	// Action submit
	// TODO - this should be changed. It doesn't really match this workflow
	bootstrap.RegisterContextResolver[*FormResolvable[T], *FormConcrete, *iridiumContext.FormSubmitContext[T]](
		resolvers.FormResolverAction,
		func(ctx *iridiumContext.FormSubmitContext[T], v *FormResolvable[T]) (*FormConcrete, error) {
			data, err := helpers.GetFormData(ctx.Request)
			data.Values.Set("ID", ctx.TargetId)
			if err != nil {
				http.Error(ctx.Writer, "Could not get form data", 500)
				return nil, err
			}

			lifecycleManager := NewFormLifecycleManager(
				v.FormDefinition, data.Values, ctx, options.NewIncludeAllFieldValidation(),
			)

			results, err := lifecycleManager.RunActionLifecycle()

			if err != nil {
				return nil, err
			}
			// Bound the field's columns to the grid's max columns
			for _, field := range results.Fields {
				util.ConstrainColumnSpans(v.FormDefinition.GridColumnsMap, field)
			}

			if !results.AllValidationPassed {
				submitRoute, err := v.SlugResolverFn(ctx.Request)
				if err != nil {
					return nil, err
				}
				submitVisible := v.OperationConst != enum.FormOperationView
				concrete := &FormConcrete{
					FieldsArr:         results.Fields,
					SubmitRouteStr:    submitRoute,
					SubmitVisibleBool: submitVisible,
					GridColumnsMap:    v.FormDefinition.GridColumnsMap,
				}
				return concrete, nil
			}

			for _, field := range v.FormDefinition.FieldsArr {
				if uploader, ok := field.(field2.IFieldFileUpload[T]); ok {
					id, ok := data.Values[field.GetFormPathNameStr()]
					if !ok || len(id) < 1 {
						continue
					}
					uploader.GetFilePondDriver().MoveProcessed(id[0])
				}
			}

			//// If all validation passed, we'll also save the users files if they included them in the form...
			//for key, files := range data.Files {
			//	field, ok := v.FormDefinition.FieldsMap[key]
			//	if !ok {
			//		logger.Error("Could not find field to apply file upload callback: %s", key)
			//		return nil, nil
			//	}
			//	var uploadField field2.IFieldFileUpload[T]
			//	if uploadField, ok = field.(field2.IFieldFileUpload[T]); !ok {
			//		logger.Error("While attempting to get the file upload handler, Iridium was pointed to a field that is not a file uploader... Please check your field names. Affected: %s", field.GetName())
			//	}
			//	uploadHandler := uploadField.GetUploadHandler()
			//	if uploadHandler == nil {
			//		logger.Error("While attempting to save uploaded file to field %s, no upload handler was defined. Please check your field definitions.", field.GetName())
			//		return nil, nil
			//	}
			//	// Get the resolved form field by name
			//	var resolvedField field2.IFormField
			//	resolvedField, ok = results.FieldsMap[field.GetName()]
			//	if !ok {
			//		logger.Error("Could not find the resolved varient of the following field: %s", field.GetName())
			//		return nil, nil
			//	}
			//	// cast it to a concrete file upload layout
			//	var concreteFileUpload field2.IFieldFileUploadConcrete
			//	concreteFileUpload, ok = resolvedField.(field2.IFieldFileUploadConcrete)
			//	if !ok {
			//		logger.Error("Could not cast resolved field to a concrete file upload... Field: %s", field.GetName())
			//		return nil, nil
			//	}
			//
			//	err = uploadHandler(ctx, files, concreteFileUpload.GetUploadConfig())
			//	if err != nil {
			//		logger.Error("Error while attempting to save uploaded file to field %s. %s", field.GetName(), err)
			//		return nil, err
			//	}
			//}
			//// Now we'll delete any files the user no longer wants
			//for _, f := range v.FormDefinition.FieldsMap {
			//	if uploadField, ok := f.(field2.IFieldFileUpload[T]); ok {
			//
			//		deleteHandler := uploadField.GetDeleteFilesHandler()
			//		if deleteHandler == nil {
			//			logger.Error("While attempting to delete uploaded file from field %s, no delete handler was defined. Please check your field definitions.", f.GetName())
			//			return &FormConcrete{}, nil
			//		}
			//		fieldsToDelete := data.Values[f.GetName()+"_remove"]
			//		err := deleteHandler(ctx, fieldsToDelete)
			//		if err != nil {
			//			logger.Error("Error while attempting to delete uploaded file from field %s. %s", f.GetName(), err)
			//			return &FormConcrete{}, err
			//		}
			//	}
			//}

			return &FormConcrete{}, nil
		},
	)

	// Handle File Uploads Context
	bootstrap.RegisterActionContextFactoryAllRoutes[*FormResolvable[T], *iridiumContext.FormSubmitContext[T]](
		func(w http.ResponseWriter, r *http.Request, v *FormResolvable[T]) (*iridiumContext.FormSubmitContext[T], error) {
			model, targetId, err := driver.GetModelFromRequest(r, v.FormDefinition.ModelDriver)
			//data, err := helpers.GetFormData(ctx.Request)
			if err != nil {
				return nil, err
			}
			return iridiumContext.NewFormSubmitContextWithTargetId[T](r, w, model, v.OperationConst, targetId), nil
		},
	)
}
