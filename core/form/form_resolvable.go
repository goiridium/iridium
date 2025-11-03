package form

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/enum"
)

type FormResolvable[T any] struct {
	FormDefinition *FormDefinition[T]
	Operation      enum.FormOperation
	FormRoute      string
	LiveRoute      string
	ActionRoute    string
	ResolveSlug    func(r *http.Request) (string, error)
}

func NewResolvableForm[T any](slugPrefix string, formDefinition *FormDefinition[T]) *FormResolvable[T] {
	formName := slugPrefix
	if !strings.HasPrefix(formName, "/") {
		formName = "/" + formName
	}

	// Apply new slug prefix to all fields
	for _, f := range formDefinition.FieldsArr {
		f.ISetFormRoute(func(r *http.Request) (string, error) {
			return formName, nil
		})
	}

	return &FormResolvable[T]{
		FormDefinition: formDefinition,
		FormRoute:      formName + "/form",
		LiveRoute:      formName + "/live",
		ActionRoute:    formName + "/action",
		ResolveSlug: func(r *http.Request) (string, error) {
			return formName + "/action", nil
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

// Resolvers

func (cf *FormResolvable[T]) ResolveComponentRaw(w http.ResponseWriter, r *http.Request) (templ.Component, error) {
	comp, err := bootstrap.ResolveComponentFromResolvableWithRequest[*FormResolvable[T], *FormConcrete, *context.FormSubmitContext[T]](
		w, r, resolvers.FormResolverFill, views.FormViewBase, cf,
	)
	return comp, err
}

func (cf *FormResolvable[T]) ResolveBase(ctx *context.FormSubmitContext[T]) *FormConcrete {
	return bootstrap.MustResolveConcreteWithContext[*FormResolvable[T], *FormConcrete, *context.FormSubmitContext[T]](
		ctx, resolvers.FormResolverFill, cf,
	)
}

func (cf *FormResolvable[T]) ResolveLive(ctx *context.FormSubmitContext[T]) *FormConcrete {
	return bootstrap.MustResolveConcreteWithContext[*FormResolvable[T], *FormConcrete, *context.FormSubmitContext[T]](
		ctx, resolvers.FormResolverLive, cf,
	)
}

func (cf *FormResolvable[T]) ResolveAction(ctx *context.FormSubmitContext[T]) *templ.Component {
	return bootstrap.MustResolveConcreteWithContext[*FormResolvable[T], *templ.Component, *context.FormSubmitContext[T]](
		ctx, resolvers.FormResolverAction, cf,
	)
}
