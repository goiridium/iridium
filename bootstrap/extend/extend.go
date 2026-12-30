// Package extend is what a package calls to add a component of its own to
// Iridium: a custom field, widget or block with its own builder, resolver
// and view. An app that only uses Iridium's components, or overrides how
// they render, needs package bootstrap alone.
//
// A component has three parts: the builder an app configures (the
// resolvable), the value a view renders (the concrete), and the view. Its
// package registers a resolver that turns the first into the second
// (RegisterContextResolver), registers the view (bootstrap.RegisterNamedView),
// and resolves with the functions below when Iridium asks it to render.
package extend

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/internal/registry"
)

// RegisterContextResolver registers fn as the resolver name: it turns a
// builder T into the concrete M a view renders, given the context C. T, M and
// C must each be a pointer or an interface. Register a generic component's
// resolver once per type it is built with, as the first of that type is built.
func RegisterContextResolver[T any, M any, C ctxbase.CustomContext](name string, fn func(ctx C, v T) (M, error)) {
	registry.RegisterContextResolver(name, fn)
}

// RegisterContextFactory registers factory as the way to build the context C
// for builder T from a request, for the resolvers named name. The WithRequest
// resolvers below need one; the WithContext one is handed its context.
func RegisterContextFactory[T any, C ctxbase.CustomContext](name string, factory func(w http.ResponseWriter, r *http.Request, v T) (C, error)) {
	registry.RegisterContextFactory(name, factory)
}

// MustResolveConcreteWithContext resolves v with the resolver resolverName
// and the context ctx. A failure is logged and gives M's zero value, nil for
// a pointer, so check the result before using it.
func MustResolveConcreteWithContext[T any, M any, C ctxbase.CustomContext](ctx C, resolverName string, v T) M {
	return registry.MustResolveConcreteWithContext[T, M, C](ctx, resolverName, v)
}

// MustResolveConcreteWithRequest is MustResolveConcreteWithContext for a
// request: the context comes from the factory registered for resolverName.
func MustResolveConcreteWithRequest[T any, M any, C ctxbase.CustomContext](w http.ResponseWriter, r *http.Request, resolverName string, v T) M {
	return registry.MustResolveConcreteWithRequest[T, M, C](w, r, resolverName, v)
}

// MustResolveTypedView returns the view viewName rendering payload, the view
// registered for payload's type or an override of it. A failure is logged
// and gives the inline rendering error.
func MustResolveTypedView[T any](viewName views.Name[T], payload T) templ.Component {
	return registry.MustResolveTypedView(string(viewName), payload)
}

// MustResolveComponentFromResolvableWithRequest resolves v for a request and
// returns its view in one step: the resolver resolverName, then the view
// viewName. A failure is logged and gives the inline rendering error.
func MustResolveComponentFromResolvableWithRequest[T any, M any, C ctxbase.CustomContext](w http.ResponseWriter, r *http.Request, resolverName string, viewName views.Name[M], v T) templ.Component {
	return registry.MustResolveComponentFromResolvableWithRequest[T, M, C](w, r, resolverName, string(viewName), v)
}
