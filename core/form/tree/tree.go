package tree

import (
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/enum"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/network/helpers"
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

func (f *FormTree[T]) ResolveWithoutValidation(model *T, w http.ResponseWriter, req *http.Request, data helpers.FormValues, operation enum.FormOperation) []field.Field {
	return f.Schema.ResolveWithContextNoValidation(
		createContext(model, w, req, data, operation),
	)
}

func (f *FormTree[T]) Resolve(model *T, w http.ResponseWriter, req *http.Request, data helpers.FormValues, operation enum.FormOperation) []field.Field {
	return f.Schema.ResolveWithContext(
		createContext(model, w, req, data, operation),
	)
}

func createContext[T any](model *T, w http.ResponseWriter, req *http.Request, data helpers.FormValues, operation enum.FormOperation) func(node *FormNode[context.FieldContext[T]]) *context.FieldContext[T] {
	return func(node *FormNode[context.FieldContext[T]]) *context.FieldContext[T] {
		return &context.FieldContext[T]{
			Context: context.NewContext(req, w),
			Set: func(path string, value string) {
				targetNode, err := node.GetNode(path)
				if err != nil {
					return
				}
				data[targetNode.FullPath] = []string{value}
			},
			SetArr: func(path string, value []string) {
				targetNode, err := node.GetNode(path)
				if err != nil {
					return
				}
				data[targetNode.FullPath] = value
			},
			Get: func(path string) string {
				targetNode, err := node.GetNode(path)
				if err != nil {
					return ""
				}

				if val, exists := data[targetNode.FullPath]; exists {
					if len(val) > 0 {
						return val[0]
					}
					return ""
				}

				val := targetNode.ResolvableField.IGetDefaultValue()
				if len(val) > 0 {
					return val[0]
				}
				return ""
			},
			GetArr: func(path string) []string {
				targetNode, err := node.GetNode(path)
				if err != nil {
					return []string{}
				}

				if val, exists := data[targetNode.FullPath]; exists {
					return val
				}

				return targetNode.ResolvableField.IGetDefaultValue()
			},
			Model:     model,
			Form:      model,
			Operation: operation,
		}
	}
}

func (f *FormTree[T]) Validate(model *T, w http.ResponseWriter, req *http.Request, data helpers.FormValues, operation enum.FormOperation) bool {
	return f.Schema.Validate(
		createContext(model, w, req, data, operation),
	)
}

func (f *FormTree[T]) ResolveAndValidate(model *T, w http.ResponseWriter, req *http.Request, data helpers.FormValues, operation enum.FormOperation) ([]field.Field, bool) {
	fields := f.Resolve(model, w, req, data, operation)
	valid := f.Validate(model, w, req, data, operation)
	return fields, valid
}
