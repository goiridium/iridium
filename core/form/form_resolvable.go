package form

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/enum"
)

type FormResolvable[T any] struct {
	// FormLifeCycleManager tree.FormLifecycleManager[T]
	// Fields      []field.IFormFieldResolvable[T]
	FormDefinition FormDefinition[T]
	Operation      enum.FormOperation
	Route          string
	LiveRoute      string
	ActionRoute    string
	ResolveSlug    func(r *http.Request) (string, error)
	ActionCallback func(ctx *context.FormSubmitContext[T], data url.Values) error
	DataCallback   func(ctx *context.FormSubmitContext[T]) (url.Values, error)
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
		ActionCallback: func(ctx *context.FormSubmitContext[T], data url.Values) error {
			return nil
		},
		DataCallback: func(ctx *context.FormSubmitContext[T]) (url.Values, error) {
			return make(url.Values), nil
		},
		ResolveSlug: func(r *http.Request) (string, error) {
			return name, nil
		},
	}
}

func (cf *FormResolvable[T]) SetActionCallback(fn func(ctx *context.FormSubmitContext[T], data url.Values) error) *FormResolvable[T] {
	cf.ActionCallback = fn
	return cf
}

func (cf *FormResolvable[T]) SetDataCallback(fn func(ctx *context.FormSubmitContext[T]) (url.Values, error)) *FormResolvable[T] {
	cf.DataCallback = fn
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
