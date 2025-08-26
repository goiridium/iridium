package form

import (
	"github.com/asosick/iridium/core/action"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/form/tree"
	"net/url"
)

type ResolvableForm[T any] struct {
	Fields               []field.ResolvableFormField[context.FieldContext[T]]
	HeaderActions        []action.ResolvableAction[T]
	FormLifeCycleManager tree.FormLifecycleManager[T]
}

func NewForm[T any]() *ResolvableForm[T] {
	return &ResolvableForm[T]{
		Fields:               make([]field.ResolvableFormField[context.FieldContext[T]], 0),
		HeaderActions:        make([]action.ResolvableAction[T], 0),
		FormLifeCycleManager: tree.FormLifecycleManager[T]{},
	}
}

func (brf *ResolvableForm[T]) GetFields() []field.ResolvableFormField[context.FieldContext[T]] {
	return brf.Fields
}

func (brf *ResolvableForm[T]) GetHeaderActions() []action.ResolvableAction[T] {
	return brf.HeaderActions
}

func (brf *ResolvableForm[T]) SetFields(fields ...field.ResolvableFormField[context.FieldContext[T]]) *ResolvableForm[T] {
	brf.Fields = fields
	return brf
}

func (brf *ResolvableForm[T]) SetHeaderActions(actions ...action.ResolvableAction[T]) *ResolvableForm[T] {
	brf.HeaderActions = actions
	return brf
}

//func (brf *ResolvableForm[T]) Resolve(model T, req *http.Request, data map[string]string) ConcreteForm[T] {
//	treeForm := tree.NewTreeForm[T](brf.Fields...)
//	fields := treeForm.Resolve(model, req, data)
//
//	return ConcreteForm[T]{
//		Fields:  fields,
//		Actions: brf.HeaderActions,
//	}
//}

// Lifecycle Manger Hooks
func (cf *ResolvableForm[T]) SetMutateFormDataBeforeFill(fn func(data url.Values, ctx *context.FormSubmitContext[T]) error) *ResolvableForm[T] {
	cf.FormLifeCycleManager.FormHooks.MutateFormDataBeforeFill = fn
	return cf
}

func (cf *ResolvableForm[T]) SetAfterFill(fn func(ctx *context.FormSubmitContext[T]) error) *ResolvableForm[T] {
	cf.FormLifeCycleManager.FormHooks.AfterFill = fn
	return cf
}

func (cf *ResolvableForm[T]) SetMutateFormDataBeforeValidation(fn func(data url.Values, ctx *context.FormSubmitContext[T]) error) *ResolvableForm[T] {
	cf.FormLifeCycleManager.FormHooks.MutateFormDataBeforeValidation = fn
	return cf
}

func (cf *ResolvableForm[T]) SetPrepareForValidation(fn func(ctx *context.FormSubmitContext[T]) error) *ResolvableForm[T] {
	cf.FormLifeCycleManager.FormHooks.PrepareForValidation = fn
	return cf
}

func (cf *ResolvableForm[T]) SetAfterValidation(fn func(isValid bool, ctx *context.FormSubmitContext[T]) error) *ResolvableForm[T] {
	cf.FormLifeCycleManager.FormHooks.AfterValidation = fn
	return cf
}

func (cf *ResolvableForm[T]) MutateFormDataBeforeSave(fn func(data url.Values, ctx *context.FormSubmitContext[T]) error) *ResolvableForm[T] {
	cf.FormLifeCycleManager.FormHooks.MutateFormDataBeforeSave = fn
	return cf
}

func (cf *ResolvableForm[T]) SetBeforeSave(fn func(data url.Values, ctx *context.FormSubmitContext[T]) error) *ResolvableForm[T] {
	cf.FormLifeCycleManager.FormHooks.BeforeSave = fn
	return cf
}

func (cf *ResolvableForm[T]) SetAfterSave(fn func(data url.Values, ctx *context.FormSubmitContext[T]) error) *ResolvableForm[T] {
	cf.FormLifeCycleManager.FormHooks.AfterSave = fn
	return cf
}

// Copy
func (brf *ResolvableForm[T]) Copy() *ResolvableForm[T] {
	var fields = make([]field.ResolvableFormField[context.FieldContext[T]], len(brf.Fields))
	for index, f := range brf.Fields {
		fields[index] = f.Copy()
	}

	// Todo - implement copy for header actions
	return &ResolvableForm[T]{
		Fields:               fields,
		HeaderActions:        brf.HeaderActions,
		FormLifeCycleManager: brf.FormLifeCycleManager,
	}
}
