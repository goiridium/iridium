package form

import (
	"iridium/core/action"
	"iridium/core/context"
	"iridium/core/field"
	"iridium/core/form/tree"
	"net/http"
)

type BaseResourceForm[T any] struct {
	Fields        []field.ResolvableField[context.FieldContext[T]]
	HeaderActions []action.ConcreteAction[T]
}

func NewForm[T any]() *BaseResourceForm[T] {
	return &BaseResourceForm[T]{
		Fields:        make([]field.ResolvableField[context.FieldContext[T]], 0),
		HeaderActions: make([]action.ConcreteAction[T], 0),
	}
}

func (brf *BaseResourceForm[T]) GetFields() []field.ResolvableField[context.FieldContext[T]] {
	return brf.Fields
}

func (brf *BaseResourceForm[T]) GetHeaderActions() []action.ConcreteAction[T] {
	return brf.HeaderActions
}

func (brf *BaseResourceForm[T]) SetFields(fields ...field.ResolvableField[context.FieldContext[T]]) *BaseResourceForm[T] {
	brf.Fields = fields
	return brf
}

func (brf *BaseResourceForm[T]) SetHeaderActions(actions ...action.ConcreteAction[T]) *BaseResourceForm[T] {
	brf.HeaderActions = actions
	return brf
}

func (brf *BaseResourceForm[T]) Resolve(model T, req *http.Request, data map[string]string) CoreForm[T] {
	treeForm := tree.NewTreeForm[T](brf.Fields...)
	fields := treeForm.Resolve(model, req, data)

	return CoreForm[T]{
		Fields:  fields,
		Actions: brf.HeaderActions,
	}
}
