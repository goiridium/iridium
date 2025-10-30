package form

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/enum"
)

type FormResolvable[T any] struct {
	FormDefinition FormDefinition[T]
	Operation      enum.FormOperation
	Route          string
	LiveRoute      string
	ActionRoute    string
	ResolveSlug    func(r *http.Request) (string, error)
}

func NewConcreteForm[T any](name string) *FormResolvable[T] {
	if !strings.HasPrefix(name, "/") {
		name = "/" + name
	}
	name = name + "/form"
	return &FormResolvable[T]{
		FormDefinition: FormDefinition[T]{},
		Route:          name,
		LiveRoute:      name + "/live",
		ActionRoute:    name + "/action",
		ResolveSlug: func(r *http.Request) (string, error) {
			return name + "/action", nil
		},
	}
}

func (cf *FormResolvable[T]) SetActionCallback(fn func(ctx *context.FormSubmitContext[T], data url.Values) error) *FormResolvable[T] {
	cf.FormDefinition.ActionCallbackFn = fn
	return cf
}

func (cf *FormResolvable[T]) SetDataCallback(fn func(ctx *context.FormSubmitContext[T]) (url.Values, error)) *FormResolvable[T] {
	cf.FormDefinition.DataCallbackFn = fn
	return cf
}

func (cf *FormResolvable[T]) SetResolveSlug(fn func(r *http.Request) (string, error)) *FormResolvable[T] {
	cf.ResolveSlug = fn
	return cf
}

func (cf *FormResolvable[T]) SetOperation(operation enum.FormOperation) *FormResolvable[T] {
	cf.Operation = operation
	return cf
}

// Lifecycle Manager
func (cf *FormResolvable[T]) SetFormDefinition(def FormDefinition[T]) *FormResolvable[T] {
	cf.FormDefinition = def
	return cf
}
