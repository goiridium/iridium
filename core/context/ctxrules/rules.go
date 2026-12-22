package ctxrules

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"time"
)

// ICtxRule is what a validation rule is given: the form's other values, and
// the request the rule runs for.
type ICtxRule interface {
	Get(path string) (string, error)
	GetArr(path string) ([]string, error)
	GetRaw(path string) (string, error)
	GetRawArr(path string) ([]string, error)
	WillValidate() bool
	// GetRequest is the request the rule runs for: a rule that queries the
	// database, or needs the signed-in user or the request's language, reads
	// them through it. See Context.
	GetRequest() *http.Request
}

// Context returns the context of the request ctx's rule runs for, so a rule
// can pass it to a query: the database it finds there, the request's
// cancellation and its trace. Outside a request (a rule called directly, as
// in a test) it is context.Background().
func Context(ctx ICtxRule) context.Context {
	if ctx != nil {
		if r := ctx.GetRequest(); r != nil {
			return r.Context()
		}
	}
	return context.Background()
}

// IValueReader is implemented by rule contexts that can read the form's
// values as typed values: GetValue reads the value at path as typ (a
// types.Value type), validated and decoded by that field, as a field
// context's Get does. It is for code that fills a struct by reflection, such
// as a framework checking the form with a struct of its own.
//
// Rules are not given the form's typed model: they judge the raw input,
// before a model can hold it ("abc" for a number), and ICtxRule stays
// untyped so a rule is built once rather than once per model.
type IValueReader interface {
	GetValue(path string, typ reflect.Type) (any, error)
}

// ErrNoValueReader is Value's error for a rule context that isn't an
// IValueReader.
var ErrNoValueReader = errors.New("ctxrules: the rule's context reads no typed values")

// ErrNoField is wrapped by the error of a read, a write or a PathOf that
// names no field of the form: a path that leads nowhere, a repeater row that
// doesn't exist, or a data path the form has no field for. Test for it with
// errors.Is. ctxform.ErrNoField is the same error.
var ErrNoField = errors.New("the form has no field there")

// IPathFinder is implemented by rule contexts that can find a field by its
// data path: the path of its value in the model ("Address.City",
// "Items[1].Name"), whatever layouts the field sits in. PathOf returns the
// path to it that Get, GetRawArr and Value take.
type IPathFinder interface {
	PathOf(dataPath string) (string, error)
}

// ErrNoPathFinder is PathOf's error for a rule context that isn't an
// IPathFinder.
var ErrNoPathFinder = errors.New("ctxrules: the rule's context finds no fields by data path")

// PathOf returns the path from ctx to the field whose value is at dataPath
// in the model, through ctx's IPathFinder (see there), or ErrNoPathFinder.
// The error wraps ErrNoField when the form has no field there.
func PathOf(ctx ICtxRule, dataPath string) (string, error) {
	finder, ok := ctx.(IPathFinder)
	if !ok {
		return "", ErrNoPathFinder
	}
	return finder.PathOf(dataPath)
}

// Value reads the value at path as typ through ctx's IValueReader (see
// there), or returns ErrNoValueReader.
func Value(ctx ICtxRule, path string, typ reflect.Type) (any, error) {
	reader, ok := ctx.(IValueReader)
	if !ok {
		return nil, ErrNoValueReader
	}
	return reader.GetValue(path, typ)
}

// IFieldLabeler is implemented by rule contexts that can name another field
// of the form by its label, for a message that refers to it. The path is
// read as ICtxRule.Get reads it (relative inside a repeater row).
type IFieldLabeler interface {
	FieldLabel(path string) (string, bool)
}

// IValidationMessages is implemented by rule contexts whose field gives some
// validation messages its own wording (a form field's ValidationMessages).
// ValidationMessage returns the field's message for a catalogue key, such as
// "validation.required", and whether it has one. rules.Message reads it.
type IValidationMessages interface {
	ValidationMessage(key string) (string, bool)
}

// IDateTimeStateParser is implemented by field contexts that can interpret a
// timezone-free browser value using the field's configured location.
type IDateTimeStateParser interface {
	ParseDateTimeState(value string) (time.Time, error)
}

// IDateTimeStateFormatter is implemented by field contexts that can write a
// time the way the field holds it: as wall-clock time in its location.
type IDateTimeStateFormatter interface {
	FormatDateTimeState(value time.Time) (string, error)
}
