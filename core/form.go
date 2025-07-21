package core

import (
	"iridium/core/context"
)

type Form[T any] interface {
	GetSchema() FormTree[context.FieldContext[T]]
}

type BaseForm[T any] struct {
	Schema FormTree[context.FieldContext[T]]
}

func NewForm[T any](fields ...ResolvableField[context.FieldContext[T]]) *BaseForm[T] {
	formTree := NewFormTree(fields)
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

func (f *BaseForm[T]) Render(context *context.FieldContext[T]) {
	for _, field := range f.Schema.Root {
		field.Component(context)
	}
}
