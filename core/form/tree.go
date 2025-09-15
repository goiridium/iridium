package form

import (
	"github.com/asosick/iridium/core/field"
)

type FormTree[T any] struct {
	Schema *FormRoot[T]
}

func NewTreeForm[T any](fields ...field.IFormFieldResolvable[T]) FormTree[T] {
	formTree := NewFormTree(fields)

	return FormTree[T]{
		Schema: formTree,
	}
}

func (f *FormTree[T]) GetSchema() *FormRoot[T] {
	return f.Schema
}

func (f *FormTree[T]) GetFlatSchema() map[string]field.IFormFieldResolvable[T] {
	return f.Schema.FlattenedPaths()
}
