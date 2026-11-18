package registry

import (
	"reflect"
	"sync"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxBase"
	"github.com/goiridium/iridium/core/logger"
)

// Overrides are kept apart from registrations. Iridium registers its own
// views and resolvers as it starts and lazily (a field type's resolver when
// the first field of that type is built), and a later registration replaces
// an earlier one, so an app's view registered too early was silently
// replaced. An override wins whenever it is made.
var (
	overrideOnce sync.Once
	overrideReg  struct {
		staticViews  *collections.CowMap[staticViewKey, templ.Component]
		views        *collections.CowMap[viewKey, any]
		ctxResolvers *collections.CowMap[resolverWithCtxKey, any]
	}
)

func ensureOverrides() {
	overrideOnce.Do(func() {
		overrideReg.staticViews = collections.NewCowMap[staticViewKey, templ.Component]()
		overrideReg.views = collections.NewCowMap[viewKey, any]()
		overrideReg.ctxResolvers = collections.NewCowMap[resolverWithCtxKey, any]()
	})
}

// OverrideStaticView replaces the static view name (a hook such as
// hooks.RootTop) whether Iridium registers its own before or after.
func OverrideStaticView(name string, component templ.Component) {
	if component == nil || name == "" {
		logger.Assert("OverrideStaticView needs a name and a component")
		return
	}
	ensureOverrides()
	overrideReg.staticViews.Store(name, component)
}

// OverrideView replaces the named view for payload type U (a name from
// bootstrap/views) whether Iridium registers its own before or after. To
// wrap Iridium's view, call ViewFor inside fn: some are registered only when
// first needed.
func OverrideView[U any](name string, fn func(u U) (templ.Component, error)) {
	if fn == nil || name == "" {
		logger.Assert("OverrideView needs a name and a view function")
		return
	}
	uType := reflect.TypeFor[U]()
	enforcePtrOrInterface(uType, "OverrideView (Model U)")
	ensureOverrides()
	overrideReg.views.Store(viewKey{typ: uType, name: name}, fn)
}

// OverrideResolver replaces the context resolver name (from
// bootstrap/resolvers) for these types whether Iridium registers its own
// before or after, as it does for a field type when the first field of that
// type is built. To build on Iridium's resolver, call ResolverFor inside fn.
func OverrideResolver[T any, M any, C ctxBase.CustomContext](name string, fn func(ctx C, v T) (M, error)) {
	if fn == nil || name == "" {
		logger.Assert("OverrideResolver needs a name and a resolver function")
		return
	}
	tType, cType := reflect.TypeFor[T](), reflect.TypeFor[C]()
	enforcePtrOrInterface(tType, "OverrideResolver (Input T)")
	enforcePtrOrInterface(reflect.TypeFor[M](), "OverrideResolver (Output M)")
	enforcePtrOrInterface(cType, "OverrideResolver (Context C)")
	ensureOverrides()
	overrideReg.ctxResolvers.Store(resolverWithCtxKey{typ: tType, ctxTyp: cType, name: name}, fn)
}

// StaticViewFor returns the static view registered as name, overrides aside:
// the one an override replaces.
func StaticViewFor(name string) (templ.Component, bool) {
	ensureInitialized()
	view, ok := staticReg.views.Load()[name]
	return view, ok
}

// ViewFor returns the named view registered for payload type U, overrides
// aside: the one an override replaces, which the override can wrap.
func ViewFor[U any](name string) (func(u U) (templ.Component, error), bool) {
	ensureInitialized()
	view, ok := namedReg.views.Load()[viewKey{typ: reflect.TypeFor[U](), name: name}].(func(U) (templ.Component, error))
	return view, ok
}

// ResolverFor returns the context resolver registered for these types,
// overrides aside: the one an override replaces, which it can build on.
func ResolverFor[T any, M any, C ctxBase.CustomContext](name string) (func(ctx C, v T) (M, error), bool) {
	ensureInitialized()
	key := resolverWithCtxKey{typ: reflect.TypeFor[T](), ctxTyp: reflect.TypeFor[C](), name: name}
	fn, ok := namedReg.ctxResolvers.Load()[key].(func(C, T) (M, error))
	return fn, ok
}

func overriddenStaticView(name string) (templ.Component, bool) {
	ensureOverrides()
	view, ok := overrideReg.staticViews.Load()[name]
	return view, ok
}

func overriddenView(key viewKey) (any, bool) {
	ensureOverrides()
	view, ok := overrideReg.views.Load()[key]
	return view, ok
}

func overriddenResolver(key resolverWithCtxKey) (any, bool) {
	ensureOverrides()
	fn, ok := overrideReg.ctxResolvers.Load()[key]
	return fn, ok
}
