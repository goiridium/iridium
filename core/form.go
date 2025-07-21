package core

import (
	"iridium/core/context"
	"iridium/core/pipeline"
)

type Form[T any] interface {
	GetSchema() pipeline.FormTree[context.FieldContext[T]]
}

type BaseForm[T any] struct {
	Schema []ResolvableField[context.FieldContext[T]]
}

func NewForm[T any](fields ...ResolvableField[context.FieldContext[T]]) *BaseForm[T] {
	formTree := pipeline.NewFormTree(fields)
	formTree.Populate(fields)
	return &BaseForm[T]{
		Schema: fields,
	}
}

func (f *BaseForm[T]) GetSchema() []ResolvableField[context.FieldContext[T]] {
	return f.Schema
}

func (f *BaseForm[T]) SetSchema(schema ...ResolvableField[context.FieldContext[T]]) *BaseForm[T] {
	f.Schema = schema
	return f
}

func (f *BaseForm[T]) Resolve(context *context.FieldContext[T]) {

}
