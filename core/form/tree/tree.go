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

func (f *FormTree[T]) Resolve(model *T, w http.ResponseWriter, req *http.Request, data url.Values, operation enum.FormOperation, fieldValidation *options.FieldValidation) field.FormResolutionResult {
	ctx := &TreeRootContext[T]{
		Context:        context.NewContext(req, w),
		ContextFactory: CreateContext(model, w, req, data, operation, fieldValidation),
	}
	return f.Schema.ResolveTree(
		ctx,
	)
}
