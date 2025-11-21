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

func enforceConcreteType(t reflect.Type, contextMsg string) {
	if t.Kind() == reflect.Ptr {
		msg := fmt.Sprintf("Iridium Bootstrap Error: %s requires a CONCRETE type (e.g. User), not a pointer. Got: %s", contextMsg, t.Name())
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
	views := staticReg.views.Load()
	view, ok := views[name]
	if !ok {
		msg := fmt.Sprintf("no static view registered with name %q", name)
		logger.Error(msg)
		return nil, errors.New(msg)
	}
	return view, nil
}

// ---------- Registration: Views (Concrete Key -> Pointer Sig) ----------

func RegisterNamedView[U any](name string, fn func(u *U) (templ.Component, error)) {
	ensureInitialized()

	uType := reflect.TypeFor[U]()
	enforceConcreteType(uType, "RegisterNamedView (Model U)")

	key := viewKey{typ: uType, name: name}
	namedReg.views.Store(key, fn)
}

// ---------- Registration: Actions ----------

// RegisterAction keys by Concrete types, but fn expects Pointers (*T, *Context)
func RegisterAction[T any, Context context.CustomContext](path string, fn func(ctx *Context), v *T, mux wrapper.IMux) {
	ensureInitialized()

	// Key by Concrete Type
	tType := reflect.TypeFor[T]()
	ctxType := reflect.TypeFor[Context]()

	enforceConcreteType(tType, "RegisterAction (Payload T)")
	enforceConcreteType(ctxType, "RegisterAction (Context)")

	mux.HandleFunc(path, func(writer http.ResponseWriter, request *http.Request) {
		factories := namedReg.actionCtxFactories.Load()

		resolverK := actionResolvers{typ: tType, ctxTyp: ctxType, path: path}
		factory, ok := factories[resolverK]

		if !ok {
			// Fallback to wildcard
			resolverK = actionResolvers{typ: tType, ctxTyp: ctxType, path: "*"}
			factory, ok = factories[resolverK]
			if !ok {
				msg := fmt.Sprintf("no context factory registered for action type=%s, ctx=%s, path=%q", tType, ctxType, path)
				logger.Error(msg)
				http.Error(writer, "Internal Server Error", http.StatusInternalServerError)
				return
			}
		}

		tracked := &trackedResponseWriter{ResponseWriter: writer}

		// Factory expects pointers: func(..., *T) (*Context, error)
		builder, ok := factory.(func(http.ResponseWriter, *http.Request, *T) (*Context, error))
		if !ok {
			logger.Error("action factory signature mismatch")
			return
		}

		// v is already *T
		ctx, err := builder(tracked, request, v)
		if err != nil {
			logger.Error("context factory failed: %v", err)
			return
		}

		// fn expects pointer: func(*Context)
		fn(ctx)

		if !tracked.headersWritten {
			writer.Header().Set("Content-Type", "text/plain; charset=utf-8")
			writer.WriteHeader(http.StatusOK)
			writer.Write([]byte(""))
		}
	})
}

func RegisterActionContextFactory[T any, Context context.CustomContext](
	path string,
	factory func(w http.ResponseWriter, r *http.Request, v *T) (*Context, error),
) {
	ensureInitialized()

	tType := reflect.TypeFor[T]()
	ctxType := reflect.TypeFor[Context]()

	enforceConcreteType(tType, "RegisterActionContextFactory (Payload T)")
	enforceConcreteType(ctxType, "RegisterActionContextFactory (Context)")

	key := actionResolvers{typ: tType, ctxTyp: ctxType, path: path}
	namedReg.actionCtxFactories.Store(key, factory)
}

func RegisterActionContextFactoryAllRoutes[T any, Context context.CustomContext](
	factory func(w http.ResponseWriter, r *http.Request, v *T) (*Context, error),
) {
	ensureInitialized()

	tType := reflect.TypeFor[T]()
	ctxType := reflect.TypeFor[Context]()

	enforceConcreteType(tType, "RegisterActionContextFactoryAllRoutes (Payload T)")
	enforceConcreteType(ctxType, "RegisterActionContextFactoryAllRoutes (Context)")

	key := actionResolvers{typ: tType, ctxTyp: ctxType, path: "*"}
	namedReg.actionCtxFactories.Store(key, factory)
}

// ---------- Registration: Resolvers (Concrete Key -> Pointer Sig) ----------

// RegisterContextResolver keys by T, M, C (Concrete) but fn takes (*C, *T) returns (*M)
func RegisterContextResolver[T any, M any, C context.CustomContext](name string, fn func(ctx *C, v *T) (*M, error)) {
	ensureInitialized()

	tType := reflect.TypeFor[T]()
	mType := reflect.TypeFor[M]()
	cType := reflect.TypeFor[C]()

	enforceConcreteType(tType, "RegisterContextResolver (Input T)")
	enforceConcreteType(mType, "RegisterContextResolver (Output M)")
	enforceConcreteType(cType, "RegisterContextResolver (Context C)")

	key := resolverWithCtxKey{typ: tType, ctxTyp: cType, name: name}

	currentResolvers := namedReg.ctxResolvers.Load()
	if _, exists := currentResolvers[key]; exists {
		logger.Warn("overwriting resolver (type=%s, ctx=%s, name=%q)", tType, cType, name)
	}

	namedReg.ctxResolvers.Store(key, fn)
	logger.Debug("registered typed resolver %s (type=%s, ctx=%s)", name, tType, cType)
}

func RegisterContextFactory[T any, C context.CustomContext](name string, factory func(w http.ResponseWriter, r *http.Request, v *T) (*C, error)) {
	ensureInitialized()

	tType := reflect.TypeFor[T]()
	cType := reflect.TypeFor[C]()

	enforceConcreteType(tType, "RegisterContextFactory (Input T)")
	enforceConcreteType(cType, "RegisterContextFactory (Context C)")

	key := resolverWithCtxKey{typ: tType, ctxTyp: cType, name: name}
	namedReg.ctxFactories.Store(key, factory)
	logger.Debug("registered context factory %s (type=%s, ctx=%s)", name, tType, cType)
}

func ResolveContextFromRequest[T any, C context.CustomContext](resolverName string, w http.ResponseWriter, r *http.Request, v *T) (*C, error) {
	if r == nil {
		return nil, errors.New("can not resolve context with a nil request")
	}
	if v == nil {
		return nil, errors.New("can not resolve context with a nil resolvable")
	}
	if resolverName == "" {
		return nil, errors.New("can not resolve context with a empty resolver name")
	}

	tType := reflect.TypeFor[T]()
	cType := reflect.TypeFor[C]()
	key := resolverWithCtxKey{typ: tType, ctxTyp: cType, name: resolverName}
	factories := namedReg.ctxFactories.Load()
	factory, okF := factories[key]
	if !okF {
		msg := fmt.Sprintf("no context factory registered for type=%s, ctx=%s, name=%q", tType, cType, resolverName)
		logger.Assert(msg)
		return nil, errors.New(msg)
	}
	build, ok := factory.(func(http.ResponseWriter, *http.Request, *T) (*C, error))
	if !ok {
		return nil, fmt.Errorf("context factory signature mismatch for type=%s", tType)
	}
	ctx, err := build(w, r, v)
	if err != nil {
		return nil, err
	}
	if ctx == nil {
		return nil, errors.New("context factory returned nil context")
	}
	return ctx, nil
}

// ---------- Resolution: Resolvable (Pointer Arg) -> Concrete Key -> Pointer Sig ----------

// ResolveConcreteWithContext takes *T and *C, looks up using Concrete types, calls func(*C, *T)
func ResolveConcreteWithContext[T any, M any, C context.CustomContext](ctx *C, resolverName string, v *T) (*M, error) {
	ensureInitialized()
	if ctx == nil {
		return nil, errors.New("you attempted to resolve a resolvable variant with a nil context")
	}
	if resolverName == "" {
		return nil, errors.New("you attempted to resolve a resolvable variant with a blank resolver name")
	}
	if v == nil {
		return nil, errors.New("you provided a nil resolvable type to your resolver")
	}

	// Key by Concrete Type (Compile-time check)
	tType := reflect.TypeFor[T]()
	cType := reflect.TypeFor[C]()

	resolvers := namedReg.ctxResolvers.Load()
	fn, ok := resolvers[resolverWithCtxKey{typ: tType, ctxTyp: cType, name: resolverName}]

	if !ok {
		return nil, fmt.Errorf("no resolver registered for type=%s, ctx=%s, name=%q", tType, cType, resolverName)
	}

	// Cast to pointer signature
	typed, ok := fn.(func(ctx *C, v *T) (*M, error))
	if !ok {
		return nil, fmt.Errorf("resolver signature mismatch for type=%s, ctx=%s", tType, cType)
	}
	concrete, err := typed(ctx, v)
	if err != nil {
		return nil, err
	}
	if concrete == nil {
		return nil, errors.New("resolver returned a nil concrete")
	}
	return concrete, err
}

func ResolveConcreteWithRequest[T any, M any, C context.CustomContext](w http.ResponseWriter, r *http.Request, resolverName string, v *T) (*M, error) {
	ensureInitialized()
	ctx, err := ResolveContextFromRequest[T, C](resolverName, w, r, v)
	if err != nil {
		return nil, err
	}
	concrete, err := ResolveConcreteWithContext[T, M, C](ctx, resolverName, v)
	if err != nil {
		return nil, err
	}
	return concrete, nil
}

// ---------- Resolution: Concrete -> View ----------

func ResolveViewFromConcrete[M any](viewName string, payload *M) (templ.Component, error) {
	// M is Concrete. Payload is *M.
	// ResolveTypedView expects 'any', but handles finding the Concrete key.
	return ResolveTypedView(viewName, payload)
}

func ResolveTypedView(viewName string, payload any) (templ.Component, error) {
	payloadType := reflect.TypeOf(payload)

	if payloadType == nil {
		return nil, errors.New("view payload cannot be nil (untyped)")
	}
	// Must be a pointer to resolve to a concrete key
	if payloadType.Kind() != reflect.Ptr {
		return nil, fmt.Errorf("view payload must be a pointer (e.g. *User), got %s", payloadType)
	}

	// Key is the ELEMENT (Concrete) type
	concreteType := payloadType.Elem()

	view, ok := findView(concreteType, viewName)
	if !ok {
		msg := fmt.Sprintf("no named view registered for type %s with name %q", concreteType, viewName)
		return nil, errors.New(msg)
	}

	return callView(view, payload)
}

// callView invokes a view via reflection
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

// ---------- Resolution: Pipeline ----------

func ResolveComponentFromResolvableWithContext[T any, M any, C context.CustomContext](
	ctx *C,
	resolverName string,
	viewName string,
	v *T,
) (templ.Component, error) {
	// 1. Resolve Data (*T -> *M)
	payload, err := ResolveConcreteWithContext[T, M, C](ctx, resolverName, v)
	if err != nil {
		return nil, err
	}
	// 2. Resolve View (payload is *M)
	return ResolveViewFromConcrete[M](viewName, payload)
}

func ResolveComponentFromResolvableWithRequest[T any, M any, C context.CustomContext](
	w http.ResponseWriter,
	r *http.Request,
	resolverName string,
	viewName string,
	v *T,
) (templ.Component, error) {
	// 1. Resolve Data
	payload, err := ResolveConcreteWithRequest[T, M, C](w, r, resolverName, v)
	if err != nil {
		return nil, err
	}
	// 2. Resolve View
	return ResolveViewFromConcrete[M](viewName, payload)
}

// ---------- Helpers ----------

func findView(typ reflect.Type, name string) (any, bool) {
	views := namedReg.views.Load()
	if view, ok := views[viewKey{typ: typ, name: name}]; ok {
		return view, true
	}
	return nil, false
}

// ---------- MUST Guards ---------- //

func MustResolveConcreteWithContext[T any, M any, C context.CustomContext](ctx *C, resolverName string, v *T) *M {
	m, err := ResolveConcreteWithContext[T, M, C](ctx, resolverName, v)
	if err != nil {
		logger.Assert("MustResolveConcreteWithContext failed: %v", err)
		return nil
	}
	return m
}

func MustResolveConcreteWithRequest[T any, M any, C context.CustomContext](w http.ResponseWriter, r *http.Request, resolverName string, v *T) *M {
	m, err := ResolveConcreteWithRequest[T, M, C](w, r, resolverName, v)
	if err != nil {
		logger.Assert("MustResolveConcreteWithRequest failed: %v", err)
		return nil
	}
	return m
}

func MustResolveViewFromConcrete[M any](viewName string, payload *M) templ.Component {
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
	ctx *C,
	resolverName string,
	viewName string,
	v *T,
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
	v *T,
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
