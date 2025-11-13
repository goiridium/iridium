package bootstrap

import (
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"sync"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/network/wrapper"

	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/view/utils"
)

type resolverKey struct {
	typ  reflect.Type
	name string
}

// Add: resolver key for context-aware resolvers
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

var (
	initOnce sync.Once
	namedReg struct {
		mu                 sync.RWMutex
		resolvers          map[resolverKey]any
		ctxResolvers       map[resolverWithCtxKey]any // context-aware resolvers: func(ctx C, v T) (M or any, error)
		views              map[viewKey]any
		ctxFactories       map[resolverWithCtxKey]any // func(w, r, v T) (C, error)
		actionCtxFactories map[actionResolvers]any
		actionMap          map[string]http.HandlerFunc
	}
	staticReg struct {
		mu    sync.RWMutex
		views map[staticViewKey]templ.Component
	}
)

func ensureInitialized() {
	initOnce.Do(
		func() {
			namedReg.resolvers = make(map[resolverKey]any)
			namedReg.ctxResolvers = make(map[resolverWithCtxKey]any)
			namedReg.views = make(map[viewKey]any)
			namedReg.ctxFactories = make(map[resolverWithCtxKey]any)
			namedReg.actionCtxFactories = make(map[actionResolvers]any)
			namedReg.actionMap = make(map[string]http.HandlerFunc)
			staticReg.views = make(map[staticViewKey]templ.Component)
		},
	)
}

func GetActionMap() map[string]http.HandlerFunc {
	ensureInitialized()
	return namedReg.actionMap
}

// normalizeType helps us consistently key on non-pointer types
func normalizeType(t reflect.Type) reflect.Type {
	if t == nil {
		return nil
	}
	if t.Kind() == reflect.Ptr {
		return t.Elem()
	}
	return t
}

// ---------- Registration: static view (independent of network) ----------
func RegisterStaticView(name string, component templ.Component) {
	ensureInitialized()
	staticReg.mu.Lock()
	defer staticReg.mu.Unlock()
	staticReg.views[name] = component
}

func ResolveStaticView(name string) (templ.Component, error) {
	staticReg.mu.RLock()
	defer staticReg.mu.RUnlock()
	view, ok := staticReg.views[name]
	if !ok {
		msg := fmt.Sprintf("no static view registered with name %q", name)
		logger.Error(msg)
		return nil, errors.New(msg)
	}
	return view, nil
}

// Registration: actions //
func RegisterAction[T any, Context context.CustomContext](path string, fn func(ctx Context), v T, mux wrapper.IMux) {
	ensureInitialized()
	namedReg.mu.Lock()
	defer namedReg.mu.Unlock()
	var zero T
	var zeroCtx Context
	mux.HandleFunc(path, func(writer http.ResponseWriter, request *http.Request) {
		resolverK := actionResolvers{typ: reflect.TypeOf(zero), ctxTyp: reflect.TypeOf(zeroCtx), path: path}
		factory, ok := namedReg.actionCtxFactories[resolverK]
		if !ok {
			// fallback to see if general route if exists
			resolverK = actionResolvers{typ: reflect.TypeOf(zero), ctxTyp: reflect.TypeOf(zeroCtx), path: "*"}
			factory, ok = namedReg.actionCtxFactories[resolverK]
			if !ok {
				msg := fmt.Sprintf(
					"no context factory registered for type=%s, ctx=%s, name=%q", reflect.TypeOf(zero),
					reflect.TypeOf(zeroCtx), path,
				)
				logger.Error(msg)
				return
			}
		}

		// Wrap the writer to track if headers were written
		tracked := &trackedResponseWriter{ResponseWriter: writer}

		ctx, err := factory.(func(http.ResponseWriter, *http.Request, T) (Context, error))(tracked, request, v)
		if err != nil {
			msg := fmt.Sprintf(
				"context factory failed for type=%s, ctx=%s, name=%q with error %s", reflect.TypeOf(zero),
				reflect.TypeOf(zeroCtx), path, err.Error(),
			)
			logger.Error(msg)
		}

		// Call the user's function
		fn(ctx)

		// If user didn't write any headers/response, send default empty 200 OK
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
	namedReg.mu.Lock()
	defer namedReg.mu.Unlock()
	var zero T
	var zeroCtx Context
	namedReg.actionCtxFactories[actionResolvers{typ: reflect.TypeOf(zero), ctxTyp: reflect.TypeOf(zeroCtx), path: path}] = factory
}

func RegisterActionContextFactoryAllRoutes[T any, Context context.CustomContext](
	factory func(w http.ResponseWriter, r *http.Request, v T) (Context, error),
) {
	ensureInitialized()
	namedReg.mu.Lock()
	defer namedReg.mu.Unlock()
	var zero T
	var zeroCtx Context
	namedReg.actionCtxFactories[actionResolvers{typ: reflect.TypeOf(zero), ctxTyp: reflect.TypeOf(zeroCtx), path: "*"}] = factory
}

// ---------- Registration: resolvable -> concrete (Context-aware) ----------

// Keep your original (untyped M) variant for compatibility
func RegisterNamedResolverWithContext[T any, Context context.CustomContext](name string, fn func(ctx Context, v T) (any, error)) {
	ensureInitialized()

	tTyp := normalizeType(reflect.TypeOf((*T)(nil)).Elem())
	cTyp := normalizeType(reflect.TypeOf((*Context)(nil)).Elem())

	namedReg.mu.Lock()
	defer namedReg.mu.Unlock()

	key := resolverWithCtxKey{typ: tTyp, ctxTyp: cTyp, name: name}
	if _, exists := namedReg.ctxResolvers[key]; exists {
		logger.Warn("overwriting resolver (type=%s, ctx=%s, name=%q)", tTyp, cTyp, name)
	}
	namedReg.ctxResolvers[key] = fn
	logger.Debug("registered named resolver %s (type=%s, ctx=%s)", name, tTyp, cTyp)
}

// New: strictly typed variant with M as the concrete output
func RegisterContextResolver[T any, M any, C context.CustomContext](name string, fn func(ctx C, v T) (M, error)) {
	ensureInitialized()

	tTyp := normalizeType(reflect.TypeOf((*T)(nil)).Elem())
	cTyp := normalizeType(reflect.TypeOf((*C)(nil)).Elem())

	namedReg.mu.Lock()
	defer namedReg.mu.Unlock()

	key := resolverWithCtxKey{typ: tTyp, ctxTyp: cTyp, name: name}
	if _, exists := namedReg.ctxResolvers[key]; exists {
		logger.Warn("overwriting resolver (type=%s, ctx=%s, name=%q)", tTyp, cTyp, name)
	}
	// store as any, cast at call
	namedReg.ctxResolvers[key] = fn
	logger.Debug("registered typed resolver %s (type=%s, ctx=%s)", name, tTyp, cTyp)
}

// Optional: register a factory to build context C from (w, r, v) for a given (T,C,name)
func RegisterContextFactory[T any, C context.CustomContext](name string, factory func(w http.ResponseWriter, r *http.Request, v T) (C, error)) {
	ensureInitialized()

	tTyp := normalizeType(reflect.TypeOf((*T)(nil)).Elem())
	cTyp := normalizeType(reflect.TypeOf((*C)(nil)).Elem())

	namedReg.mu.Lock()
	defer namedReg.mu.Unlock()

	key := resolverWithCtxKey{typ: tTyp, ctxTyp: cTyp, name: name}
	if _, exists := namedReg.ctxFactories[key]; exists {
		logger.Warn("overwriting context factory (type=%s, ctx=%s, name=%q)", tTyp, cTyp, name)
	}
	namedReg.ctxFactories[key] = factory
	logger.Debug("registered context factory %s (type=%s, ctx=%s)", name, tTyp, cTyp)
}

// ---------- Registration: concrete -> view ----------

func RegisterNamedView[U any](name string, fn func(u U) (templ.Component, error)) {
	ensureInitialized()

	typ := reflect.TypeOf((*U)(nil)).Elem()
	if typ.Kind() == reflect.Ptr {
		typ = typ.Elem()
	}

	namedReg.mu.Lock()
	defer namedReg.mu.Unlock()

	key := viewKey{typ: typ, name: name}
	if _, exists := namedReg.views[key]; exists {
		logger.Warn("overwriting view (type=%s, name=%q)", typ, name)
	}
	namedReg.views[key] = fn
}

// ---------- Resolution: resolvable -> concrete ----------

// Existing loose-typed variant (kept for compatibility)
// func ResolveNamedResolverWithContext[T any, M any, Context context.CustomContext](ctx Context, resolverName string, v T) M { ... }

// New: strictly typed variant
func ResolveConcreteWithContext[T any, M any, C context.CustomContext](ctx C, resolverName string, v T) (M, error) {
	ensureInitialized()
	var zero M

	actualT := normalizeType(reflect.TypeOf(v))
	cTyp := normalizeType(reflect.TypeOf((*C)(nil)).Elem())

	namedReg.mu.RLock()
	fn, ok := namedReg.ctxResolvers[resolverWithCtxKey{typ: actualT, ctxTyp: cTyp, name: resolverName}]
	namedReg.mu.RUnlock()
	if !ok {
		return zero, fmt.Errorf("no resolver for type=%s, ctx=%s, name=%q", actualT, cTyp, resolverName)
	}

	typed, ok := fn.(func(ctx C, v T) (M, error))
	if !ok {
		return zero, fmt.Errorf("resolver signature mismatch for type=%s, ctx=%s, name=%q", actualT, cTyp, resolverName)
	}
	return typed(ctx, v)
}

// Uses a registered Context factory to build ctx from (w, r, v), then resolves
func ResolveConcreteWithRequest[T any, M any, C context.CustomContext](w http.ResponseWriter, r *http.Request, resolverName string, v T) (M, error) {
	ensureInitialized()
	var zero M

	actualT := normalizeType(reflect.TypeOf(v))
	cTyp := normalizeType(reflect.TypeOf((*C)(nil)).Elem())
	key := resolverWithCtxKey{typ: actualT, ctxTyp: cTyp, name: resolverName}

	namedReg.mu.RLock()
	factory, okF := namedReg.ctxFactories[key]
	resolverFn, okR := namedReg.ctxResolvers[key]
	namedReg.mu.RUnlock()

	if !okR {
		msg := fmt.Sprintf("no resolver registered for type=%s, ctx=%s, name=%q", actualT, cTyp, resolverName)
		logger.Assert(msg)
		return zero, errors.New(msg)
	}
	if !okF {
		msg := fmt.Sprintf("no context factory registered for type=%s, ctx=%s, name=%q", actualT, cTyp, resolverName)
		logger.Assert(msg)
		return zero, errors.New(msg)
	}

	build, ok := factory.(func(http.ResponseWriter, *http.Request, T) (C, error))
	if !ok {
		msg := fmt.Sprintf(
			"context factory signature mismatch for type=%s, ctx=%s, name=%q", actualT, cTyp, resolverName,
		)
		logger.Assert(msg)
		return zero, errors.New(msg)
	}
	ctx, err := build(w, r, v)
	if err != nil {
		msg := fmt.Sprintf(
			"context factory failed for type=%s, ctx=%s, name=%q with error %s", actualT, cTyp, resolverName,
			err.Error(),
		)
		logger.Assert(msg)
		return zero, errors.New(msg)
	}

	typed, ok := resolverFn.(func(ctx C, v T) (M, error))
	if !ok {
		msg := fmt.Sprintf("resolver signature mismatch for type=%s, ctx=%s, name=%q", actualT, cTyp, resolverName)
		logger.Assert(msg)
		return zero, errors.New(msg)
	}
	return typed(ctx, v)
}

// ---------- Resolution: concrete -> view ----------

func ResolveViewFromConcrete[M any](viewName string, payload M) (templ.Component, error) {
	// Reuse a typed-view resolver that accepts any payload
	return ResolveTypedView(viewName, payload)
}

// ResolveTypedView looks up and invokes a registered view by name for the payload's static type.
func ResolveTypedView(viewName string, payload any) (templ.Component, error) {
	payloadType := reflect.TypeOf(payload)
	view, ok := findView(payloadType, viewName)
	if !ok {
		msg := fmt.Sprintf("no named view registered for resolved type %s with name %q", payloadType.String(), viewName)
		logger.Error(msg)
		return nil, fmt.Errorf(msg)
	}

	// Invoke the typed view
	comp, err := callView(view, payload)
	if err != nil {
		return nil, err
	}
	return comp, nil
}

// callView invokes a view func(u U) (templ.Component, error) with a payload of unknown static type.
func callView(view any, payload any) (templ.Component, error) {
	rv := reflect.ValueOf(view)
	if rv.Kind() != reflect.Func {
		msg := "view is not a function"
		logger.Error(msg)
		return nil, fmt.Errorf(msg)
	}

	rt := rv.Type()
	if rt.NumIn() != 1 || rt.NumOut() != 2 {
		msg := "invalid view func signature; expected func(U) (templ.Component, error)"
		logger.Error(msg)
		return nil, fmt.Errorf(msg)
	}
	if !rt.Out(1).Implements(reflect.TypeOf((*error)(nil)).Elem()) {
		msg := "invalid view func signature; second return must be error"
		logger.Error(msg)
		return nil, fmt.Errorf(msg)
	}

	payloadVal := reflect.ValueOf(payload)
	paramType := rt.In(0)

	// Handle type conversion if needed (pointer/value)
	if !payloadVal.Type().AssignableTo(paramType) {
		if paramType.Kind() == reflect.Ptr && payloadVal.Type() == paramType.Elem() {
			payloadVal = payloadVal.Addr()
		} else if payloadVal.Type().Kind() == reflect.Ptr && payloadVal.Type().Elem() == paramType {
			payloadVal = payloadVal.Elem()
		} else {
			msg := fmt.Sprintf("payload type %s is not assignable to view param type %s", payloadVal.Type(), paramType)
			logger.Error(msg)
			return nil, fmt.Errorf(msg)
		}
	}

	out := rv.Call([]reflect.Value{payloadVal})
	if !out[1].IsNil() {
		return nil, out[1].Interface().(error)
	}

	comp, ok := out[0].Interface().(templ.Component)
	if !ok {
		msg := "view did not return templ.Component as first return value"
		logger.Error(msg)
		return nil, fmt.Errorf(msg)
	}
	return comp, nil
}

// ---------- Resolution: resolvable -> concrete -> view ----------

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

// ---------- Existing helpers (kept as-is, minor safety tweaks if desired) ----------

// findResolver looks for a resolver by dereferencing pointers to find the concrete type
func findResolver(typ reflect.Type, name string) (any, bool) {
	namedReg.mu.RLock()
	defer namedReg.mu.RUnlock()

	concreteType := normalizeType(typ)
	resolver, ok := namedReg.resolvers[resolverKey{typ: concreteType, name: name}]
	return resolver, ok
}

// findView looks for a view by dereferencing pointers to find the concrete type
func findView(typ reflect.Type, name string) (any, bool) {
	namedReg.mu.RLock()
	defer namedReg.mu.RUnlock()

	concreteType := normalizeType(typ)

	// First, try exact match
	if view, ok := namedReg.views[viewKey{typ: concreteType, name: name}]; ok {
		return view, true
	}

	// If no exact match, check if any registered view accepts an interface this type implements
	for key, view := range namedReg.views {
		if key.name == name && key.typ.Kind() == reflect.Interface {
			if concreteType.Implements(key.typ) {
				return view, true
			}
			// Also check pointer type implements the interface
			if concreteType.Kind() != reflect.Ptr {
				ptrType := reflect.PtrTo(concreteType)
				if ptrType.Implements(key.typ) {
					return view, true
				}
			}
		}
	}

	return nil, false
}

// ---------- MUST guards for deterministic failures ---------- //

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
