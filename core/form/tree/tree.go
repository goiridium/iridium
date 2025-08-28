package tree

import (
	"errors"
	"net/http"
	"net/url"

	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/enum"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/form/options"
	"github.com/asosick/iridium/core/logger"
)

type FormTree[T any] struct {
	Schema           *FormRoot[context.FieldContext[T]]
	LifecycleManager FormLifecycleManager[T]
}

func NewTreeForm[T any](fields ...field.ResolvableFormField[context.FieldContext[T]]) FormTree[T] {
	formTree := NewFormTree(fields)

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

func (f *FormTree[T]) Resolve(model *T, w http.ResponseWriter, req *http.Request, data url.Values, operation enum.FormOperation, fieldValidation *options.FieldValidation) []field.Field {

	return f.Schema.ResolveWithContext(
		CreateContext(model, w, req, data, operation, fieldValidation),
	)
}

func CreateContext[T any](model *T, w http.ResponseWriter, req *http.Request, data url.Values, operation enum.FormOperation, fieldValidation *options.FieldValidation) func(node *FormNode[context.FieldContext[T]]) *context.FieldContext[T] {
	// Create a context factory that can be used recursively
	var ctxFactory func(node *FormNode[context.FieldContext[T]]) *context.FieldContext[T]

	ctxFactory = func(node *FormNode[context.FieldContext[T]]) *context.FieldContext[T] {
		requiresValidation := fieldValidation.RequiresValidation(node.FullPath)
		logger.Warn("Requires Validation: %s, for field name %s", requiresValidation, node.FullPath)
		return &context.FieldContext[T]{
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

func (f *FormTree[T]) Validate(model *T, w http.ResponseWriter, req *http.Request, data url.Values, operation enum.FormOperation) bool {
	return f.Schema.Validate(
		CreateContext(model, w, req, data, operation, options.NewIncludeAllFieldValidation()),
	)
}

func (f *FormTree[T]) ResolveAndValidate(model *T, w http.ResponseWriter, req *http.Request, data url.Values, operation enum.FormOperation) ([]field.Field, bool) {
	fields := f.Resolve(model, w, req, data, operation, options.NewIncludeAllFieldValidation())
	valid := f.Validate(model, w, req, data, operation)
	return fields, valid
}
