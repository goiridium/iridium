package tree

import (
	"errors"
	"net/http"
	"net/url"

	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/enum"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/form/options"
)

type FormTree[T any] struct {
	Schema *FormRoot[T]
}

func NewTreeForm[Context context.CustomContext](fields ...field.IFormFieldResolvable[Context]) FormTree[Context] {
	formTree := NewFormTree(fields)

	return FormTree[Context]{
		Schema: formTree,
	}
}

func (f *FormTree[Context]) GetSchema() *FormRoot[Context] {
	return f.Schema
}

func (f *FormTree[Context]) GetFlatSchema() map[string]field.IFormFieldResolvable[Context] {
	return f.Schema.FlattenedPaths()
}

func (f *FormTree[Context]) Resolve(model *T, w http.ResponseWriter, req *http.Request, data url.Values, operation enum.FormOperation, fieldValidation *options.FieldValidation) []field.IField {

	return f.Schema.ResolveTree(
		CreateContext(model, w, req, data, operation, fieldValidation),
	)
}

func CreateContext[Context context.CustomContext](model *T, w http.ResponseWriter, req *http.Request, data url.Values, operation enum.FormOperation, fieldValidation *options.FieldValidation) func(node *FormNode[*context.FieldContext[Context]]) *context.FieldContext[Context] {
	// Create a context factory that can be used recursively for chained AfterStateUpdated calls.
	var ctxFactory func(node *FormNode[*context.FieldContext[Context]]) *context.FieldContext[Context]

	ctxFactory = func(node *FormNode[*context.FieldContext[Context]]) *context.FieldContext[Context] {
		requiresValidation := fieldValidation.RequiresValidation(node.FullPath)
		return &context.FieldContext[Context]{
			Context: context.NewContext(req, w),
			Set: func(path string, value string) error {
				targetNode, err := node.GetNode(path)
				if err != nil {
					return errors.New("Could not find field from specified path: " + path + "")
				}
				newState := []string{value}
				data[targetNode.FullPath] = newState

				// create recursive context
				if targetNode.ResolvableField != nil {
					afterStateUpdatedFn := targetNode.ResolvableField.GetAfterStateUpdated()
					if afterStateUpdatedFn != nil {
						// Todo - leaning towards a single source of truth is better than mutating this var in place.
						// Like some sort of lifetime object source of thruth
						fieldValidation.Fields = append(fieldValidation.Fields, targetNode.FullPath)
						targetCtx := ctxFactory(targetNode)
						updatedState, err := afterStateUpdatedFn(newState, targetCtx)
						if err != nil {
							return err
						}
						data[targetNode.FullPath] = updatedState
					}
				}

				return nil
			},
			SetArr: func(path string, value []string) error {
				targetNode, err := node.GetNode(path)
				if err != nil {
					return errors.New("Could not find field from specified path: " + path + "")
				}
				data[targetNode.FullPath] = value

				// create recursive context
				if targetNode.ResolvableField != nil {
					afterStateUpdatedFn := targetNode.ResolvableField.GetAfterStateUpdated()
					if afterStateUpdatedFn != nil {
						targetCtx := ctxFactory(targetNode)
						updatedState, err := afterStateUpdatedFn(value, targetCtx)
						if err != nil {
							return err
						}
						data[targetNode.FullPath] = updatedState
					}
				}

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
					return val, nil
				}

				return targetNode.ResolvableField.IGetDefaultValue(), nil
			},
			Model:        model,
			Operation:    operation,
			Data:         data,
			WillValidate: requiresValidation,
		}
	}

	return ctxFactory
}

func (f *FormTree[Context]) Validate(model *T, w http.ResponseWriter, req *http.Request, data url.Values, operation enum.FormOperation) bool {
	return f.Schema.Validate(
		CreateContext(model, w, req, data, operation, options.NewIncludeAllFieldValidation()),
	)
}

// Todo - this requires reparsing the form twice. This can be fixed to be a single pass through instead of two.

func (f *FormTree[Context]) ResolveAndValidate(model *T, w http.ResponseWriter, req *http.Request, data url.Values, operation enum.FormOperation) ([]field.IField, bool) {
	fields := f.Resolve(model, w, req, data, operation, options.NewIncludeAllFieldValidation())
	valid := f.Validate(model, w, req, data, operation)
	return fields, valid
}
