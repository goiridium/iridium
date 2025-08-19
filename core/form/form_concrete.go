package form

import (
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/enum"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/field/components"
	"github.com/asosick/iridium/core/form/tree"
	"net/http"
	"net/url"
	"strings"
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

func (fb *FormBuilder[T]) Input(name string) *components.ResolvableInput[T, context.FieldContext[T]] {
	return components.NewFormInput[T](name)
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
	if !strings.HasPrefix(name, "/") {
		name = "/" + name
	}
	name = name + "/form"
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
		ResolveSlug: func(r *http.Request) (string, error) {
			return name, nil
		},
	}
}

func (cf *ConcreteForm[T]) SetActionCallback(fn func(ctx context.FormSubmitContext[T], data url.Values)) *ConcreteForm[T] {
	cf.ActionCallback = fn
	return cf
}

func (cf *ConcreteForm[T]) SetDataCallback(fn func(ctx context.FormSubmitContext[T]) url.Values) *ConcreteForm[T] {
	cf.DataCallback = fn
	return cf
}

func (cf *ConcreteForm[T]) SetResolveSlug(fn func(r *http.Request) (string, error)) *ConcreteForm[T] {
	cf.ResolveSlug = fn
	return cf
}

func (cf *ConcreteForm[T]) SetOperation(operation enum.FormOperation) *ConcreteForm[T] {
	cf.Operation = operation
	return cf
}
