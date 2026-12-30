// Package bootstrap is what an app calls to change how Iridium renders: it
// overrides or adds views and resolvers. The registry behind it, which
// Iridium's own packages use, is internal.
package bootstrap

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/internal/registry"
)

// OverrideStaticView replaces the static view name (a hook such as
// hooks.RootTop) whether Iridium registers its own before or after.
func OverrideStaticView(name string, component templ.Component) {
	registry.OverrideStaticView(name, component)
}

// OverrideView replaces the view called name (one of bootstrap/views), which
// renders a U, whether Iridium registers its own before or after. A name knows
// its U, so an override for another type doesn't compile. To wrap Iridium's
// view, call ViewFor inside fn: some are registered only when first needed.
func OverrideView[U any](name views.Name[U], fn func(u U) (templ.Component, error)) {
	registry.OverrideView(string(name), fn)
}

// OverrideResolver replaces the context resolver name (from
// bootstrap/resolvers) for these types whether Iridium registers its own
// before or after, as it does for a field type when the first field of that
// type is built. To build on Iridium's resolver, call ResolverFor inside fn.
func OverrideResolver[T any, M any, C ctxbase.CustomContext](name string, fn func(ctx C, v T) (M, error)) {
	registry.OverrideResolver(name, fn)
}

// StaticViewFor returns the static view registered as name, overrides aside:
// the one an override replaces.
func StaticViewFor(name string) (templ.Component, bool) {
	return registry.StaticViewFor(name)
}

// ViewFor returns the named view registered for payload type U, overrides
// aside: the one an override replaces, which the override can wrap.
func ViewFor[U any](name views.Name[U]) (func(u U) (templ.Component, error), bool) {
	return registry.ViewFor[U](string(name))
}

// ResolverFor returns the context resolver registered for these types,
// overrides aside: the one an override replaces, which it can build on.
func ResolverFor[T any, M any, C ctxbase.CustomContext](name string) (func(ctx C, v T) (M, error), bool) {
	return registry.ResolverFor[T, M, C](name)
}

// RegisterStaticView registers component as the static view name (a hook such
// as hooks.RootTop). Iridium's own registration of the same name, made later,
// replaces it; OverrideStaticView wins whenever it is made.
func RegisterStaticView(name string, component templ.Component) {
	registry.RegisterStaticView(name, component)
}

// RegisterNamedView registers fn as the view name for payload type U, which
// must be a pointer or an interface. Iridium's own registration of the same
// view, made later, replaces it; OverrideView wins whenever it is made.
func RegisterNamedView[U any](name views.Name[U], fn func(u U) (templ.Component, error)) {
	registry.RegisterNamedView(string(name), fn)
}

// ResolveConcreteWithRequest resolves v with the resolver resolverName for a
// request: the concrete value a view renders, as a page would get it. An
// app's tests use it to check a form or table outside a running server.
func ResolveConcreteWithRequest[T any, M any, C ctxbase.CustomContext](w http.ResponseWriter, r *http.Request, resolverName string, v T) (M, error) {
	return registry.ResolveConcreteWithRequest[T, M, C](w, r, resolverName, v)
}
