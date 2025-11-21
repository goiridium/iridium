package bootstrap

import (
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"sync"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/network/wrapper"

	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/logger"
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
// Note: This map is safe to read, but writing to it won't affect the registry.
func GetActionMap() map[string]http.HandlerFunc {
	ensureInitialized()
	return namedReg.actionMap.Load()
}

// ---------- Helpers ----------

// enforcePointerType ensures t is a pointer. Panics if not.
func enforcePointerType(t reflect.Type, contextMsg string) {
	if t.Kind() != reflect.Ptr {
		msg := fmt.Sprintf("Iridium Bootstrap Error: %s requires a POINTER type. Got: %s", contextMsg, t.Name())
		logger.Error(msg)
		panic(msg)
	}
}

// ---------- Registration: Static Views ----------

func RegisterStaticView(name string, component templ.Component) {
	ensureInitialized()
	staticReg.views.Store(name, component)
}

func ResolveStaticView(name string) (templ.Component, error) {
	// Lock-free lookup
	views := staticReg.views.Load()
	view, ok := views[name]
	if !ok {
		msg := fmt.Sprintf("no static view registered with name %q", name)
		logger.Error(msg)
		return nil, errors.New(msg)
	}
	return view, nil
}

// ---------- Registration: Actions ----------

func RegisterAction[T any, Context context.CustomContext](path string, fn func(ctx Context), v T, mux wrapper.IMux) {
	ensureInitialized()

	tType := reflect.TypeFor[T]()
	ctxType := reflect.TypeFor[Context]()

	enforcePointerType(tType, "RegisterAction (Payload T)")
	enforcePointerType(ctxType, "RegisterAction (Context)")

	// Mux Handler
	mux.HandleFunc(path, func(writer http.ResponseWriter, request *http.Request) {
		factories := namedReg.actionCtxFactories.Load()

		resolverK := actionResolvers{typ: tType, ctxTyp: ctxType, path: path}
		factory, ok := factories[resolverK]

		if !ok {
			// Fallback to wildcard route "*"
			resolverK = actionResolvers{typ: tType, ctxTyp: ctxType, path: "*"}
			factory, ok = factories[resolverK]
			if !ok {
				msg := fmt.Sprintf(
					"no context factory registered for action type=%s, ctx=%s, path=%q",
					tType, ctxType, path,
				)
				logger.Error(msg)
				http.Error(writer, "Internal Server Error", http.StatusInternalServerError)
				return
			}
		}

		tracked := &trackedResponseWriter{ResponseWriter: writer}

		// Build Context
		builder, ok := factory.(func(http.ResponseWriter, *http.Request, T) (Context, error))
		if !ok {
			logger.Error("action factory signature mismatch")
			return
		}

		ctx, err := builder(tracked, request, v)
		if err != nil {
			logger.Error("context factory failed: %v", err)
			return
		}

		// Execute Action
		fn(ctx)

		// Default Response
		if !tracked.headersWritten {
			writer.Header().Set("Content-Type", "text/plain; charset=utf-8")
			writer.WriteHeader(http.StatusOK)
			writer.Write([]byte(""))
		}
	})
}

func RegisterActionContextFactory[T any, Context context.CustomContext](
	path string,
	factory func(w http.ResponseWriter, r *http.Request, v T) (Context, error),
) {
	ensureInitialized()

	tType := reflect.TypeFor[T]()
	ctxType := reflect.TypeFor[Context]()

	enforcePointerType(tType, "RegisterActionContextFactory (Payload T)")
	enforcePointerType(ctxType, "RegisterActionContextFactory (Context)")

	key := actionResolvers{typ: tType, ctxTyp: ctxType, path: path}
	namedReg.actionCtxFactories.Store(key, factory)
}

func RegisterActionContextFactoryAllRoutes[T any, Context context.CustomContext](
	factory func(w http.ResponseWriter, r *http.Request, v T) (Context, error),
) {
	ensureInitialized()

	tType := reflect.TypeFor[T]()
	ctxType := reflect.TypeFor[Context]()

	enforcePointerType(tType, "RegisterActionContextFactoryAllRoutes (Payload T)")
	enforcePointerType(ctxType, "RegisterActionContextFactoryAllRoutes (Context)")

	key := actionResolvers{typ: tType, ctxTyp: ctxType, path: "*"}
	namedReg.actionCtxFactories.Store(key, factory)
}

// ---------- Registration: Resolvers (Resolvable -> Concrete) ----------

func RegisterContextResolver[T any, M any, C context.CustomContext](name string, fn func(ctx C, v T) (M, error)) {
	ensureInitialized()

	tType := reflect.TypeFor[T]()
	mType := reflect.TypeFor[M]()
	cType := reflect.TypeFor[C]()

	enforcePointerType(tType, "RegisterContextResolver (Input T)")
	enforcePointerType(mType, "RegisterContextResolver (Output M)")
	enforcePointerType(cType, "RegisterContextResolver (Context C)")

	key := resolverWithCtxKey{typ: tType, ctxTyp: cType, name: name}

	// Check for overwrite in the CURRENT snapshot (informational only)
	// Real concurrency safety is handled by Store() mutex
	currentResolvers := namedReg.ctxResolvers.Load()
	if _, exists := currentResolvers[key]; exists {
		logger.Warn("overwriting resolver (type=%s, ctx=%s, name=%q)", tType, cType, name)
	}

	namedReg.ctxResolvers.Store(key, fn)
	logger.Debug("registered typed resolver %s (type=%s, ctx=%s)", name, tType, cType)
}

// RegisterContextFactory registers a factory to build context C from request
func RegisterContextFactory[T any, C context.CustomContext](name string, factory func(w http.ResponseWriter, r *http.Request, v T) (C, error)) {
	ensureInitialized()

	tType := reflect.TypeFor[T]()
	cType := reflect.TypeFor[C]()

	enforcePointerType(tType, "RegisterContextFactory (Input T)")
	enforcePointerType(cType, "RegisterContextFactory (Context C)")

	key := resolverWithCtxKey{typ: tType, ctxTyp: cType, name: name}
	namedReg.ctxFactories.Store(key, factory)
	logger.Debug("registered context factory %s (type=%s, ctx=%s)", name, tType, cType)
}

// ---------- Registration: Views (Concrete -> View) ----------

func RegisterNamedView[U any](name string, fn func(u U) (templ.Component, error)) {
	ensureInitialized()

	uType := reflect.TypeFor[U]()
	enforcePointerType(uType, "RegisterNamedView (Model U)")

	key := viewKey{typ: uType, name: name}
	namedReg.views.Store(key, fn)
}

// ---------- Resolution: Resolvable -> Concrete ----------

func ResolveConcreteWithContext[T any, M any, C context.CustomContext](ctx C, resolverName string, v T) (M, error) {
	ensureInitialized()

	tType := reflect.TypeFor[T]()
	cType := reflect.TypeFor[C]()

	// Lock-free lookup
	resolvers := namedReg.ctxResolvers.Load()
	fn, ok := resolvers[resolverWithCtxKey{typ: tType, ctxTyp: cType, name: resolverName}]

	if !ok {
		return nil, fmt.Errorf("no resolver registered for type=%s, ctx=%s, name=%q", tType, cType, resolverName)
	}

	typed, ok := fn.(func(ctx C, v T) (M, error))
	if !ok {
		return nil, fmt.Errorf("resolver signature mismatch for type=%s, ctx=%s", tType, cType)
	}
	return typed(ctx, v)
}

// ResolveConcreteWithRequest builds context then resolves
func ResolveConcreteWithRequest[T any, M any, C context.CustomContext](w http.ResponseWriter, r *http.Request, resolverName string, v T) (M, error) {
	ensureInitialized()
	var zero M

	tType := reflect.TypeFor[T]()
	cType := reflect.TypeFor[C]()

	key := resolverWithCtxKey{typ: tType, ctxTyp: cType, name: resolverName}

	// Lock-free lookups
	factories := namedReg.ctxFactories.Load()
	resolvers := namedReg.ctxResolvers.Load()

	factory, okF := factories[key]
	resolverFn, okR := resolvers[key]

	if !okR {
		msg := fmt.Sprintf("no resolver registered for type=%s, ctx=%s, name=%q", tType, cType, resolverName)
		logger.Assert(msg)
		return zero, errors.New(msg)
	}
	if !okF {
		msg := fmt.Sprintf("no context factory registered for type=%s, ctx=%s, name=%q", tType, cType, resolverName)
		logger.Assert(msg)
		return zero, errors.New(msg)
	}

	// Build Context
	build, ok := factory.(func(http.ResponseWriter, *http.Request, T) (C, error))
	if !ok {
		return zero, fmt.Errorf("context factory signature mismatch for type=%s", tType)
	}
	ctx, err := build(w, r, v)
	if err != nil {
		msg := fmt.Sprintf("context factory failed: %s", err.Error())
		logger.Error(msg)
		return zero, errors.New(msg)
	}

	// Resolve
	typed, ok := resolverFn.(func(ctx C, v T) (M, error))
	if !ok {
		return zero, fmt.Errorf("resolver signature mismatch for type=%s", tType)
	}
	return typed(ctx, v)
}

// ---------- Resolution: Concrete -> View ----------

func ResolveViewFromConcrete[M any](viewName string, payload M) (templ.Component, error) {
	// Reuse a typed-view resolver. Type M is inferred from the caller.
	return ResolveTypedView(viewName, payload)
}

func ResolveTypedView(viewName string, payload any) (templ.Component, error) {
	payloadType := reflect.TypeOf(payload)

	// Guard: Ensure payload is a pointer.
	if payloadType == nil {
		return nil, errors.New("view payload cannot be nil (untyped)")
	}
	if payloadType.Kind() != reflect.Ptr {
		return nil, fmt.Errorf("view payload must be a pointer, got %s", payloadType)
	}

	view, ok := findView(payloadType, viewName)
	if !ok {
		msg := fmt.Sprintf("no named view registered for pointer type %s with name %q", payloadType, viewName)
		return nil, errors.New(msg)
	}

	// Invoke the typed view
	return callView(view, payload)
}

// callView invokes a registered view function via reflection
func callView(view any, payload any) (templ.Component, error) {
	rv := reflect.ValueOf(view)
	if rv.Kind() != reflect.Func {
		return nil, errors.New("registered view is not a function")
	}

	payloadVal := reflect.ValueOf(payload)

	if !payloadVal.IsValid() {
		return nil, errors.New("cannot invoke view with invalid payload")
	}

	out := rv.Call([]reflect.Value{payloadVal})

	if !out[1].IsNil() {
		return nil, out[1].Interface().(error)
	}

	comp, ok := out[0].Interface().(templ.Component)
	if !ok {
		return nil, errors.New("view did not return templ.Component")
	}
	return comp, nil
}

// ---------- Resolution: Pipeline (Resolvable -> Concrete -> View) ----------

func ResolveComponentFromResolvableWithContext[T any, M any, C context.CustomContext](
	ctx C,
	resolverName string,
	viewName string,
	v T,
) (templ.Component, error) {
	payload, err := ResolveConcreteWithContext[T, M, C](ctx, resolverName, v)
	if err != nil {
		return nil, err
	}
	return ResolveViewFromConcrete[M](viewName, payload)
}

func ResolveComponentFromResolvableWithRequest[T any, M any, C context.CustomContext](
	w http.ResponseWriter,
	r *http.Request,
	resolverName string,
	viewName string,
	v T,
) (templ.Component, error) {
	payload, err := ResolveConcreteWithRequest[T, M, C](w, r, resolverName, v)
	if err != nil {
		return nil, err
	}
	return ResolveViewFromConcrete[M](viewName, payload)
}

// ---------- Helpers: Internal Lookups ----------

func findView(typ reflect.Type, name string) (any, bool) {
	// Lock-free lookup
	views := namedReg.views.Load()
	if view, ok := views[viewKey{typ: typ, name: name}]; ok {
		return view, true
	}
	return nil, false
}

// ---------- MUST Guards (Panic on failure) ---------- //

func MustResolveConcreteWithContext[T any, M any, C context.CustomContext](ctx C, resolverName string, v T) M {
	m, err := ResolveConcreteWithContext[T, M, C](ctx, resolverName, v)
	if err != nil {
		logger.Assert("MustResolveConcreteWithContext failed: %v", err)
		var zero M
		return zero
	}
	return m
}

func MustResolveConcreteWithRequest[T any, M any, C context.CustomContext](w http.ResponseWriter, r *http.Request, resolverName string, v T) M {
	m, err := ResolveConcreteWithRequest[T, M, C](w, r, resolverName, v)
	if err != nil {
		logger.Assert("MustResolveConcreteWithRequest failed: %v", err)
		var zero M
		return zero
	}
	return m
}

func MustResolveViewFromConcrete[M any](viewName string, payload M) templ.Component {
	comp, err := ResolveViewFromConcrete[M](viewName, payload)
	if err != nil {
		logger.Assert("MustResolveViewFromConcrete failed: %v", err)
		return utils.RenderingError()
	}
	return comp
}

func MustResolveTypedView(viewName string, payload any) templ.Component {
	comp, err := ResolveTypedView(viewName, payload)
	if err != nil {
		logger.Assert("MustResolveTypedView failed: %v", err)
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
		logger.Assert("MustResolveComponentFromResolvableWithContext failed: %v", err)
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
		logger.Assert("MustResolveComponentFromResolvableWithRequest failed: %v", err)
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
