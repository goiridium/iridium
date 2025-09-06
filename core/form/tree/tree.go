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
