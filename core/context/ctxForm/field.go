package ctxForm

import (
	"errors"
	"net/url"

	"github.com/iridiumgo/iridium/core"
)

// Field contains the underlying context of your form as it progresses through its lifecycle.
// You are able to access the current request, writer, model, operation, in addition to the current state of the form's data
// (changes as it progresses through it's lifecycle). You can also use the setters to set the state of other fields
// from within a form field's function callbacks (like AfterStateUpdated)

type Field[M core.Model] struct {
	FormSubmit[M]

	// Set is a function used to set a string value for a specified target.
	SetFn func(target string, value string) error

	// TODO - update to be consistent with GET. Add comments for get too.
	// SetArr sets the values of a multi-value input
	SetArrFn func(target string, value []string) error

	// GetFn retrieves the string value corresponding to the specified field by its relative path
	GetFn func(path string, validate bool) (string, error)

	// GetArrFn retrieves an array of strings for multi-value form fields.
	GetArrFn func(path string, validate bool) ([]string, error)

	// Data holds form field values as key-value pairs, of the field's name `string`, to its value `[]string`
	Data url.Values

	// WillValidate indicates whether the field will be validated during form submission.
	WillValidateBool bool
}

func (ctx *Field[M]) Get(target string) (string, error) {
	return ctx.GetFn(target, true)
}

func (ctx *Field[M]) GetArr(target string) ([]string, error) {
	return ctx.GetArrFn(target, true)
}

func (ctx *Field[M]) GetRaw(target string) (string, error) {
	return ctx.GetFn(target, false)
}

func (ctx *Field[M]) GetRawArr(target string) ([]string, error) {
	return ctx.GetArrFn(target, false)
}

func (ctx *Field[M]) Set(target string, value string) error {
	return ctx.SetFn(target, value)
}
func (ctx *Field[M]) SetArr(target string, value []string) error {
	return ctx.SetArrFn(target, value)
}
func (ctx *Field[M]) WillValidate() bool {
	return ctx.WillValidateBool
}
func (ctx *Field[M]) HasModel() bool {
	return ctx.Model != nil
}

func (ctx *Field[M]) GetModel() (*M, error) {
	if ctx.Model != nil {
		return ctx.Model, nil
	}
	return nil, errors.New("model is nil")
}
