package form

import (
	"iridium/core/context"
	"iridium/core/field"
	"net/http"
)

type BaseForm[T any] struct {
	Schema *FormTree[context.FieldContext[T]]
}

func NewTreeForm[T any](fields ...field.ResolvableField[context.FieldContext[T]]) BaseForm[T] {
	formTree := NewFormTree(fields)
	formTree.Populate(fields)
	return BaseForm[T]{
		Schema: formTree,
	}
}

func (f *BaseForm[T]) GetSchema() *FormTree[context.FieldContext[T]] {
	return f.Schema
}

func (f *BaseForm[T]) GetFlatSchema() map[string]field.ResolvableField[context.FieldContext[T]] {
	return f.Schema.FlattenedPaths()
}

func (f *BaseForm[T]) Resolve(model T, req *http.Request, data map[string]string) []field.Field {
	return f.Schema.ResolveWithContext(
		createContext(model, req, data),
	)
}

func createContext[T any](model T, req *http.Request, data map[string]string) func(node *FormNode[context.FieldContext[T]]) *context.FieldContext[T] {
	return func(node *FormNode[context.FieldContext[T]]) *context.FieldContext[T] {
		return &context.FieldContext[T]{
			Set: func(path string, value string) {
				targetNode, err := node.GetNode(path)
				if err != nil {
					return
				}
				data[targetNode.FullPath] = value
			},
			Get: func(path string) any {
				targetNode, err := node.GetNode(path)
				if err != nil {
					return nil
				}

				if val, exists := data[targetNode.FullPath]; exists {
					return val
				}

				return targetNode.ResolvableField.IGetDefaultValue()
			},
			Request: req,
			Model:   model,
		}
	}
}

func (f *BaseForm[T]) Validate(model T, req *http.Request, data map[string]string) bool {
	return f.Schema.Validate(
		createContext(model, req, data),
	)
}
