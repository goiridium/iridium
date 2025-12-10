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
				DisabledBool:      v.FormDefinition.DisabledBool,
			}, nil
		},
	)

	// Live handler
	bootstrap.RegisterContextResolver[*FormResolvable[T], *FormConcrete, *iridiumContext.FormSubmitContext[T]](
		resolvers.FormResolverLive,
		func(ctx *iridiumContext.FormSubmitContext[T], v *FormResolvable[T]) (*FormConcrete, error) {
			data, err := helpers.GetFormData(ctx.Request)
			data.Values.Set(core.GetIDFieldName[T](), ctx.TargetId)
			if err != nil {
				return &FormConcrete{}, err
			}
			changedFieldName := ctx.Request.Header.Get("HX-Trigger-Name")
			if changedFieldName == "" {
				return &FormConcrete{}, fmt.Errorf("missing HX-Trigger header")
			}

			lifecycleManager := NewFormLifecycleManager(
				v.FormDefinition, data.Values, ctx, options.NewCustomFieldValidation(data.GetFieldsToValidate(changedFieldName)...),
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
				DisabledBool:      v.FormDefinition.DisabledBool,
			}, nil
		},
	)

	// Action submit
	// TODO - this should be changed. It doesn't really match this workflow
	bootstrap.RegisterContextResolver[*FormResolvable[T], *FormConcrete, *iridiumContext.FormSubmitContext[T]](
		resolvers.FormResolverAction,
		func(ctx *iridiumContext.FormSubmitContext[T], v *FormResolvable[T]) (*FormConcrete, error) {
			data, err := helpers.GetFormData(ctx.Request)
			data.Values.Set(core.GetIDFieldName[T](), ctx.TargetId)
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
					DisabledBool:      v.FormDefinition.DisabledBool,
				}
				return concrete, nil
			}

			// Handle file pond files
			for _, field := range v.FormDefinition.FieldsArr {
				if uploader, ok := field.(field2.IFieldFileUpload[T]); ok {
					id, ok := data.Values[field.GetFormPathNameStr()]
					if !ok || len(id) < 1 {
						continue
					}
					err := uploader.GetFilePondDriver().MoveProcessed(id[0])
					if err != nil {
						return nil, err
					}
				}
			}

			return &FormConcrete{}, nil
		},
	)

	// File uploader endpoint
	bootstrap.RegisterContextResolver[*FormResolvable[T], *FormConcrete, *iridiumContext.FormSubmitContext[T]](
		resolvers.FormFileUploadResolver, func(ctx *iridiumContext.FormSubmitContext[T], v *FormResolvable[T]) (*FormConcrete, error) {
			data, err := helpers.GetFormData(ctx.Request)
			data.Values.Set(core.GetIDFieldName[T](), ctx.TargetId)
			if err != nil {
				return &FormConcrete{}, err
			}
			changedFieldName := ctx.Request.Header.Get("HX-Trigger-Name")
			if changedFieldName == "" {
				return &FormConcrete{}, fmt.Errorf("missing HX-Trigger header")
			}

			lifecycleManager := NewFormLifecycleManager(
				v.FormDefinition, data.Values, ctx, options.NewCustomFieldValidation(data.GetFieldsToValidate(changedFieldName)...),
			)

			err = lifecycleManager.RunFileUploadLifecycle(changedFieldName, data.Files)

			if err != nil {
				return nil, err
			}

		},
	)

}
