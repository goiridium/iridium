package context

import (
	"errors"
	"github.com/iridiumgo/iridium/core"
	"net/url"
)

// FieldContext contains the underlying context of your form as it progresses through its lifecycle.
// You are able to access the current request, writer, model, operation, in addition to the current state of the form's data
// (changes as it progresses through it's lifecycle). You can also use the setters to set the state of other fields
// from within a form field's function callbacks (like AfterStateUpdated)
type FieldContext[M core.Model] struct {
	FormSubmitContext[M]

	// Set is a function used to set a string value for a specified target.
	Set func(target string, value string) error

	// SetArr sets the values of a multi-value input
	SetArr func(target string, value []string) error

	// Get retrieves the string value corresponding to the specified field by its relative path
	Get func(path string) (string, error)

	// GetArr retrieves an array of strings for multi-value form fields.
	GetArr func(path string) ([]string, error)

	// Data holds form field values as key-value pairs, of the field's name `string`, to its value `[]string`
	Data url.Values

	// WillValidate indicates whether the field will be validated during form submission.
	WillValidate bool
}

func (ctx *FieldContext[M]) HasModel() bool {
	return ctx.Model != nil
}

func (ctx *FieldContext[M]) GetModel() (M, error) {
	if ctx.Model != nil {
		return ctx.Model, nil
	}
	return *new(M), errors.New("model is nil")
}
