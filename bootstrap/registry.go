package bootstrap

import (
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"runtime/debug"
	"strings"
	"sync"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/network/wrapper"

	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/logger"
	coreNet "github.com/iridiumgo/iridium/core/net"
	"github.com/iridiumgo/iridium/i18n"
	"github.com/iridiumgo/iridium/view/utils"
)

// --- Registry Keys ---

type resolverKey struct {
	typ  reflect.Type
	name string
}

type resolverWithCtxKey struct {
	typ    reflect.Type
	ctxTyp reflect.Type
	name   string
}

type actionResolvers struct {
	typ    reflect.Type
	ctxTyp reflect.Type
	path   string
}

type viewKey struct {
	typ  reflect.Type
	name string
}

type staticViewKey = string

// --- Registry Storage ---

var (
	initOnce sync.Once
	namedReg struct {
		resolvers          *collections.CowMap[resolverKey, any]
		ctxResolvers       *collections.CowMap[resolverWithCtxKey, any] // func(ctx C, v T) (M, error)
		views              *collections.CowMap[viewKey, any]            // func(u U) (templ.Component, error)
		ctxFactories       *collections.CowMap[resolverWithCtxKey, any] // func(w, r, v T) (C, error)
		actionCtxFactories *collections.CowMap[actionResolvers, any]    // func(w, r, v T) (C, error)
		actionMap          *collections.CowMap[string, http.HandlerFunc]
	}
	staticReg struct {
		views *collections.CowMap[staticViewKey, templ.Component]
	}
)

func ensureInitialized() {
	initOnce.Do(
		func() {
			namedReg.resolvers = collections.NewCowMap[resolverKey, any]()
			namedReg.ctxResolvers = collections.NewCowMap[resolverWithCtxKey, any]()
			namedReg.views = collections.NewCowMap[viewKey, any]()
			namedReg.ctxFactories = collections.NewCowMap[resolverWithCtxKey, any]()
			namedReg.actionCtxFactories = collections.NewCowMap[actionResolvers, any]()
			namedReg.actionMap = collections.NewCowMap[string, http.HandlerFunc]()
			staticReg.views = collections.NewCowMap[staticViewKey, templ.Component]()
		},
	)
}

// GetActionMap returns a snapshot of the current actions.
func GetActionMap() map[string]http.HandlerFunc {
	ensureInitialized()
	return namedReg.actionMap.Load()
}

// ---------- Helpers ----------

// enforcePtrOrInterface ensures t is a Pointer OR an Interface.
func enforcePtrOrInterface(t reflect.Type, contextMsg string) {
	kind := t.Kind()
	if kind != reflect.Pointer && kind != reflect.Interface {
		msg := fmt.Sprintf("Iridium Bootstrap Error: %s requires a POINTER (e.g. *User) or INTERFACE type. Got: %s (Kind: %s)", contextMsg, t.Name(), kind)
		logger.Error(msg)
		panic(msg)
	}
}

// safeIsNil prevents panics when checking IsNil on invalid/non-nillable types
func safeIsNil(i any) bool {
	if i == nil {
		return true
	}
	val := reflect.ValueOf(i)
	kind := val.Kind()
	switch kind {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice, reflect.Chan, reflect.Func:
		return val.IsNil()
	default:
		return false
	}
}

// ---------- Registration: Static Views ----------

func RegisterStaticView(name string, component templ.Component) {
	// With internal asserts off these only log, so don't register the bad
	// view: a nil component would panic on every render that uses it.
	if component == nil {
		logger.Assert("You can not register a static view with a nil component")
		return
	}
	if name == "" {
		logger.Assert("You can not register a static view with a empty name")
		return
	}

	ensureInitialized()
	staticReg.views.Store(name, component)
}

func ResolveStaticView(name string) (templ.Component, error) {
	if view, ok := overriddenStaticView(name); ok {
		return view, nil
	}
	ensureInitialized()
	views := staticReg.views.Load()
	view, ok := views[name]
	if !ok {
		msg := fmt.Sprintf("no static view registered with name %q", name)
		logger.Error(msg)
		return nil, errors.New(msg)
	}
	return view, nil
}

// ---------- Registration: Views ----------

// RegisterNamedView: U should be *UserView (Pointer)
func RegisterNamedView[U any](name string, fn func(u U) (templ.Component, error)) {
	ensureInitialized()

	if name == "" {
		logger.Assert("You can not register a named view with a empty name")
		return
	}
	if fn == nil {
		logger.Assert("You can not register a named view with a nil fn")
		return
	}

	uType := reflect.TypeFor[U]()
	enforcePtrOrInterface(uType, "RegisterNamedView (Model U)")

	key := viewKey{typ: uType, name: name}
	namedReg.views.Store(key, fn)
}

// ---------- Registration: Actions ----------

// RegisterAction installs a POST-only action handler. T and Context must be pointers or interfaces.
func RegisterAction[T any, Context context.CustomContext](path string, fn func(ctx Context) error, v T, mux wrapper.IMux) {
	ensureInitialized()

	tType := reflect.TypeFor[T]()
	ctxType := reflect.TypeFor[Context]()

	enforcePtrOrInterface(tType, "RegisterAction (Payload T)")
	enforcePtrOrInterface(ctxType, "RegisterAction (Context)")

	mux.HandleFunc(http.MethodPost+" "+path, func(writer http.ResponseWriter, request *http.Request) {
		tracked := &trackedResponseWriter{ResponseWriter: writer}
		ctx, err := ResolveActionContext[T, Context](tracked, request, v, path)
		if err != nil {
			WriteActionContextError(writer, request, err)
			return
		}

		if err := fn(ctx); err != nil {
			logger.Error("action callback failed: %v", err)
			if !tracked.headersWritten {
				i18n.Error(request, writer, coreNet.ErrorTranslationKey(err), coreNet.ErrorStatus(err))
			}
			return
		}

		if !tracked.headersWritten {
			writer.Header().Set("Content-Type", "text/plain; charset=utf-8")
			writer.WriteHeader(http.StatusOK)
			writer.Write([]byte(""))
		}
	})
}

// ResolveActionContext builds the context the action v registered at path
// receives, with the factory registered for that path or, failing that, for
// all routes.
func ResolveActionContext[T any, Context context.CustomContext](w http.ResponseWriter, r *http.Request, v T, path string) (Context, error) {
	ensureInitialized()
	var zero Context
	tType := reflect.TypeFor[T]()
	ctxType := reflect.TypeFor[Context]()

	factories := namedReg.actionCtxFactories.Load()
	factory, ok := factories[actionResolvers{typ: tType, ctxTyp: ctxType, path: path}]
	if !ok {
		factory, ok = factories[actionResolvers{typ: tType, ctxTyp: ctxType, path: "*"}]
	}
	if !ok {
		return zero, fmt.Errorf("no context factory registered for action type=%s, ctx=%s, path=%q", tType, ctxType, path)
	}
	builder, ok := factory.(func(http.ResponseWriter, *http.Request, T) (Context, error))
	if !ok {
		return zero, fmt.Errorf("action context factory signature mismatch (type=%s, ctx=%s)", tType, ctxType)
	}
	return builder(w, r, v)
}

// WriteActionContextError answers a request whose action context could not be
// built. A 4xx is the request's fault (for example a row deleted after the
// page rendered); factories log their own server-side causes.
func WriteActionContextError(w http.ResponseWriter, r *http.Request, err error) {
	status := coreNet.ErrorStatus(err)
	if status >= http.StatusInternalServerError {
		logger.Error("context factory failed: %v", err)
	} else {
		logger.Warn("action request rejected (%d): %v", status, err)
	}
	i18n.Error(r, w, coreNet.ErrorTranslationKey(err), status)
}

func RegisterActionContextFactory[T any, Context context.CustomContext](
	path string,
	factory func(w http.ResponseWriter, r *http.Request, v T) (Context, error),
) {
	ensureInitialized()

	tType := reflect.TypeFor[T]()
	ctxType := reflect.TypeFor[Context]()

	enforcePtrOrInterface(tType, "RegisterActionContextFactory (Payload T)")
	enforcePtrOrInterface(ctxType, "RegisterActionContextFactory (Context)")

	key := actionResolvers{typ: tType, ctxTyp: ctxType, path: path}
	namedReg.actionCtxFactories.Store(key, factory)
}

func RegisterActionContextFactoryAllRoutes[T any, Context context.CustomContext](
	factory func(w http.ResponseWriter, r *http.Request, v T) (Context, error),
) {
	ensureInitialized()

	tType := reflect.TypeFor[T]()
	ctxType := reflect.TypeFor[Context]()

	enforcePtrOrInterface(tType, "RegisterActionContextFactoryAllRoutes (Payload T)")
	enforcePtrOrInterface(ctxType, "RegisterActionContextFactoryAllRoutes (Context)")

	key := actionResolvers{typ: tType, ctxTyp: ctxType, path: "*"}
	namedReg.actionCtxFactories.Store(key, factory)
}

// ---------- Registration: Resolvers ----------

// RegisterContextResolver: T, M, C should be Pointers/Interfaces
func RegisterContextResolver[T any, M any, C context.CustomContext](name string, fn func(ctx C, v T) (M, error)) {
	ensureInitialized()

	tType := reflect.TypeFor[T]()
	mType := reflect.TypeFor[M]()
	cType := reflect.TypeFor[C]()

	enforcePtrOrInterface(tType, "RegisterContextResolver (Input T)")
	enforcePtrOrInterface(mType, "RegisterContextResolver (Output M)")
	enforcePtrOrInterface(cType, "RegisterContextResolver (Context C)")

	key := resolverWithCtxKey{typ: tType, ctxTyp: cType, name: name}

	currentResolvers := namedReg.ctxResolvers.Load()
	if _, exists := currentResolvers[key]; exists {
		logger.Warn("overwriting resolver (type=%s, ctx=%s, name=%q)", tType, cType, name)
	}

	namedReg.ctxResolvers.Store(key, fn)
	logger.Debug("registered typed resolver %s (type=%s, ctx=%s)", name, tType, cType)
}

func RegisterContextFactory[T any, C context.CustomContext](name string, factory func(w http.ResponseWriter, r *http.Request, v T) (C, error)) {
	ensureInitialized()

	tType := reflect.TypeFor[T]()
	cType := reflect.TypeFor[C]()

	enforcePtrOrInterface(tType, "RegisterContextFactory (Input T)")
	enforcePtrOrInterface(cType, "RegisterContextFactory (Context C)")

	key := resolverWithCtxKey{typ: tType, ctxTyp: cType, name: name}
	namedReg.ctxFactories.Store(key, factory)
	logger.Debug("registered context factory %s (type=%s, ctx=%s)", name, tType, cType)
}

func ResolveContextFromRequest[T any, C context.CustomContext](resolverName string, w http.ResponseWriter, r *http.Request, v T) (C, error) {
	var zero C
	if r == nil {
		return zero, errors.New("can not resolve context with a nil request")
	}
	if safeIsNil(v) {
		return zero, errors.New("can not resolve context with a nil resolvable")
	}
	if resolverName == "" {
		return zero, errors.New("can not resolve context with a empty resolver name")
	}

	ensureInitialized()
	tType := reflect.TypeFor[T]()
	cType := reflect.TypeFor[C]()
	key := resolverWithCtxKey{typ: tType, ctxTyp: cType, name: resolverName}
	factories := namedReg.ctxFactories.Load()
	factory, okF := factories[key]
	if !okF {
		msg := fmt.Sprintf("no context factory registered for type=%s, ctx=%s, name=%q", tType, cType, resolverName)
		return zero, errors.New(msg)
	}

	// Factory expects C return
	build, ok := factory.(func(http.ResponseWriter, *http.Request, T) (C, error))
	if !ok {
		return zero, fmt.Errorf("context factory signature mismatch for type=%s", tType)
	}
	ctx, err := build(w, r, v)
	if err != nil {
		return zero, err
	}

	if safeIsNil(ctx) {
		return zero, errors.New("context factory returned nil context")
	}
	return ctx, nil
}

// ---------- Resolution: Resolvable ----------

func ResolveConcreteWithContext[T any, M any, C context.CustomContext](ctx C, resolverName string, v T) (M, error) {
	ensureInitialized()
	var zero M

	if safeIsNil(ctx) {
		return zero, errors.New("you attempted to resolve a resolvable variant with a nil context")
	}
	if resolverName == "" {
		return zero, errors.New("you attempted to resolve a resolvable variant with a blank resolver name")
	}
	if safeIsNil(v) {
		return zero, errors.New("you attempted to resolve a nil resolvable")
	}

	// Key by Exact Types
	tType := reflect.TypeFor[T]()
	cType := reflect.TypeFor[C]()

	key := resolverWithCtxKey{typ: tType, ctxTyp: cType, name: resolverName}
	fn, ok := overriddenResolver(key)
	if !ok {
		fn, ok = namedReg.ctxResolvers.Load()[key]
	}

	if !ok {
		return zero, fmt.Errorf("no resolver registered for type=%s, ctx=%s, name=%q. Did you forget to batch register your type with batch.RegisterUserType[T]()?", tType, cType, resolverName)
	}

	// Signature: func(ctx C, v T) (M, error)
	typed, ok := fn.(func(ctx C, v T) (M, error))
	if !ok {
		return zero, fmt.Errorf("resolver signature mismatch for type=%s, ctx=%s", tType, cType)
	}
	concrete, err := typed(ctx, v)
	if err != nil {
		return zero, err
	}
	if safeIsNil(concrete) {
		return zero, errors.New("you returned a nil concrete variant from your resolver without an error")
	}

	return concrete, err
}

func ResolveConcreteWithRequest[T any, M any, C context.CustomContext](w http.ResponseWriter, r *http.Request, resolverName string, v T) (M, error) {
	ensureInitialized()
	// v is T
	ctx, err := ResolveContextFromRequest[T, C](resolverName, w, r, v)
	if err != nil {
		var zero M
		return zero, err
	}
	concrete, err := ResolveConcreteWithContext[T, M, C](ctx, resolverName, v)
	if err != nil {
		var zero M
		return zero, err
	}
	return concrete, nil
}

// ---------- Resolution: View ----------

func ResolveTypedView[M any](viewName string, payload M) (templ.Component, error) {
	ensureInitialized()
	mType := reflect.TypeFor[M]()
	if safeIsNil(payload) {
		return nil, fmt.Errorf("can not resolve named view %q for type %s with a nil payload", viewName, mType)
	}

	key := viewKey{typ: mType, name: viewName}
	viewAny, ok := overriddenView(key)
	if !ok {
		viewAny, ok = namedReg.views.Load()[key]
	}
	if !ok {
		// A generic payload's views come from registering its model's table
		// views.
		if strings.Contains(mType.String(), "[") {
			return nil, fmt.Errorf("no named view registered for type %s with name %q. A table or table widget built from table.NewTable, without a table page or the generated Table helper, needs batch.RegisterTableViews[Model]() at startup", mType, viewName)
		}
		return nil, fmt.Errorf("no named view registered for type %s with name %q", mType, viewName)
	}

	// Direct Cast: func(M)
	fn, ok := viewAny.(func(M) (templ.Component, error))
	if !ok {
		return nil, fmt.Errorf("view for type %s matches key but has invalid signature", mType)
	}

	component, err := fn(payload)
	if err != nil {
		return nil, err
	}
	if component == nil {
		return nil, errors.New("typed view returned a nil component")
	}
	return component, nil
}

// ---------- Resolution: Pipeline ----------

func ResolveComponentFromResolvableWithContext[T any, M any, C context.CustomContext](
	ctx C,
	resolverName string,
	viewName string,
	v T,
) (templ.Component, error) {
	// 1. Resolve Data
	payload, err := ResolveConcreteWithContext[T, M, C](ctx, resolverName, v)
	if err != nil {
		return nil, err
	}
	// 2. Resolve View
	return ResolveTypedView[M](viewName, payload)
}

func ResolveComponentFromResolvableWithRequest[T any, M any, C context.CustomContext](
	w http.ResponseWriter,
	r *http.Request,
	resolverName string,
	viewName string,
	v T,
) (templ.Component, error) {
	// 1. Resolve Data
	payload, err := ResolveConcreteWithRequest[T, M, C](w, r, resolverName, v)
	if err != nil {
		return nil, err
	}
	// 2. Resolve View
	return ResolveTypedView[M](viewName, payload)
}

// ---------- MUST Guards ---------- //

// The Must* resolvers log a failure instead of returning it. The concrete
// ones then return the zero value, nil for the pointer concretes they
// resolve, so a caller must check it before using it; the component ones
// return the inline rendering error.

func MustResolveConcreteWithContext[T any, M any, C context.CustomContext](ctx C, resolverName string, v T) M {
	m, err := ResolveConcreteWithContext[T, M, C](ctx, resolverName, v)
	if err != nil {
		logger.Error("MustResolveConcreteWithContext failed: %v", err)
		var zero M
		return zero
	}
	return m
}

func MustResolveConcreteWithRequest[T any, M any, C context.CustomContext](w http.ResponseWriter, r *http.Request, resolverName string, v T) M {
	m, err := ResolveConcreteWithRequest[T, M, C](w, r, resolverName, v)
	if err != nil {
		logger.Error("MustResolveConcreteWithRequest failed: %v", err)
		var zero M
		return zero
	}
	return m
}

func MustResolveViewFromConcrete[M any](viewName string, payload M) templ.Component {
	comp, err := ResolveTypedView[M](viewName, payload)
	if err != nil {
		logger.Error("MustResolveViewFromConcrete failed: %v", err)
		return utils.RenderingError()
	}
	return comp
}

func MustResolveTypedView[T any](viewName string, payload T) templ.Component {
	comp, err := ResolveTypedView(viewName, payload)
	if err != nil {
		logger.Error("MustResolveTypedView failed: %v\nStack trace:\n%s", err, debug.Stack())
		return utils.RenderingError()
	}
	return comp
}

func MustResolveComponentFromResolvableWithContext[T any, M any, C context.CustomContext](
	ctx C,
	resolverName string,
	viewName string,
	v T,
) templ.Component {
	comp, err := ResolveComponentFromResolvableWithContext[T, M, C](ctx, resolverName, viewName, v)
	if err != nil {
		logger.Error("MustResolveComponentFromResolvableWithContext failed: %v", err)
		return utils.RenderingError()
	}
	return comp
}

func MustResolveComponentFromResolvableWithRequest[T any, M any, C context.CustomContext](
	w http.ResponseWriter,
	r *http.Request,
	resolverName string,
	viewName string,
	v T,
) templ.Component {
	comp, err := ResolveComponentFromResolvableWithRequest[T, M, C](w, r, resolverName, viewName, v)
	if err != nil {
		// A request-time failure (a driver or fill error), not a programming
		// error: log it and render the inline error, as the WithContext
		// variant does.
		logger.Error("MustResolveComponentFromResolvableWithRequest failed: %v", err)
		return utils.RenderingError()
	}
	return comp
}

func MustResolveStaticView(name string) templ.Component {
	component, err := ResolveStaticView(name)
	if err != nil {
		logger.Assert("MustResolveStaticView failed: %v", err)
		return utils.RenderingError()
	}
	return component
}
