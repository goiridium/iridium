package form

import (
	"github.com/asosick/iridium/core/action"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field"
)

type ResolvableForm[T any] struct {
	Fields        []field.ResolvableFormField[context.FieldContext[T]]
	HeaderActions []action.ResolvableAction[T]
}

func NewForm[T any]() *ResolvableForm[T] {
	return &ResolvableForm[T]{
		Fields:        make([]field.ResolvableFormField[context.FieldContext[T]], 0),
		HeaderActions: make([]action.ResolvableAction[T], 0),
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
