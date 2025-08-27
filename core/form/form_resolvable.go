package form

import (
	"github.com/asosick/iridium/core/action"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/form/tree"
	"net/url"
)

type ResolvableForm[T any] struct {
	FieldsArr            []field.ResolvableFormField[context.FieldContext[T]]
	HeaderActionsArr     []action.ResolvableAction[T]
	FormLifeCycleManager tree.FormLifecycleManager[T]
}

func NewForm[T any]() *ResolvableForm[T] {
	return &ResolvableForm[T]{
		FieldsArr:            make([]field.ResolvableFormField[context.FieldContext[T]], 0),
		HeaderActionsArr:     make([]action.ResolvableAction[T], 0),
		FormLifeCycleManager: tree.FormLifecycleManager[T]{},
	}
}

func (brf *ResolvableForm[T]) GetFields() []field.ResolvableFormField[context.FieldContext[T]] {
	return brf.FieldsArr
}

func (brf *ResolvableForm[T]) GetHeaderActions() []action.ResolvableAction[T] {
	return brf.HeaderActionsArr
}

func (brf *ResolvableForm[T]) Schema(fields ...field.ResolvableFormField[context.FieldContext[T]]) *ResolvableForm[T] {
	brf.FieldsArr = fields
	return brf
}

func (brf *ResolvableForm[T]) HeaderActions(actions ...action.ResolvableAction[T]) *ResolvableForm[T] {
	brf.HeaderActionsArr = actions
	return brf
}

//func (brf *ResolvableForm[T]) Resolve(model T, req *http.Request, data map[string]string) ConcreteForm[T] {
//	treeForm := tree.NewTreeForm[T](brf.FieldsArr...)
//	fields := treeForm.Resolve(model, req, data)
//
//	return ConcreteForm[T]{
//		FieldsArr:  fields,
//		ActionsArr: brf.HeaderActionsArr,
//	}
//}

// Lifecycle Manger Hooks
func (cf *ResolvableForm[T]) MutateFormDataBeforeFill(fn func(data url.Values, ctx *context.FormSubmitContext[T]) error) *ResolvableForm[T] {
	cf.FormLifeCycleManager.FormHooks.MutateFormDataBeforeFill = fn
	return cf
}

func (cf *ResolvableForm[T]) AfterFill(fn func(ctx *context.FormSubmitContext[T]) error) *ResolvableForm[T] {
	cf.FormLifeCycleManager.FormHooks.AfterFill = fn
	return cf
}

func (cf *ResolvableForm[T]) MutateFormDataBeforeValidation(fn func(data url.Values, ctx *context.FormSubmitContext[T]) error) *ResolvableForm[T] {
	cf.FormLifeCycleManager.FormHooks.MutateFormDataBeforeValidation = fn
	return cf
}

func (cf *ResolvableForm[T]) PrepareForValidation(fn func(ctx *context.FormSubmitContext[T]) error) *ResolvableForm[T] {
	cf.FormLifeCycleManager.FormHooks.PrepareForValidation = fn
	return cf
}

func (cf *ResolvableForm[T]) AfterValidation(fn func(isValid bool, ctx *context.FormSubmitContext[T]) error) *ResolvableForm[T] {
	cf.FormLifeCycleManager.FormHooks.AfterValidation = fn
	return cf
}

func (cf *ResolvableForm[T]) MutateFormDataBeforeSave(fn func(data url.Values, ctx *context.FormSubmitContext[T]) error) *ResolvableForm[T] {
	cf.FormLifeCycleManager.FormHooks.MutateFormDataBeforeSave = fn
	return cf
}

func (cf *ResolvableForm[T]) BeforeSave(fn func(data url.Values, ctx *context.FormSubmitContext[T]) error) *ResolvableForm[T] {
	cf.FormLifeCycleManager.FormHooks.BeforeSave = fn
	return cf
}

func (cf *ResolvableForm[T]) AfterSave(fn func(data url.Values, ctx *context.FormSubmitContext[T]) error) *ResolvableForm[T] {
	cf.FormLifeCycleManager.FormHooks.AfterSave = fn
	return cf
}

// Copy
func (brf *ResolvableForm[T]) Copy() *ResolvableForm[T] {
	var fields = make([]field.ResolvableFormField[context.FieldContext[T]], len(brf.FieldsArr))
	for index, f := range brf.FieldsArr {
		fields[index] = f.Copy()
	}

	// Todo - implement copy for header actions
	return &ResolvableForm[T]{
		FieldsArr:            fields,
		HeaderActionsArr:     brf.HeaderActionsArr,
		FormLifeCycleManager: brf.FormLifeCycleManager,
	}
}
