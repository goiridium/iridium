package form

import (
	"net/url"

	"github.com/asosick/iridium/core/action"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/form/tree"
)

type FormDefinition[Context context.CustomContext] struct {
	FieldsArr            []field.IFormFieldResolvable[Context]
	HeaderActionsArr     []action.ActionResolvable[Context]
	FormLifeCycleManager tree.FormLifecycleManager[Context]
}

func NewForm[Context context.CustomContext]() *FormDefinition[Context] {
	return &FormDefinition[Context]{
		FieldsArr:            make([]field.IFormFieldResolvable[Context], 0),
		HeaderActionsArr:     make([]action.ActionResolvable[Context], 0),
		FormLifeCycleManager: tree.FormLifecycleManager[Context]{},
	}
}

func (brf *FormDefinition[Context]) GetFields() []field.IFormFieldResolvable[Context] {
	return brf.FieldsArr
}

func (brf *FormDefinition[Context]) GetHeaderActions() []action.ActionResolvable[Context] {
	return brf.HeaderActionsArr
}

func (brf *FormDefinition[Context]) Schema(fields ...field.IFormFieldResolvable[Context]) *FormDefinition[Context] {
	brf.FieldsArr = fields
	return brf
}

func (brf *FormDefinition[Context]) HeaderActions(actions ...action.ActionResolvable[Context]) *FormDefinition[Context] {
	brf.HeaderActionsArr = actions
	return brf
}

// func (brf *FormDefinition[Context]) Resolve(model T, req *http.Request, data map[string]string) FormResolvable[Context] {
//	treeForm := tree.NewTreeForm[Context](brf.FieldsArr...)
//	fields := treeForm.Resolve(model, req, data)
//
//	return FormResolvable[Context]{
//		FieldsArr:  fields,
//		ActionsArr: brf.HeaderActionsArr,
//	}
// }

// Lifecycle Manger Hooks
func (cf *FormDefinition[Context]) MutateFormDataBeforeFill(fn func(data url.Values, ctx *context.FormSubmitContext[Context]) error) *FormDefinition[Context] {
	cf.FormLifeCycleManager.FormHooks.MutateFormDataBeforeFill = fn
	return cf
}

func (cf *FormDefinition[Context]) AfterFill(fn func(ctx *context.FormSubmitContext[Context]) error) *FormDefinition[Context] {
	cf.FormLifeCycleManager.FormHooks.AfterFill = fn
	return cf
}

func (cf *FormDefinition[Context]) MutateFormDataBeforeValidation(fn func(data url.Values, ctx *context.FormSubmitContext[Context]) error) *FormDefinition[Context] {
	cf.FormLifeCycleManager.FormHooks.MutateFormDataBeforeValidation = fn
	return cf
}

func (cf *FormDefinition[Context]) PrepareForValidation(fn func(ctx *context.FormSubmitContext[Context]) error) *FormDefinition[Context] {
	cf.FormLifeCycleManager.FormHooks.PrepareForValidation = fn
	return cf
}

func (cf *FormDefinition[Context]) AfterValidation(fn func(isValid bool, ctx *context.FormSubmitContext[Context]) error) *FormDefinition[Context] {
	cf.FormLifeCycleManager.FormHooks.AfterValidation = fn
	return cf
}

func (cf *FormDefinition[Context]) MutateFormDataBeforeSave(fn func(data url.Values, ctx *context.FormSubmitContext[Context]) error) *FormDefinition[Context] {
	cf.FormLifeCycleManager.FormHooks.MutateFormDataBeforeSave = fn
	return cf
}

func (cf *FormDefinition[Context]) BeforeSave(fn func(data url.Values, ctx *context.FormSubmitContext[Context]) error) *FormDefinition[Context] {
	cf.FormLifeCycleManager.FormHooks.BeforeSave = fn
	return cf
}

func (cf *FormDefinition[Context]) AfterSave(fn func(data url.Values, ctx *context.FormSubmitContext[Context]) error) *FormDefinition[Context] {
	cf.FormLifeCycleManager.FormHooks.AfterSave = fn
	return cf
}

// Copy
func (brf *FormDefinition[Context]) Copy() *FormDefinition[Context] {
	var fields = make([]field.IFormFieldResolvable[Context], len(brf.FieldsArr))
	for index, f := range brf.FieldsArr {
		fields[index] = f.Copy()
	}

	// Todo - implement copy for header actions
	return &FormDefinition[Context]{
		FieldsArr:            fields,
		HeaderActionsArr:     brf.HeaderActionsArr,
		FormLifeCycleManager: brf.FormLifeCycleManager,
	}
}
