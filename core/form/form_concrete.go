package form

import (
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/enum"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/form/tree"
	"github.com/asosick/iridium/view/components/fields"
	"net/http"
	"net/url"
)

type ConcreteForm[T any] struct {
	Form           tree.FormTree[T]
	Operation      enum.FormOperation
	Route          string
	LiveRoute      string
	ActionRoute    string
	ActionCallback func(ctx context.FormSubmitContext[T], data url.Values)
	DataCallback   func(ctx context.FormSubmitContext[T]) url.Values
	ResolveSlug    func(r *http.Request) (string, error)
}

type FormBuilder[T any] struct {
}

func (fb *FormBuilder[T]) Input(name string) *fields.ResolvableInput[T, context.FieldContext[T]] {
	return fields.NewFormInput[T](name)
}

func (cf *ConcreteForm[T]) GetFormBuilder() FormBuilder[T] {
	return FormBuilder[T]{}
}

func (cf *ConcreteForm[T]) SetFields(fields ...field.ResolvableFormField[context.FieldContext[T]]) *ConcreteForm[T] {
	for _, f := range fields {
		f.ISetFormRoute(cf.Route)
	}
	cf.Form = tree.NewTreeForm[T](fields...)
	return cf
}

func NewConcreteForm[T any](name string) *ConcreteForm[T] {

	return &ConcreteForm[T]{
		Form:        tree.FormTree[T]{},
		Route:       name,
		LiveRoute:   name + "/live",
		ActionRoute: name + "/action",
		ActionCallback: func(ctx context.FormSubmitContext[T], data url.Values) {

		},
		DataCallback: func(ctx context.FormSubmitContext[T]) url.Values {
			return make(url.Values)
		},
	}
}
