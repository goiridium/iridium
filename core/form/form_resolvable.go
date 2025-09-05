package form

import (
	"net/url"

	"github.com/asosick/iridium/core/action"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/form/tree"
)

type FormResolvable[T any] struct {
	FieldsArr            []field.IFormFieldResolvable[context.FieldContext[T]]
	HeaderActionsArr     []action.ActionResolvable[T]
	FormLifeCycleManager tree.FormLifecycleManager[T]
}

func NewForm[T any]() *FormResolvable[T] {
	return &FormResolvable[T]{
		FieldsArr:            make([]field.IFormFieldResolvable[context.FieldContext[T]], 0),
		HeaderActionsArr:     make([]action.ActionResolvable[T], 0),
		FormLifeCycleManager: tree.FormLifecycleManager[T]{},
	}
}

func (brf *FormResolvable[T]) GetFields() []field.IFormFieldResolvable[context.FieldContext[T]] {
	return brf.FieldsArr
}

func (brf *FormResolvable[T]) GetHeaderActions() []action.ActionResolvable[T] {
	return brf.HeaderActionsArr
}

func (brf *FormResolvable[T]) Schema(fields ...field.IFormFieldResolvable[context.FieldContext[T]]) *FormResolvable[T] {
	brf.FieldsArr = fields
	return brf
}

func (brf *FormResolvable[T]) HeaderActions(actions ...action.ActionResolvable[T]) *FormResolvable[T] {
	brf.HeaderActionsArr = actions
	return brf
}

// func (brf *FormResolvable[T]) Resolve(model T, req *http.Request, data map[string]string) FormConcrete[T] {
//	treeForm := tree.NewTreeForm[T](brf.FieldsArr...)
//	fields := treeForm.Resolve(model, req, data)
//
//	return FormConcrete[T]{
//		FieldsArr:  fields,
//		ActionsArr: brf.HeaderActionsArr,
//	}
// }

// Lifecycle Manger Hooks
func (cf *FormResolvable[T]) MutateFormDataBeforeFill(fn func(data url.Values, ctx *context.FormSubmitContext[T]) error) *FormResolvable[T] {
	cf.FormLifeCycleManager.FormHooks.MutateFormDataBeforeFill = fn
	return cf
}

func (cf *FormResolvable[T]) AfterFill(fn func(ctx *context.FormSubmitContext[T]) error) *FormResolvable[T] {
	cf.FormLifeCycleManager.FormHooks.AfterFill = fn
	return cf
}

func (cf *FormResolvable[T]) MutateFormDataBeforeValidation(fn func(data url.Values, ctx *context.FormSubmitContext[T]) error) *FormResolvable[T] {
	cf.FormLifeCycleManager.FormHooks.MutateFormDataBeforeValidation = fn
	return cf
}

func (cf *FormResolvable[T]) PrepareForValidation(fn func(ctx *context.FormSubmitContext[T]) error) *FormResolvable[T] {
	cf.FormLifeCycleManager.FormHooks.PrepareForValidation = fn
	return cf
}

func (cf *FormResolvable[T]) AfterValidation(fn func(isValid bool, ctx *context.FormSubmitContext[T]) error) *FormResolvable[T] {
	cf.FormLifeCycleManager.FormHooks.AfterValidation = fn
	return cf
}

func (cf *FormResolvable[T]) MutateFormDataBeforeSave(fn func(data url.Values, ctx *context.FormSubmitContext[T]) error) *FormResolvable[T] {
	cf.FormLifeCycleManager.FormHooks.MutateFormDataBeforeSave = fn
	return cf
}

func (cf *FormResolvable[T]) BeforeSave(fn func(data url.Values, ctx *context.FormSubmitContext[T]) error) *FormResolvable[T] {
	cf.FormLifeCycleManager.FormHooks.BeforeSave = fn
	return cf
}

func (cf *FormResolvable[T]) AfterSave(fn func(data url.Values, ctx *context.FormSubmitContext[T]) error) *FormResolvable[T] {
	cf.FormLifeCycleManager.FormHooks.AfterSave = fn
	return cf
}

// Copy
func (brf *FormResolvable[T]) Copy() *FormResolvable[T] {
	var fields = make([]field.IFormFieldResolvable[context.FieldContext[T]], len(brf.FieldsArr))
	for index, f := range brf.FieldsArr {
		fields[index] = f.Copy()
	}

	// Todo - implement copy for header actions
	return &FormResolvable[T]{
		FieldsArr:            fields,
		HeaderActionsArr:     brf.HeaderActionsArr,
		FormLifeCycleManager: brf.FormLifeCycleManager,
	}
}
