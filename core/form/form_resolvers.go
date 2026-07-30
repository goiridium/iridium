package form

import (
	stdctx "context"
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
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/enum"
	field2 "github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/fieldUtil"
	util2 "github.com/iridiumgo/iridium/core/files/util"
	"github.com/iridiumgo/iridium/core/form/options"
	"github.com/iridiumgo/iridium/core/iridium/id"
	"github.com/iridiumgo/iridium/core/tools"
	"github.com/iridiumgo/iridium/network/helpers"
	"github.com/iridiumgo/iridium/network/sse"
)

// resolveAndStashFEID resolves this render's effective front-end id once and
// stashes it on the request context (ctxkeys.FEIDResolved) before the form
// lifecycle runs. The per-field live routes are generated mid-lifecycle and
// read that stashed value (see attributes.liveFEID) so a live update echoes the
// SAME id the form was rendered with — preserving any grouping prefix instead
// of collapsing to a bare host override. Returns the concrete FEIDable to embed
// in the rendered instance.
func resolveAndStashFEID[T core.Model](ctx *ctxForm.FormSubmit[T], v *FormResolvable[T]) *id.FEIDable {
	feid := v.FEIDable.ResolveFEID(&ctx.Context)
	if ctx.Request != nil {
		ctx.Request = ctx.Request.WithContext(stdctx.WithValue(ctx.Request.Context(), ctxkeys.FEIDResolved, feid))
	}
	return id.StaticFEIDable(feid)
}

func hasNavigationResponse(header http.Header) bool {
	return header.Get("HX-Location") != "" ||
		header.Get("HX-Redirect") != "" ||
		header.Get("Location") != ""
}

func markValidationResponse[T core.Model](ctx *ctxForm.FormSubmit[T]) {
	if ctx.Writer == nil {
		return
	}

	ctx.Writer.Header().Set("X-Iridium-Validation", "true")
	ctx.Writer.WriteHeader(http.StatusUnprocessableEntity)
}

func RegisterFormResolver[T core.Model]() {
	registerFormResolverOnce[*FormResolvable[T]](func() {
		registerFormResolver[T]()
	})
}

func registerFormResolver[T core.Model]() {
	bootstrap.RegisterContextFactory[*FormResolvable[T], *ctxForm.FormSubmit[T]](
		resolvers.FormResolverFill,
		func(w http.ResponseWriter, r *http.Request, v *FormResolvable[T]) (*ctxForm.FormSubmit[T], error) {
			drFn := v.FormDefinition.ModelDriver
			dr := drFn.Get(ctxDriver.NewResolveContext(w, r))
			op := v.FormDefinition.OperationStr.Get(new(context.NewContext(r, w)))
			relationships := tools.MapStrKeysArr(v.FormDefinition.FieldRelationships)
			model, targetId, err := driver.GetModelFromRequest(r, dr, relationships...)
			if err != nil {
				return nil, err
			}
			return ctxForm.NewFormSubmitContextWithTargetID[T](r, w, model, op, targetId, dr, relationships...), nil
		},
	)
	bootstrap.RegisterContextFactory[*FormResolvable[T], *ctxForm.FormSubmit[T]](
		resolvers.FormResolverLive,
		func(w http.ResponseWriter, r *http.Request, v *FormResolvable[T]) (*ctxForm.FormSubmit[T], error) {
			drFn := v.FormDefinition.ModelDriver
			dr := drFn.Get(ctxDriver.NewResolveContext(w, r))
			op := v.FormDefinition.OperationStr.Get(new(context.NewContext(r, w)))
			relationships := tools.MapStrKeysArr(v.FormDefinition.FieldRelationships)
			model, targetId, err := driver.GetModelFromRequest(r, dr, relationships...)
			if err != nil {
				return nil, err
			}
			return ctxForm.NewFormSubmitContextWithTargetID[T](r, w, model, op, targetId, dr, relationships...), nil
		},
	)
	bootstrap.RegisterContextFactory[*FormResolvable[T], *ctxForm.FormSubmit[T]](
		resolvers.FormResolverAction,
		func(w http.ResponseWriter, r *http.Request, v *FormResolvable[T]) (*ctxForm.FormSubmit[T], error) {
			drFn := v.FormDefinition.ModelDriver
			dr := drFn.Get(ctxDriver.NewResolveContext(w, r))
			op := v.FormDefinition.OperationStr.Get(new(context.NewContext(r, w)))
			relationships := tools.MapStrKeysArr(v.FormDefinition.FieldRelationships)
			model, targetId, err := driver.GetModelFromRequest(r, dr, relationships...)
			if err != nil {
				return nil, err
			}
			return ctxForm.NewFormSubmitContextWithTargetID[T](r, w, model, op, targetId, dr, relationships...), nil
		},
	)

	// Main form render
	bootstrap.RegisterContextResolver[*FormResolvable[T], *FormConcrete, *ctxForm.FormSubmit[T]](
		resolvers.FormResolverFill,
		func(ctx *ctxForm.FormSubmit[T], v *FormResolvable[T]) (*FormConcrete, error) {
			data, err := v.FormDefinition.FormHooksArr.Fill(ctx)
			if err != nil {
				return nil, err
			}
			if data == nil {
				data = url.Values{}
			}
			ctx.Data = data

			// Resolve form instance
			formDefinition := v.FormDefinition.Resolve(ctx)

			// Resolve the feid once and stash it before the lifecycle runs so the
			// fields' live routes echo the same id (see resolveAndStashFEID).
			feIDable := resolveAndStashFEID(ctx, v)
			recordMetadata := resolveRecordChangeMetadata(ctx, formDefinition.WarnOnRecordChangeBool, data)

			lifecycleManager := NewFormLifecycleManager(
				formDefinition, data, ctx, options.NewIgnoreAllFieldValidation(),
			)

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
			}

			submitVisible := formDefinition.OperationStr != enum.FormOperationView.String()

			actionRoute, liveRoute, dataRoute := v.ResolveSlugs(ctx)

			// Get Slugs

			// Bound the field's columns to the grid's max columns
			for _, field := range result.Fields {
				fieldUtil.ConstrainColumnSpans(formDefinition.GridColumnsMap, field)
			}
			return withResolvedRecordChangeMetadata(&FormConcrete{
				FEIDable:                 feIDable,
				FieldsArr:                result.Fields,
				ActionRouteStr:           actionRoute,
				LiveRouteStr:             liveRoute,
				DataRouteStr:             dataRoute,
				SubmitVisibleBool:        submitVisible,
				GridColumnsMap:           formDefinition.GridColumnsMap,
				DisabledBool:             formDefinition.DisabledBool,
				HideFooterBool:           formDefinition.HideFooterBool,
				ModalHeaderObj:           v.ModalHeaderObj,
				SubmitLabelStr:           v.SubmitLabelStr,
				SubmitTooltipStr:         v.SubmitTooltipStr,
				RequiresConfirmationBool: formDefinition.RequiresConfirmationBool,
				ConfirmationTitleStr:     formDefinition.ConfirmationTitleStr,
				ConfirmationMessageStr:   formDefinition.ConfirmationMessageStr,
			}, recordMetadata), nil
		},
	)

	// Live handler
	bootstrap.RegisterContextResolver[*FormResolvable[T], *FormConcrete, *ctxForm.FormSubmit[T]](
		resolvers.FormResolverLive,
		func(ctx *ctxForm.FormSubmit[T], v *FormResolvable[T]) (*FormConcrete, error) {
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
				data.Values.Set(core.GetIDFieldName[T](), ctx.TargetID)
			}

			// Resolve form instance after request data is available so
			// per-render callbacks can inspect the current field state.
			formDefinition := v.FormDefinition.Resolve(ctx)

			if formDefinition.DisabledBool {
				return nil, errors.New("Form is disabled")
			}

			// Resolve the feid once and stash it before the lifecycle runs so the
			// fields' live routes echo the same id (see resolveAndStashFEID).
			feIDable := resolveAndStashFEID(ctx, v)
			recordMetadata := resolveRecordChangeMetadata(ctx, formDefinition.WarnOnRecordChangeBool, data.Values)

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
				// Halt: toast already shown by ctx.Halt; re-render the resolved
				// form instead of a 500. Other errors still bubble.
				var he *HaltError
				if !errors.As(err, &he) || results == nil {
					return nil, err
				}
			}

			submitVisible := formDefinition.OperationStr != enum.FormOperationView.String()

			actionRoute, liveRoute, dataRoute := v.ResolveSlugs(ctx)

			// Bound the field's columns to the grid's max columns
			for _, field := range results.Fields {
				fieldUtil.ConstrainColumnSpans(formDefinition.GridColumnsMap, field)
			}

			// Combine the user's touched fields and any touched fields from the resolution set
			touched := results.TouchedFields.Union(data.TouchedFields)

			if !results.AllValidationPassed {
				markValidationResponse(ctx)
			}

			return withResolvedRecordChangeMetadata(&FormConcrete{
				FEIDable:                 feIDable,
				FieldsArr:                results.Fields,
				ActionRouteStr:           actionRoute,
				LiveRouteStr:             liveRoute,
				DataRouteStr:             dataRoute,
				SubmitVisibleBool:        submitVisible,
				GridColumnsMap:           formDefinition.GridColumnsMap,
				DisabledBool:             formDefinition.DisabledBool,
				TouchedFields:            touched.ToSlice(),
				HideFooterBool:           formDefinition.HideFooterBool,
				ModalHeaderObj:           v.ModalHeaderObj,
				SubmitLabelStr:           v.SubmitLabelStr,
				SubmitTooltipStr:         v.SubmitTooltipStr,
				RequiresConfirmationBool: formDefinition.RequiresConfirmationBool,
				ConfirmationTitleStr:     formDefinition.ConfirmationTitleStr,
				ConfirmationMessageStr:   formDefinition.ConfirmationMessageStr,
			}, recordMetadata), nil
		},
	)

	// Action submit
	bootstrap.RegisterContextResolver[*FormResolvable[T], *FormConcrete, *ctxForm.FormSubmit[T]](
		resolvers.FormResolverAction,
		func(ctx *ctxForm.FormSubmit[T], v *FormResolvable[T]) (*FormConcrete, error) {
			data, err := helpers.GetFormData(ctx.Request)
			if err != nil {
				return nil, err
			}
			ctx.Data = data.Values
			confirmed := data.Values.Get(confirmationFieldName) == confirmationFieldValue
			// Set the model id if the type is not ANY
			t := reflect.TypeFor[T]()
			if t.Kind() == reflect.Ptr {
				t = t.Elem()
			}
			switch t.Kind() {
			case reflect.Struct:
				data.Values.Set(core.GetIDFieldName[T](), ctx.TargetID)
			}

			// Resolve form instance after request data is available so
			// per-render callbacks can inspect the current field state.
			formDefinition := v.FormDefinition.Resolve(ctx)

			if formDefinition.DisabledBool {
				return nil, errors.New("Form is disabled")
			}

			// Resolve the feid once and stash it before the lifecycle runs so the
			// fields' live routes echo the same id (see resolveAndStashFEID).
			feIDable := resolveAndStashFEID(ctx, v)
			recordMetadata := resolveRecordChangeMetadata(ctx, formDefinition.WarnOnRecordChangeBool, data.Values)

			lifecycleManager := NewFormLifecycleManager(
				formDefinition, data.Values, ctx, options.NewIncludeAllFieldValidation(),
			)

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
			}
			// Bound the field's columns to the grid's max columns
			for _, field := range results.Fields {
				fieldUtil.ConstrainColumnSpans(formDefinition.GridColumnsMap, field)
			}

			if halted || !results.AllValidationPassed {
				actionRoute, liveRoute, dataRoute := v.ResolveSlugs(ctx)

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
					TouchedFields:            data.TouchedFields.ToSlice(),
					HideFooterBool:           formDefinition.HideFooterBool,
					ModalHeaderObj:           v.ModalHeaderObj,
					SubmitLabelStr:           v.SubmitLabelStr,
					SubmitTooltipStr:         v.SubmitTooltipStr,
					RequiresConfirmationBool: formDefinition.RequiresConfirmationBool,
					ConfirmationTitleStr:     formDefinition.ConfirmationTitleStr,
					ConfirmationMessageStr:   formDefinition.ConfirmationMessageStr,
				}, recordMetadata)
				return concrete, nil
			}

			requiresConfirmation := v.FormDefinition.RequiresConfirmationBool.Get(ctx)
			if requiresConfirmation && !confirmed {
				title := v.FormDefinition.ConfirmationTitleStr.Get(ctx)
				if title == "" {
					title = defaultConfirmationTitle
				}
				message := v.FormDefinition.ConfirmationMessageStr.Get(ctx)
				if message == "" {
					message = defaultConfirmationMessage
				}

				ctx.AppendHXTrigger(confirmationEventName, map[string]string{
					"title":   title,
					"message": message,
				})
				ctx.Writer.Header().Set("HX-Reswap", "none")
				return &FormConcrete{FEIDable: feIDable}, nil
			}

			results, err = lifecycleManager.RunPreparedActionLifecycle()
			if err != nil {
				return nil, err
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
						if !util2.ValidateFilenameOnly(fileId) {
							return &FormConcrete{}, errors.New("Invalid file path")
						}
						err := uploader.GetFilePondDriver().MoveProcessed(fileId, concreteFileUploader.PathStr)
						if err != nil {
							return nil, err
						}
					}

				}
			}

			if formDefinition.WarnOnRecordChangeBool && ctx.TargetID != "" {
				if prefix := v.FEIDable.Prefix; prefix != "" {
					sse.GlobalBroker.RecordChangedFromFormByFEIDPrefix(prefix, ctx.TargetID, recordMetadata.instanceID)
				} else {
					sse.GlobalBroker.RecordChangedFromForm(feIDable.GetFEID(), ctx.TargetID, recordMetadata.instanceID)
				}
			}

			if formDefinition.ReloadAfterSubmitBool && !hasNavigationResponse(ctx.Writer.Header()) {
				ctx.Reload()
			}

			// TODO - this needs to be placed into an action callback not a resolver.
			ctx.AppendHXTrigger("iridium:modal-close", nil)
			return &FormConcrete{
				FEIDable: feIDable,
			}, nil
		},
	)

	bootstrap.RegisterContextResolver[*FormDefinitionResolvable[T], *FormDefinitonConcrete[T], *ctxForm.FormSubmit[T]](
		resolvers.FormDefinitionResolver, func(ctx *ctxForm.FormSubmit[T], v *FormDefinitionResolvable[T]) (*FormDefinitonConcrete[T], error) {
			if v.WarnOnRecordChangeBool && !v.HasExplicitFEIDBool {
				return nil, errors.New("WarnOnRecordChange requires an explicit FEID")
			}
			requiresConfirmation := v.RequiresConfirmationBool.GetStatic()
			confirmationTitle := v.ConfirmationTitleStr.GetStatic()
			confirmationMessage := v.ConfirmationMessageStr.GetStatic()
			if requiresConfirmation {
				if confirmationTitle == "" {
					confirmationTitle = defaultConfirmationTitle
				}
				if confirmationMessage == "" {
					confirmationMessage = defaultConfirmationMessage
				}
			}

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
				DisabledBool:                v.DisabledBool.Get(ctx),
				HideFooterBool:              v.HideFooterBool.Get(ctx),
				ReloadAfterSubmitBool:       v.ReloadAfterSubmitBool.Get(ctx),
				WarnOnRecordChangeBool:      v.WarnOnRecordChangeBool,
				SuccessNotificationObj:      v.SuccessNotificationObj,
				SuccessNotificationDisabled: v.SuccessNotificationDisabled,
				RequiresConfirmationBool:    requiresConfirmation,
				ConfirmationTitleStr:        confirmationTitle,
				ConfirmationMessageStr:      confirmationMessage,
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
