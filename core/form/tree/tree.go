package tree

import (
	"errors"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/enum"
	"github.com/asosick/iridium/core/field"
	"net/http"
	"net/url"
)

type FormTree[T any] struct {
	Schema           *FormRoot[context.FieldContext[T]]
	LifecycleManager FormLifecycleManager[T]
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

func (f *FormTree[T]) ResolveWithoutValidation(model *T, w http.ResponseWriter, req *http.Request, data url.Values, operation enum.FormOperation) []field.Field {
	return f.Schema.ResolveWithContextNoValidation(
		CreateContext(model, w, req, data, operation),
	)
}

func (f *FormTree[T]) Resolve(model *T, w http.ResponseWriter, req *http.Request, data url.Values, operation enum.FormOperation) []field.Field {

	return f.Schema.ResolveWithContext(
		CreateContext(model, w, req, data, operation),
	)
}

func CreateContext[T any](model *T, w http.ResponseWriter, req *http.Request, data url.Values, operation enum.FormOperation) func(node *FormNode[context.FieldContext[T]]) *context.FieldContext[T] {
	return func(node *FormNode[context.FieldContext[T]]) *context.FieldContext[T] {
		return &context.FieldContext[T]{
			Context: context.NewContext(req, w),
			Set: func(path string, value string) error {
				targetNode, err := node.GetNode(path)
				if err != nil {
					return errors.New("Could not find field from specified path: " + path + "")
				}
				data[targetNode.FullPath] = []string{value}
				return nil
			},
			SetArr: func(path string, value []string) error {
				targetNode, err := node.GetNode(path)
				if err != nil {
					return errors.New("Could not find field from specified path: " + path + "")
				}
				data[targetNode.FullPath] = value
				return nil
			},
			Get: func(path string) (string, error) {
				targetNode, err := node.GetNode(path)
				if err != nil {
					return "", errors.New("Could not find field from specified path: " + path + "")
				}

				if val, exists := data[targetNode.FullPath]; exists {
					if len(val) > 0 {
						return val[0], nil
					}
					return "", errors.New("Could not find value for field: " + targetNode.FullPath)
				}

				val := targetNode.ResolvableField.IGetDefaultValue()
				if len(val) > 0 {
					return val[0], nil
				}
				return "", errors.New("Could not find value or default value for field: " + targetNode.FullPath)
			},
			GetArr: func(path string) ([]string, error) {
				targetNode, err := node.GetNode(path)
				if err != nil {
					return []string{}, errors.New("Could not find field from specified path: " + path + "")
				}

				if val, exists := data[targetNode.FullPath]; exists {
					return val, errors.New("Could not find value for field: " + targetNode.FullPath)
				}

				return targetNode.ResolvableField.IGetDefaultValue(), nil
			},
			Model:     model,
			Form:      model,
			Operation: operation,
		}
	}
}

func (f *FormTree[T]) Validate(model *T, w http.ResponseWriter, req *http.Request, data url.Values, operation enum.FormOperation) bool {
	return f.Schema.Validate(
		CreateContext(model, w, req, data, operation),
	)
}

func (f *FormTree[T]) ResolveAndValidate(model *T, w http.ResponseWriter, req *http.Request, data url.Values, operation enum.FormOperation) ([]field.Field, bool) {
	fields := f.Resolve(model, w, req, data, operation)
	valid := f.Validate(model, w, req, data, operation)
	return fields, valid
}
