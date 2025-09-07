package form

import (
	"net/url"

	"github.com/asosick/iridium/core/action"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/form/tree"
)

type FormDefinition[T any] struct {
	FieldsArr            []field.IFormFieldResolvable[*context.FieldContext[T]]
	HeaderActionsArr     []action.ActionResolvable[*context.FieldContext[T]]
	FormLifeCycleManager tree.FormLifecycleManager[T]
}

func NewForm[T any]() *FormDefinition[T] {
	return &FormDefinition[T]{
		FieldsArr:            make([]field.IFormFieldResolvable[*context.FieldContext[T]], 0),
		HeaderActionsArr:     make([]action.ActionResolvable[*context.FieldContext[T]], 0),
		FormLifeCycleManager: tree.FormLifecycleManager[T]{},
	}
}

func (brf *FormDefinition[T]) GetFields() []field.IFormFieldResolvable[*context.FieldContext[T]] {
	return brf.FieldsArr
}

func (brf *FormDefinition[T]) GetHeaderActions() []action.ActionResolvable[*context.FieldContext[T]] {
	return brf.HeaderActionsArr
}

func (brf *FormDefinition[T]) Schema(fields ...field.IFormFieldResolvable[*context.FieldContext[T]]) *FormDefinition[T] {
	brf.FieldsArr = fields
	return brf
}

func (brf *FormDefinition[T]) HeaderActions(actions ...action.ActionResolvable[*context.FieldContext[T]]) *FormDefinition[T] {
	brf.HeaderActionsArr = actions
	return brf
}

// func (brf *FormDefinition[T]) Resolve(model T, req *http.Request, data map[string]string) FormResolvable[T] {
//	treeForm := tree.NewTreeForm[T](brf.FieldsArr...)
//	fields := treeForm.Resolve(model, req, data)
//
//	return FormResolvable[T]{
//		FieldsArr:  fields,
//		ActionsArr: brf.HeaderActionsArr,
//	}
// }

// Lifecycle Manger Hooks
func (cf *FormDefinition[T]) MutateFormDataBeforeFill(fn func(data url.Values, ctx *context.FormSubmitContext[T]) error) *FormDefinition[T] {
	cf.FormLifeCycleManager.FormHooks.MutateFormDataBeforeFill = fn
	return cf
}

func (cf *FormDefinition[T]) AfterFill(fn func(ctx *context.FormSubmitContext[T]) error) *FormDefinition[T] {
	cf.FormLifeCycleManager.FormHooks.AfterFill = fn
	return cf
}

func (cf *FormDefinition[T]) MutateFormDataBeforeValidation(fn func(data url.Values, ctx *context.FormSubmitContext[T]) error) *FormDefinition[T] {
	cf.FormLifeCycleManager.FormHooks.MutateFormDataBeforeValidation = fn
	return cf
}

func (cf *FormDefinition[T]) PrepareForValidation(fn func(ctx *context.FormSubmitContext[T]) error) *FormDefinition[T] {
	cf.FormLifeCycleManager.FormHooks.PrepareForValidation = fn
	return cf
}

func (cf *FormDefinition[T]) AfterValidation(fn func(isValid bool, ctx *context.FormSubmitContext[T]) error) *FormDefinition[T] {
	cf.FormLifeCycleManager.FormHooks.AfterValidation = fn
	return cf
}

func (cf *FormDefinition[T]) MutateFormDataBeforeSave(fn func(data url.Values, ctx *context.FormSubmitContext[T]) error) *FormDefinition[T] {
	cf.FormLifeCycleManager.FormHooks.MutateFormDataBeforeSave = fn
	return cf
}

func (cf *FormDefinition[T]) BeforeSave(fn func(data url.Values, ctx *context.FormSubmitContext[T]) error) *FormDefinition[T] {
	cf.FormLifeCycleManager.FormHooks.BeforeSave = fn
	return cf
}

func (cf *FormDefinition[T]) AfterSave(fn func(data url.Values, ctx *context.FormSubmitContext[T]) error) *FormDefinition[T] {
	cf.FormLifeCycleManager.FormHooks.AfterSave = fn
	return cf
}

// Copy
func (brf *FormDefinition[T]) Copy() *FormDefinition[T] {
	var fields = make([]field.IFormFieldResolvable[*context.FieldContext[T]], len(brf.FieldsArr))
	for index, f := range brf.FieldsArr {
		fields[index] = f.Copy()
	}

	// Todo - implement copy for header actions
	return &FormDefinition[T]{
		FieldsArr:            fields,
		HeaderActionsArr:     brf.HeaderActionsArr,
		FormLifeCycleManager: brf.FormLifeCycleManager,
	}
}
