package core

import (
	"fmt"
	"github.com/a-h/templ"
	"iridium/core/context"
	"net/http"
)

type Form[T any] interface {
	GetSchema() *FormTree[context.FieldContext[T]]
	GetFlatSchema() map[string]ResolvableField[context.FieldContext[T]]
	Resolve(model T, req *http.Request) []Field
	RenderComponents(model T, req *http.Request) []templ.Component
	GetHeaderActions() []*CoreAction[T]
}

type BaseForm[T any] struct {
	Schema        *FormTree[context.FieldContext[T]]
	HeaderActions []*CoreAction[T]
}

func NewForm[T any](fields ...ResolvableField[context.FieldContext[T]]) *BaseForm[T] {
	formTree := NewFormTree(fields)
	formTree.Populate(fields)
	return &BaseForm[T]{
		Schema: formTree,
	}
}

func (f *BaseForm[T]) GetSchema() *FormTree[context.FieldContext[T]] {
	return f.Schema
}

func (f *BaseForm[T]) GetFlatSchema() map[string]ResolvableField[context.FieldContext[T]] {
	return f.Schema.FlattenedPaths()
}

func (f *BaseForm[T]) Resolve(model T, req *http.Request) []Field {
	return f.Schema.ResolveWithContext(func(node *FormNode[context.FieldContext[T]]) *context.FieldContext[T] {
		return &context.FieldContext[T]{
			Set: func(target string, value interface{}) {
				node.Set(target, fmt.Sprintf("%v", value))
			},
			Get: func() interface{} {
				// Return the current field's value
				if node.ResolvableField != nil {
					return node.ResolvableField.GetKey()
				}
				return nil
			},
			Request: req,
			Model:   model,
		}
	})
}

func (f *BaseForm[T]) RenderComponents(model T, req *http.Request) []templ.Component {
	resolvedFields := f.Resolve(model, req)
	var components []templ.Component

	for _, field := range resolvedFields {
		components = append(components, field.Component())
	}

	return components
}

func (f *BaseForm[T]) GetHeaderActions() []*CoreAction[T] {
	return f.HeaderActions
}

func (f *BaseForm[T]) SetHeaderActions(actions ...*CoreAction[T]) *BaseForm[T] {
	f.HeaderActions = actions
	return f
}
