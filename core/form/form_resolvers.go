package form

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/enum"
	field2 "github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/util"
	util2 "github.com/iridiumgo/iridium/core/files/util"
	"github.com/iridiumgo/iridium/core/form/options"
	"github.com/iridiumgo/iridium/network/helpers"
)

func RegisterFormResolver[T core.Model]() {
	bootstrap.RegisterContextFactory[*FormResolvable[T], *ctxPage.FormSubmitContext[T]](
		resolvers.FormResolverFill,
		func(w http.ResponseWriter, r *http.Request, v *FormResolvable[T]) (*ctxPage.FormSubmitContext[T], error) {
			dr := v.FormDefinition.ModelDriver
			model, targetId, _ := driver.GetModelFromRequest(r, dr, v.FormDefinition.FieldRelationships...)
			return ctxPage.NewFormSubmitContextWithTargetId[T](r, w, model, v.OperationConst, targetId, dr), nil
		},
	)
	bootstrap.RegisterContextFactory[*FormResolvable[T], *ctxPage.FormSubmitContext[T]](
		resolvers.FormResolverLive,
		func(w http.ResponseWriter, r *http.Request, v *FormResolvable[T]) (*ctxPage.FormSubmitContext[T], error) {
			dr := v.FormDefinition.ModelDriver
			model, targetId, err := driver.GetModelFromRequest(r, dr, v.FormDefinition.FieldRelationships...)
			if err != nil {
				return nil, err
			}
			return ctxPage.NewFormSubmitContextWithTargetId[T](r, w, model, v.OperationConst, targetId, dr), nil
		},
	)
	bootstrap.RegisterContextFactory[*FormResolvable[T], *ctxPage.FormSubmitContext[T]](
		resolvers.FormResolverAction,
		func(w http.ResponseWriter, r *http.Request, v *FormResolvable[T]) (*ctxPage.FormSubmitContext[T], error) {
			dr := v.FormDefinition.ModelDriver
			model, targetId, err := driver.GetModelFromRequest(r, dr, v.FormDefinition.FieldRelationships...)
			if err != nil {
				return nil, err
			}
			return ctxPage.NewFormSubmitContextWithTargetId[T](r, w, model, v.OperationConst, targetId, dr), nil
		},
	)

	// Main form render
	bootstrap.RegisterContextResolver[*FormResolvable[T], *FormConcrete, *ctxPage.FormSubmitContext[T]](
		resolvers.FormResolverFill,
		func(ctx *ctxPage.FormSubmitContext[T], v *FormResolvable[T]) (*FormConcrete, error) {
			data, err := v.FormDefinition.FormHooksArr.DataSource(ctx)
			ctx.Data = data

			// Resolve form instance
			formDefinition := v.FormDefinition.Resolve(ctx)

			lifecycleManager := NewFormLifecycleManager(
				formDefinition, data, ctx, options.NewIgnoreAllFieldValidation(),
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
				util.ConstrainColumnSpans(formDefinition.GridColumnsMap, field)
			}

			return &FormConcrete{
				FieldsArr:         result.Fields,
				SubmitRouteStr:    submitRoute,
				SubmitVisibleBool: submitVisible,
				GridColumnsMap:    formDefinition.GridColumnsMap,
				DisabledBool:      formDefinition.DisabledBool,
			}, nil
		},
	)

	// Live handler
	bootstrap.RegisterContextResolver[*FormResolvable[T], *FormConcrete, *ctxPage.FormSubmitContext[T]](
		resolvers.FormResolverLive,
		func(ctx *ctxPage.FormSubmitContext[T], v *FormResolvable[T]) (*FormConcrete, error) {
			data, err := helpers.GetFormData(ctx.Request)
			if err != nil {
				return nil, err
			}
			ctx.Data = data.Values
			data.Values.Set(core.GetIDFieldName[T](), ctx.TargetId)

			// Resolve form instance
			formDefinition := v.FormDefinition.Resolve(ctx)

			if formDefinition.DisabledBool {
				return nil, errors.New("Form is disabled")
			}

			if err != nil {
				return &FormConcrete{}, err
			}
			changedFieldName := ctx.Request.Header.Get("HX-Trigger-Name")
			if changedFieldName == "" {
				return &FormConcrete{}, fmt.Errorf("missing HX-Trigger header")
			}

			lifecycleManager := NewFormLifecycleManager(
				formDefinition, data.Values, ctx, options.NewCustomFieldValidation(data.GetFieldsToValidate(changedFieldName)...),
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
				util.ConstrainColumnSpans(formDefinition.GridColumnsMap, field)
			}

			return &FormConcrete{
				FieldsArr:         results.Fields,
				SubmitRouteStr:    submitRoute,
				SubmitVisibleBool: submitVisible,
				GridColumnsMap:    formDefinition.GridColumnsMap,
				DisabledBool:      formDefinition.DisabledBool,
			}, nil
		},
	)

	// Action submit
	bootstrap.RegisterContextResolver[*FormResolvable[T], *FormConcrete, *ctxPage.FormSubmitContext[T]](
		resolvers.FormResolverAction,
		func(ctx *ctxPage.FormSubmitContext[T], v *FormResolvable[T]) (*FormConcrete, error) {
			data, err := helpers.GetFormData(ctx.Request)
			if err != nil {
				return nil, err
			}
			ctx.Data = data.Values
			data.Values.Set(core.GetIDFieldName[T](), ctx.TargetId)
			if err != nil {
				http.Error(ctx.Writer, "Could not get form data", 500)
				return nil, err
			}

			// Resolve form instance
			formDefinition := v.FormDefinition.Resolve(ctx)

			if formDefinition.DisabledBool {
				return nil, errors.New("Form is disabled")
			}

			lifecycleManager := NewFormLifecycleManager(
				formDefinition, data.Values, ctx, options.NewIncludeAllFieldValidation(),
			)

			results, err := lifecycleManager.RunActionLifecycle()

			if err != nil {
				return nil, err
			}
			// Bound the field's columns to the grid's max columns
			for _, field := range results.Fields {
				util.ConstrainColumnSpans(formDefinition.GridColumnsMap, field)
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
					GridColumnsMap:    formDefinition.GridColumnsMap,
					DisabledBool:      formDefinition.DisabledBool,
				}
				return concrete, nil
			}

			// Handle file pond files
			for _, field := range formDefinition.FieldsArr {
				if uploader, ok := field.(field2.IFieldFileUpload[T]); ok {
					id, ok := data.Values[field.GetFormPathNameStr()]
					if !ok || len(id) < 1 {
						continue
					}

					// Get concrete file uploader for path
					var ff field2.IFormField
					if ff, ok = results.FieldsMap[field.GetFormPathNameStr()]; !ok {
						return &FormConcrete{}, errors.New("Could not find field: " + field.GetFormPathNameStr())
					}
					// convert to concrete file uploader
					var concreteFileUploader *components.FileUploadConcrete
					if concreteFileUploader, ok = ff.(*components.FileUploadConcrete); !ok {
						return &FormConcrete{}, errors.New("Field is not a file uploader: " + field.GetFormPathNameStr())
					}

					// Move processed files
					for _, fileId := range id {
						if fileId == "" {
							continue
						}
						// validate the id here to prevent attacks...
						if !util2.ValidateFileNameOnly(fileId) {
							return &FormConcrete{}, errors.New("Invalid file path")
						}
						err := uploader.GetFilePondDriver().MoveProcessed(fileId, concreteFileUploader.StoragePathStr)
						if err != nil {
							return nil, err
						}
					}

				}
			}

			return &FormConcrete{}, nil
		},
	)

	bootstrap.RegisterContextResolver[*FormDefinitionResolvable[T], *FormDefinitonConcrete[T], *ctxPage.FormSubmitContext[T]](
		resolvers.FormDefinitionResolver, func(ctx *ctxPage.FormSubmitContext[T], v *FormDefinitionResolvable[T]) (*FormDefinitonConcrete[T], error) {
			r := &FormDefinitonConcrete[T]{
				Actionable:     v.Actionable,
				FieldsArr:      v.FieldsArr.Get(ctx),
				FieldsMap:      v.FieldsMap.Get(ctx),
				GridColumnsMap: v.GridColumnsMap.Get(ctx),
				FormHooksArr:   v.FormHooksArr,
				ModelDriver:    v.ModelDriver,
				DisabledBool:   v.DisabledBool.Get(ctx),
			}
			// Disable all fields if form is disabled
			if r.DisabledBool {
				for _, f := range r.FieldsMap {
					f.IDisable()
				}
			}

			return r, nil
		},
	)
}
