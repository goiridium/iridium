package tree

import (
	"iridium/core/context"
	"iridium/core/field"
	"net/http"
)

type FormTree[T any] struct {
	Schema *FormRoot[context.FieldContext[T]]
}

func NewTreeForm[T any](fields ...field.ResolvableFormField[context.FieldContext[T]]) FormTree[T] {
	formTree := NewFormTree(fields)
	formTree.Populate(fields)
	return FormTree[T]{
		Schema: formTree,
	}
}

func (f *FormTree[T]) GetSchema() *FormRoot[context.FieldContext[T]] {
	return f.Schema
}

func (f *FormTree[T]) GetFlatSchema() map[string]field.ResolvableFormField[context.FieldContext[T]] {
	return f.Schema.FlattenedPaths()
}

func (f *FormTree[T]) ResolveWithoutValidation(model T, req *http.Request, data map[string]string) []field.Field {
	return f.Schema.ResolveWithContextNoValidation(
		createContext(model, req, data),
	)
}

func (f *FormTree[T]) Resolve(model T, req *http.Request, data map[string]string) []field.Field {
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

func (f *FormTree[T]) Validate(model T, req *http.Request, data map[string]string) bool {
	return f.Schema.Validate(
		createContext(model, req, data),
	)
}

func (f *FormTree[T]) ResolveAndValidate(model T, req *http.Request, data map[string]string) ([]field.Field, bool) {
	fields := f.Resolve(model, req, data)
	valid := f.Validate(model, req, data)
	return fields, valid
}
