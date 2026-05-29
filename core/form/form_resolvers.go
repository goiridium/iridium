package form

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"reflect"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/enum"
	field2 "github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/fieldUtil"
	util2 "github.com/iridiumgo/iridium/core/files/util"
	"github.com/iridiumgo/iridium/core/iridium/id"
	"github.com/iridiumgo/iridium/core/form/options"
	"github.com/iridiumgo/iridium/core/tools"
	"github.com/iridiumgo/iridium/network/helpers"
)

func RegisterFormResolver[T core.Model]() {
	bootstrap.RegisterContextFactory[*FormResolvable[T], *ctxForm.FormSubmit[T]](
		resolvers.FormResolverFill,
		func(w http.ResponseWriter, r *http.Request, v *FormResolvable[T]) (*ctxForm.FormSubmit[T], error) {
			drFn := v.FormDefinition.ModelDriver
			dr := drFn.Get(ctxDriver.NewResolveContext(w, r))
			op := v.FormDefinition.OperationStr.Get(new(context.NewContext(r, w)))
			model, targetId, _ := driver.GetModelFromRequest(r, dr, tools.MapStrKeysArr(v.FormDefinition.FieldRelationships)...)
			return ctxForm.NewFormSubmitContextWithTargetId[T](r, w, model, op, targetId, dr), nil
		},
	)
	bootstrap.RegisterContextFactory[*FormResolvable[T], *ctxForm.FormSubmit[T]](
		resolvers.FormResolverLive,
		func(w http.ResponseWriter, r *http.Request, v *FormResolvable[T]) (*ctxForm.FormSubmit[T], error) {
			drFn := v.FormDefinition.ModelDriver
			dr := drFn.Get(ctxDriver.NewResolveContext(w, r))
			op := v.FormDefinition.OperationStr.Get(new(context.NewContext(r, w)))
			model, targetId, err := driver.GetModelFromRequest(r, dr, tools.MapStrKeysArr(v.FormDefinition.FieldRelationships)...)
			if err != nil {
				return nil, err
			}
			return ctxForm.NewFormSubmitContextWithTargetId[T](r, w, model, op, targetId, dr), nil
		},
	)
	bootstrap.RegisterContextFactory[*FormResolvable[T], *ctxForm.FormSubmit[T]](
		resolvers.FormResolverAction,
		func(w http.ResponseWriter, r *http.Request, v *FormResolvable[T]) (*ctxForm.FormSubmit[T], error) {
			drFn := v.FormDefinition.ModelDriver
			dr := drFn.Get(ctxDriver.NewResolveContext(w, r))
			op := v.FormDefinition.OperationStr.Get(new(context.NewContext(r, w)))
			model, targetId, err := driver.GetModelFromRequest(r, dr, tools.MapStrKeysArr(v.FormDefinition.FieldRelationships)...)
			if err != nil {
				return nil, err
			}
			return ctxForm.NewFormSubmitContextWithTargetId[T](r, w, model, op, targetId, dr), nil
		},
	)

	// Main form render
	bootstrap.RegisterContextResolver[*FormResolvable[T], *FormConcrete, *ctxForm.FormSubmit[T]](
		resolvers.FormResolverFill,
		func(ctx *ctxForm.FormSubmit[T], v *FormResolvable[T]) (*FormConcrete, error) {
			data, _ := v.FormDefinition.FormHooksArr.Fill(ctx)
			if data == nil {
				data = url.Values{}
			}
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

			submitVisible := formDefinition.OperationStr != enum.FormOperationView.String()

			actionRoute, liveRoute, dataRoute := v.ResolveSlugs(ctx)

			// Get Slugs

			// Bound the field's columns to the grid's max columns
			for _, field := range result.Fields {
				fieldUtil.ConstrainColumnSpans(formDefinition.GridColumnsMap, field)
			}
			return &FormConcrete{
				FEIdable:          id.StaticFEIdable(v.FEIdable.ResolveFEId(&ctx.Context)),
				FieldsArr:         result.Fields,
				ActionRouteStr:    actionRoute,
				LiveRouteStr:      liveRoute,
				DataRouteStr:      dataRoute,
				SubmitVisibleBool: submitVisible,
				GridColumnsMap:    formDefinition.GridColumnsMap,
				DisabledBool:      formDefinition.DisabledBool,
				HideFooterBool:    formDefinition.HideFooterBool,
				ModalHeaderObj:    v.ModalHeaderObj,
				SubmitLabelStr:    v.SubmitLabelStr,
			}, nil
		},
	)

	// Live handler
	bootstrap.RegisterContextResolver[*FormResolvable[T], *FormConcrete, *ctxForm.FormSubmit[T]](
		resolvers.FormResolverLive,
		func(ctx *ctxForm.FormSubmit[T], v *FormResolvable[T]) (*FormConcrete, error) {
			// Resolve form instance
			formDefinition := v.FormDefinition.Resolve(ctx)

			data, err := helpers.GetFormData(ctx.Request)
			if err != nil {
				return nil, err
			}
			ctx.Data = data.Values

			// Set the model id if the type is a struct or interface
			t := reflect.TypeFor[T]()
			if t.Kind() == reflect.Ptr {
				t = t.Elem()
			}
			switch t.Kind() {
			case reflect.Struct:
				data.Values.Set(core.GetIDFieldName[T](), ctx.TargetId)
			}

			if formDefinition.DisabledBool {
				return nil, errors.New("Form is disabled")
			}

			changedFieldName := ctx.Request.Header.Get("Hx-Trigger-Name")
			if changedFieldName == "" {
				changedFieldName = ctx.Request.Header.Get("Hx-Trigger")
				if changedFieldName == "" {
					return &FormConcrete{}, fmt.Errorf("missing Hx-Trigger-* header")
				}
			}
			// Cap client-supplied header length to bound allocations and error-message size.
			const maxTriggerNameLen = 256
			if len(changedFieldName) > maxTriggerNameLen {
				return &FormConcrete{}, errors.New("invalid live request")
			}

			lifecycleManager := NewFormLifecycleManager(
				formDefinition, data.Values, ctx, options.NewCustomFieldValidation(data.GetFieldsToValidate(changedFieldName)...),
			)

			results, err := lifecycleManager.RunLiveLifecycle(changedFieldName)

			if err != nil {
				return nil, err
			}

			submitVisible := formDefinition.OperationStr != enum.FormOperationView.String()

			actionRoute, liveRoute, dataRoute := v.ResolveSlugs(ctx)

			// Bound the field's columns to the grid's max columns
			for _, field := range results.Fields {
				fieldUtil.ConstrainColumnSpans(formDefinition.GridColumnsMap, field)
			}

			// Combine the user's touched fields and any touched fields from the resolution set
			touched := results.TouchedFields.Union(data.TouchedFields)

			return &FormConcrete{
				FEIdable:          id.StaticFEIdable(v.FEIdable.ResolveFEId(&ctx.Context)),
				FieldsArr:         results.Fields,
				ActionRouteStr:    actionRoute,
				LiveRouteStr:      liveRoute,
				DataRouteStr:      dataRoute,
				SubmitVisibleBool: submitVisible,
				GridColumnsMap:    formDefinition.GridColumnsMap,
				DisabledBool:      formDefinition.DisabledBool,
				TouchedFields:     touched.ToSlice(),
				HideFooterBool:    formDefinition.HideFooterBool,
				ModalHeaderObj:    v.ModalHeaderObj,
				SubmitLabelStr:    v.SubmitLabelStr,
			}, nil
		},
	)

	// Action submit
	bootstrap.RegisterContextResolver[*FormResolvable[T], *FormConcrete, *ctxForm.FormSubmit[T]](
		resolvers.FormResolverAction,
		func(ctx *ctxForm.FormSubmit[T], v *FormResolvable[T]) (*FormConcrete, error) {
			// Resolve form instance
			formDefinition := v.FormDefinition.Resolve(ctx)

			data, err := helpers.GetFormData(ctx.Request)
			if err != nil {
				return nil, err
			}
			ctx.Data = data.Values
			// Set the model id if the type is not ANY
			t := reflect.TypeFor[T]()
			if t.Kind() == reflect.Ptr {
				t = t.Elem()
			}
			switch t.Kind() {
			case reflect.Struct:
				data.Values.Set(core.GetIDFieldName[T](), ctx.TargetId)
			}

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
				fieldUtil.ConstrainColumnSpans(formDefinition.GridColumnsMap, field)
			}

			if !results.AllValidationPassed {
				actionRoute, liveRoute, dataRoute := v.ResolveSlugs(ctx)

				submitVisible := formDefinition.OperationStr != enum.FormOperationView.String()
				concrete := &FormConcrete{
					FEIdable:          id.StaticFEIdable(v.FEIdable.ResolveFEId(&ctx.Context)),
					FieldsArr:         results.Fields,
					ActionRouteStr:    actionRoute,
					LiveRouteStr:      liveRoute,
					DataRouteStr:      dataRoute,
					SubmitVisibleBool: submitVisible,
					GridColumnsMap:    formDefinition.GridColumnsMap,
					DisabledBool:      formDefinition.DisabledBool,
					TouchedFields:     data.TouchedFields.ToSlice(),
					HideFooterBool:    formDefinition.HideFooterBool,
					ModalHeaderObj:    v.ModalHeaderObj,
					SubmitLabelStr:    v.SubmitLabelStr,
				}
				return concrete, nil
			}

			// Handle file pond files
			for _, field := range formDefinition.FieldsMap {
				if uploader, ok := field.(field2.IFieldFileUpload[T]); ok {
					// data.Values keys on the HTML form name (data path)
					// - that's what the browser POSTs. FieldsMap keys on
					// the tree path because that's how SchemaMap is built.
					dataPath := field.GetDataPathStr()
					treePath := field.GetTreePathStr()
					id, ok := data.Values[dataPath]
					if !ok || len(id) < 1 {
						continue
					}

					// get concrete file uploader for path
					var ff field2.IField
					if ff, ok = results.FieldsMap[treePath]; !ok {
						return &FormConcrete{}, errors.New("Could not find field: " + treePath)
					}
					// convert to concrete file uploader
					var concreteFileUploader *components.FileUploadConcrete
					if concreteFileUploader, ok = ff.(*components.FileUploadConcrete); !ok {
						return &FormConcrete{}, errors.New("Field is not a file uploader: " + treePath)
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
						err := uploader.GetFilePondDriver().MoveProcessed(fileId, concreteFileUploader.PathStr)
						if err != nil {
							return nil, err
						}
					}

				}
			}

			// TODO - this needs to be placed into an action callback not a resolver.
			return &FormConcrete{
				FEIdable: id.StaticFEIdable(v.FEIdable.ResolveFEId(&ctx.Context)),
			}, nil
		},
	)

	bootstrap.RegisterContextResolver[*FormDefinitionResolvable[T], *FormDefinitonConcrete[T], *ctxForm.FormSubmit[T]](
		resolvers.FormDefinitionResolver, func(ctx *ctxForm.FormSubmit[T], v *FormDefinitionResolvable[T]) (*FormDefinitonConcrete[T], error) {
			r := &FormDefinitonConcrete[T]{
				Actionable:     v.Actionable,
				OperationStr:   v.OperationStr.Get(&ctx.Context),
				FieldsArr:      v.FieldsArr.Get(ctx),
				FieldsMap:      v.FieldsMap.Get(ctx),
				GridColumnsMap: v.GridColumnsMap.Get(ctx),
				FormHooksArr:   v.FormHooksArr,
				ModelDriver: v.ModelDriver.Get(&ctxDriver.Resolve{
					Context: ctx.Context,
				}),
				DisabledBool:   v.DisabledBool.Get(ctx),
				HideFooterBool: v.HideFooterBool.Get(ctx),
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
