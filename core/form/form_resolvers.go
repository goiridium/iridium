package form

import (
	stdctx "context"
	"errors"
	"net/http"
	"net/url"
	"reflect"

	"github.com/a-h/templ"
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
	"github.com/iridiumgo/iridium/i18n"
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

func newFormSubmitContext[T core.Model](
	w http.ResponseWriter,
	r *http.Request,
	v *FormResolvable[T],
) (*ctxForm.FormSubmit[T], error) {
	dr, err := v.FormDefinition.ModelDriver.Resolve(ctxDriver.NewResolveContext(w, r))
	if err != nil {
		return nil, err
	}
	op := v.FormDefinition.OperationStr.Get(new(context.NewContext(r, w)))
	relationships := tools.MapStrKeysArr(v.FormDefinition.FieldRelationships)
	targetID := r.PathValue(v.RecordParamStr)

	var model *T
	fillModel := v.FormDefinition.FormHooksArr.FillModel
	if fillModel == nil {
		model, targetID, err = driver.GetModelFromRequest(r, v.RecordParamStr, dr, relationships...)
		if err != nil {
			return nil, err
		}
	}

	ctx := ctxForm.NewFormSubmitContextWithTargetID[T](r, w, model, op, targetID, dr, relationships...)
	ctx.RecordParamStr = v.RecordParamStr
	if fillModel != nil {
		ctx.SetRecordResolver(func() (*T, error) {
			return fillModel(ctx)
		})
	}
	return ctx, nil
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
			return newFormSubmitContext(w, r, v)
		},
	)
	bootstrap.RegisterContextFactory[*FormResolvable[T], *ctxForm.FormSubmit[T]](
		resolvers.FormResolverLive,
		func(w http.ResponseWriter, r *http.Request, v *FormResolvable[T]) (*ctxForm.FormSubmit[T], error) {
			return newFormSubmitContext(w, r, v)
		},
	)
	bootstrap.RegisterContextFactory[*FormResolvable[T], *ctxForm.FormSubmit[T]](
		resolvers.FormResolverAction,
		func(w http.ResponseWriter, r *http.Request, v *FormResolvable[T]) (*ctxForm.FormSubmit[T], error) {
			return newFormSubmitContext(w, r, v)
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
			recordMetadata := resolveRecordChangeMetadata(ctx, data)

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

			actionRoute, liveRoute, dataRoute, err := v.ResolveSlugs(ctx)
			if err != nil {
				return nil, err
			}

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
				CardBool:                 formDefinition.CardBool,
				HideFooterBool:           formDefinition.HideFooterBool,
				ModalHeaderObj:           v.ModalHeaderObj,
				SubmitLabelStr:           v.resolveSubmitLabel(formDefinition.SubmitLabelStr),
				SubmitTooltipStr:         v.resolveSubmitTooltip(formDefinition.SubmitTooltipStr),
				SubmitButtonComponent:    formDefinition.SubmitButtonComponent,
				RequiresConfirmationBool: formDefinition.RequiresConfirmationBool,
				ConfirmationTitleStr:     formDefinition.ConfirmationTitleStr,
				ConfirmationMessageStr:   formDefinition.ConfirmationMessageStr,
				WarnOnUnsavedChangesBool: formDefinition.WarnOnUnsavedChangesBool,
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
			recordMetadata := resolveRecordChangeMetadata(ctx, data.Values)

			changedFieldName := ctx.Request.Header.Get("X-Iridium-Field")
			if changedFieldName == "" {
				return &FormConcrete{}, errors.New("missing X-Iridium-Field header")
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

			actionRoute, liveRoute, dataRoute, err := v.ResolveSlugs(ctx)
			if err != nil {
				return nil, err
			}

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
				CardBool:                 formDefinition.CardBool,
				TouchedFields:            touched.ToSlice(),
				HideFooterBool:           formDefinition.HideFooterBool,
				ModalHeaderObj:           v.ModalHeaderObj,
				SubmitLabelStr:           v.resolveSubmitLabel(formDefinition.SubmitLabelStr),
				SubmitTooltipStr:         v.resolveSubmitTooltip(formDefinition.SubmitTooltipStr),
				SubmitButtonComponent:    formDefinition.SubmitButtonComponent,
				RequiresConfirmationBool: formDefinition.RequiresConfirmationBool,
				ConfirmationTitleStr:     formDefinition.ConfirmationTitleStr,
				ConfirmationMessageStr:   formDefinition.ConfirmationMessageStr,
				WarnOnUnsavedChangesBool: formDefinition.WarnOnUnsavedChangesBool,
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
			recordMetadata := resolveRecordChangeMetadata(ctx, data.Values)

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
				actionRoute, liveRoute, dataRoute, err := v.ResolveSlugs(ctx)
				if err != nil {
					return nil, err
				}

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
					CardBool:                 formDefinition.CardBool,
					TouchedFields:            data.TouchedFields.ToSlice(),
					HideFooterBool:           formDefinition.HideFooterBool,
					ModalHeaderObj:           v.ModalHeaderObj,
					SubmitLabelStr:           v.resolveSubmitLabel(formDefinition.SubmitLabelStr),
					SubmitTooltipStr:         v.resolveSubmitTooltip(formDefinition.SubmitTooltipStr),
					SubmitButtonComponent:    formDefinition.SubmitButtonComponent,
					RequiresConfirmationBool: formDefinition.RequiresConfirmationBool,
					ConfirmationTitleStr:     formDefinition.ConfirmationTitleStr,
					ConfirmationMessageStr:   formDefinition.ConfirmationMessageStr,
					WarnOnUnsavedChangesBool: formDefinition.WarnOnUnsavedChangesBool,
				}, recordMetadata)
				return concrete, nil
			}

			requiresConfirmation := v.FormDefinition.RequiresConfirmationBool.Get(ctx)
			if requiresConfirmation && !confirmed {
				title := v.FormDefinition.ConfirmationTitleStr.Get(ctx)
				if title == "" {
					title = i18n.T(ctx, defaultConfirmationTitleKey)
				}
				message := v.FormDefinition.ConfirmationMessageStr.Get(ctx)
				if message == "" {
					message = i18n.T(ctx, defaultConfirmationMessageKey)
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
					dataPath := field.GetDataPath()
					treePath := field.GetTreePath()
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
					for _, fileID := range id {
						if fileID == "" {
							continue
						}
						// validate the id here to prevent attacks...
						if !util2.ValidateFilenameOnly(fileID) {
							return &FormConcrete{}, errors.New("Invalid file path")
						}
						err := uploader.GetFilePondDriver().MoveProcessed(fileID, concreteFileUploader.PathStr)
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

			navigationResponse := hasNavigationResponse(ctx.Writer.Header())
			var rerendered *FormConcrete
			if formDefinition.RerenderAfterSubmitBool && !navigationResponse {
				actionRoute, liveRoute, dataRoute, err := v.ResolveSlugs(ctx)
				if err != nil {
					return nil, err
				}
				submitVisible := formDefinition.OperationStr != enum.FormOperationView.String()
				rerendered = withResolvedRecordChangeMetadata(&FormConcrete{
					FEIDable:                 feIDable,
					FieldsArr:                results.Fields,
					ActionRouteStr:           actionRoute,
					LiveRouteStr:             liveRoute,
					DataRouteStr:             dataRoute,
					SubmitVisibleBool:        submitVisible,
					GridColumnsMap:           formDefinition.GridColumnsMap,
					DisabledBool:             formDefinition.DisabledBool,
					CardBool:                 formDefinition.CardBool,
					TouchedFields:            data.TouchedFields.ToSlice(),
					HideFooterBool:           formDefinition.HideFooterBool,
					ModalHeaderObj:           v.ModalHeaderObj,
					SubmitLabelStr:           v.resolveSubmitLabel(formDefinition.SubmitLabelStr),
					SubmitTooltipStr:         v.resolveSubmitTooltip(formDefinition.SubmitTooltipStr),
					SubmitButtonComponent:    formDefinition.SubmitButtonComponent,
					RequiresConfirmationBool: formDefinition.RequiresConfirmationBool,
					ConfirmationTitleStr:     formDefinition.ConfirmationTitleStr,
					ConfirmationMessageStr:   formDefinition.ConfirmationMessageStr,
					WarnOnUnsavedChangesBool: formDefinition.WarnOnUnsavedChangesBool,
				}, recordMetadata)
			} else if v.ModalHeaderObj != nil && !navigationResponse {
				// Modal forms normally refresh the table body and let the modal-close
				// trigger hide the dialog. Record-page modals can opt into reloading
				// their hosting page when the changed content is outside a table.
				if formDefinition.ReloadModalParentAfterSubmitBool {
					ctx.Reload()
				} else {
					ctx.Writer.Header().Set("HX-Reswap", "none")
					ctx.AppendHXTrigger("refresh-table", nil)
				}
			} else if formDefinition.ReloadAfterSubmitBool && !navigationResponse {
				ctx.Reload()
			}

			// A successful submit has saved the values that made the form dirty. The
			// modal can close without asking whether those values should be discarded.
			ctx.AppendHXTrigger("iridium:modal-close", map[string]bool{"skipUnsaved": true})
			if rerendered != nil {
				return rerendered, nil
			}
			return &FormConcrete{
				FEIDable: feIDable,
			}, nil
		},
	)

	bootstrap.RegisterContextResolver[*FormDefinitionResolvable[T], *FormDefinitionConcrete[T], *ctxForm.FormSubmit[T]](
		resolvers.FormDefinitionResolver, func(ctx *ctxForm.FormSubmit[T], v *FormDefinitionResolvable[T]) (*FormDefinitionConcrete[T], error) {
			if v.WarnOnRecordChangeBool && !v.HasExplicitFEIDBool {
				return nil, errors.New("WarnOnRecordChange requires an explicit FEID")
			}
			requiresConfirmation := v.RequiresConfirmationBool.GetStatic()
			confirmationTitle := v.ConfirmationTitleStr.GetStatic()
			confirmationMessage := v.ConfirmationMessageStr.GetStatic()
			if requiresConfirmation {
				if confirmationTitle == "" {
					confirmationTitle = i18n.T(ctx, defaultConfirmationTitleKey)
				}
				if confirmationMessage == "" {
					confirmationMessage = i18n.T(ctx, defaultConfirmationMessageKey)
				}
			}

			fields, fieldsMap := v.resolveFieldsAndMap(ctx)
			modelDriver, err := v.ModelDriver.Resolve(&ctxDriver.Resolve{Context: ctx.Context})
			if err != nil {
				return nil, err
			}
			var submitButtonComponent templ.Component
			if v.SubmitButtonResolverFn != nil {
				submitButtonComponent = v.SubmitButtonResolverFn(ctx)
			}
			r := &FormDefinitionConcrete[T]{
				Actionable:                       v.Actionable,
				OperationStr:                     v.OperationStr.Get(&ctx.Context),
				FieldsArr:                        fields,
				FieldsMap:                        fieldsMap,
				GridColumnsMap:                   v.GridColumnsMap.Get(ctx),
				FormHooksArr:                     v.FormHooksArr,
				ModelDriver:                      modelDriver,
				DisabledBool:                     v.DisabledBool.Get(ctx),
				CardBool:                         v.CardBool.Get(ctx),
				HideFooterBool:                   v.HideFooterBool.Get(ctx),
				ReloadAfterSubmitBool:            v.ReloadAfterSubmitBool.Get(ctx),
				ReloadModalParentAfterSubmitBool: v.ReloadModalParentAfterSubmitBool.Get(ctx),
				RerenderAfterSubmitBool:          v.RerenderAfterSubmitBool.Get(ctx),
				WarnOnRecordChangeBool:           v.WarnOnRecordChangeBool,
				SuccessNotificationObj:           v.SuccessNotificationObj,
				SuccessNotificationDisabled:      v.SuccessNotificationDisabled,
				RequiresConfirmationBool:         requiresConfirmation,
				ConfirmationTitleStr:             confirmationTitle,
				ConfirmationMessageStr:           confirmationMessage,
				SubmitLabelStr:                   v.SubmitLabelStr.Get(ctx),
				SubmitTooltipStr:                 v.SubmitTooltipStr.Get(ctx),
				SubmitButtonComponent:            submitButtonComponent,
				WarnOnUnsavedChangesBool:         v.warnOnUnsavedChangesEnabled(),
			}
			// Disable all fields if form is disabled
			if r.DisabledBool {
				for _, f := range r.FieldsMap {
					f.Disable()
				}
			}

			return r, nil
		},
	)
}
