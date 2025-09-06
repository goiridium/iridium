package form

import (
	"net/url"

	"github.com/asosick/iridium/core/action"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/form/tree"
)

type FormResolvable[Context context.CustomContext] struct {
	FieldsArr            []field.IFormFieldResolvable[Context]
	HeaderActionsArr     []action.ActionResolvable[Context]
	FormLifeCycleManager tree.FormLifecycleManager[Context]
}

func NewForm[Context context.CustomContext]() *FormResolvable[Context] {
	return &FormResolvable[Context]{
		FieldsArr:            make([]field.IFormFieldResolvable[Context], 0),
		HeaderActionsArr:     make([]action.ActionResolvable[Context], 0),
		FormLifeCycleManager: tree.FormLifecycleManager[Context]{},
	}
}

func (brf *FormResolvable[Context]) GetFields() []field.IFormFieldResolvable[Context] {
	return brf.FieldsArr
}

func (brf *FormResolvable[Context]) GetHeaderActions() []action.ActionResolvable[Context] {
	return brf.HeaderActionsArr
}

func (brf *FormResolvable[Context]) Schema(fields ...field.IFormFieldResolvable[Context]) *FormResolvable[Context] {
	brf.FieldsArr = fields
	return brf
}

func (brf *FormResolvable[Context]) HeaderActions(actions ...action.ActionResolvable[Context]) *FormResolvable[Context] {
	brf.HeaderActionsArr = actions
	return brf
}

// func (brf *FormResolvable[Context]) Resolve(model T, req *http.Request, data map[string]string) FormConcrete[Context] {
//	treeForm := tree.NewTreeForm[Context](brf.FieldsArr...)
//	fields := treeForm.Resolve(model, req, data)
//
//	return FormConcrete[Context]{
//		FieldsArr:  fields,
//		ActionsArr: brf.HeaderActionsArr,
//	}
// }

// Lifecycle Manger Hooks
func (cf *FormResolvable[Context]) MutateFormDataBeforeFill(fn func(data url.Values, ctx *context.FormSubmitContext[Context]) error) *FormResolvable[Context] {
	cf.FormLifeCycleManager.FormHooks.MutateFormDataBeforeFill = fn
	return cf
}

func (cf *FormResolvable[Context]) AfterFill(fn func(ctx *context.FormSubmitContext[Context]) error) *FormResolvable[Context] {
	cf.FormLifeCycleManager.FormHooks.AfterFill = fn
	return cf
}

func (cf *FormResolvable[Context]) MutateFormDataBeforeValidation(fn func(data url.Values, ctx *context.FormSubmitContext[Context]) error) *FormResolvable[Context] {
	cf.FormLifeCycleManager.FormHooks.MutateFormDataBeforeValidation = fn
	return cf
}

func (cf *FormResolvable[Context]) PrepareForValidation(fn func(ctx *context.FormSubmitContext[Context]) error) *FormResolvable[Context] {
	cf.FormLifeCycleManager.FormHooks.PrepareForValidation = fn
	return cf
}

func (cf *FormResolvable[Context]) AfterValidation(fn func(isValid bool, ctx *context.FormSubmitContext[Context]) error) *FormResolvable[Context] {
	cf.FormLifeCycleManager.FormHooks.AfterValidation = fn
	return cf
}

func (cf *FormResolvable[Context]) MutateFormDataBeforeSave(fn func(data url.Values, ctx *context.FormSubmitContext[Context]) error) *FormResolvable[Context] {
	cf.FormLifeCycleManager.FormHooks.MutateFormDataBeforeSave = fn
	return cf
}

func (cf *FormResolvable[Context]) BeforeSave(fn func(data url.Values, ctx *context.FormSubmitContext[Context]) error) *FormResolvable[Context] {
	cf.FormLifeCycleManager.FormHooks.BeforeSave = fn
	return cf
}

func (cf *FormResolvable[Context]) AfterSave(fn func(data url.Values, ctx *context.FormSubmitContext[Context]) error) *FormResolvable[Context] {
	cf.FormLifeCycleManager.FormHooks.AfterSave = fn
	return cf
}

// Copy
func (brf *FormResolvable[Context]) Copy() *FormResolvable[Context] {
	var fields = make([]field.IFormFieldResolvable[Context], len(brf.FieldsArr))
	for index, f := range brf.FieldsArr {
		fields[index] = f.Copy()
	}

	// Todo - implement copy for header actions
	return &FormResolvable[Context]{
		FieldsArr:            fields,
		HeaderActionsArr:     brf.HeaderActionsArr,
		FormLifeCycleManager: brf.FormLifeCycleManager,
	}
}
