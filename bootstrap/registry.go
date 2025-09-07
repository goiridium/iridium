package bootstrap

import (
	"fmt"
	"net/http"
	"reflect"
	"sync"

	"github.com/a-h/templ"

	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/logger"
)

// Resolvable represents a value that can be executed later to produce the concrete payload.
// Conventionally, this will be a ResolvableFunc.
type Resolvable = any

// ResolvableFunc is the standard executable form of a Resolvable.
// It produces the concrete payload for a view.
type ResolvableFunc func(w http.ResponseWriter, r *http.Request) (any, error)

type resolverKey struct {
	typ  reflect.Type
	name string
}

type viewKey struct {
	typ  reflect.Type
	name string
}

type staticViewKey = string

var (
	namedOnce sync.Once
	namedReg  struct {
		mu        sync.RWMutex
		resolvers map[resolverKey]any // resolver func typed by T
		views     map[viewKey]any     // view func typed by U
	}
	staticReg struct {
		mu    sync.RWMutex
		views map[staticViewKey]templ.Component
	}
)

func ensureNamed() {
	namedOnce.Do(
		func() {
			namedReg.resolvers = make(map[resolverKey]any)
			namedReg.views = make(map[viewKey]any)
			staticReg.views = make(map[staticViewKey]templ.Component)
		},
	)
}

func RegisterNamedResolverWithContext[T any, Context context.CustomContext](name string, fn func(ctx Context, v T) (any, error)) {
	ensureNamed()
	var zero T
	typ := reflect.TypeOf(zero)

	namedReg.mu.Lock()
	defer namedReg.mu.Unlock()

	namedReg.resolvers[resolverKey{typ: typ, name: name}] = fn
	logger.Debug("registered named resolver %s", name)
}

func ResolveNamedResolverWithContext[T any, M any, Context context.CustomContext](ctx Context, resolverName string, v T) M {
	ensureNamed()

	var zero M

	// Get the actual type of the value passed in
	actualType := reflect.TypeOf(v)

	namedReg.mu.RLock()
	defer namedReg.mu.RUnlock()
	namedResolver, ok := namedReg.resolvers[resolverKey{typ: actualType, name: resolverName}]
	if !ok {
		msg := fmt.Sprintf("no named resolver registered for type %s with name %q", actualType.String(), resolverName)
		logger.Assert(msg)
		return zero
	}
	resolver := namedResolver.(func(ctx Context, v T) (Resolvable, error))
	resolved, err := resolver(ctx, v)
	if err != nil {
		logger.Assert("FAILURE")
		return zero
	}
	return resolved.(M)
}

// RegisterNamedResolver registers a resolver for a given type T under a string name. Resolvers convert resolvable structs -> concrete by providing a user defined context, as part of the request.
// Multiple resolvers for the same T can exist, distinguished by name.
func RegisterNamedResolver[T any](name string, fn func(w http.ResponseWriter, r *http.Request, v T) (Resolvable, error)) {
	ensureNamed()

	typ := reflect.TypeOf((*T)(nil)).Elem()
	// Always use the concrete type (dereference pointers)
	if typ.Kind() == reflect.Ptr {
		typ = typ.Elem()
	}

	namedReg.mu.Lock()
	defer namedReg.mu.Unlock()

	namedReg.resolvers[resolverKey{typ: typ, name: name}] = fn
}

// RegisterNamedView registers a view renderer for type U with the given name.
func RegisterNamedView[U any](name string, fn func(u U) (templ.Component, error)) {
	ensureNamed()

	typ := reflect.TypeOf((*U)(nil)).Elem()
	// Always use the concrete type (dereference pointers)
	if typ.Kind() == reflect.Ptr {
		typ = typ.Elem()
	}

	namedReg.mu.Lock()
	defer namedReg.mu.Unlock()

	namedReg.views[viewKey{typ: typ, name: name}] = fn
}

func RegisterStaticView(name string, component templ.Component) {
	ensureNamed()
	staticReg.mu.Lock()
	defer staticReg.mu.Unlock()
	staticReg.views[name] = component
}

// findResolver looks for a resolver by dereferencing pointers to find the concrete type
func findResolver(typ reflect.Type, name string) (any, bool) {
	namedReg.mu.RLock()
	defer namedReg.mu.RUnlock()

	// Always dereference to concrete type for lookup
	concreteType := typ
	if concreteType.Kind() == reflect.Ptr {
		concreteType = concreteType.Elem()
	}

	resolver, ok := namedReg.resolvers[resolverKey{typ: concreteType, name: name}]
	return resolver, ok
}

// findView looks for a view by dereferencing pointers to find the concrete type
func findView(typ reflect.Type, name string) (any, bool) {
	namedReg.mu.RLock()
	defer namedReg.mu.RUnlock()

	// Always dereference to concrete type for lookup
	concreteType := typ
	if concreteType.Kind() == reflect.Ptr {
		concreteType = concreteType.Elem()
	}

	view, ok := namedReg.views[viewKey{typ: concreteType, name: name}]
	return view, ok
}

func ResolveToConcreteSafe[T any, M any](w http.ResponseWriter, r *http.Request, resolverName string, v T) M {
	resolved, err := ResolveToConcrete[T, M](w, r, resolverName, v)
	if err != nil {
		logger.Assert("Failed to resolve component: "+err.Error(), err != nil, "")
		panic("a")
	}
	return resolved
}

func ResolveToConcrete[T any, M any](w http.ResponseWriter, r *http.Request, resolverName string, v T) (M, error) {
	ensureNamed()
	var zero M

	// Get the actual type of the value passed in
	actualType := reflect.TypeOf(v)

	// 1) Lookup resolver by (actualType, resolverName)
	resolver, ok := findResolver(actualType, resolverName)
	if !ok {
		msg := fmt.Sprintf("no named resolver registered for type %s with name %q", actualType.String(), resolverName)
		logger.Error(msg)
		return zero, fmt.Errorf(msg)
	}

	// 2) Execute resolver - we need to handle the type conversion carefully
	resolved, err := callResolver(resolver, w, r, v)
	if err != nil {
		return zero, err
	}
	if resolved == nil {
		msg := fmt.Sprintf("resolver %s/%q returned nil Resolvable", actualType.String(), resolverName)
		logger.Error(msg)
		return zero, fmt.Errorf(msg)
	}
	payloadFactory, ok := resolved.(ResolvableFunc)
	if !ok {
		// Support direct inline func without the type name, just in case
		if pf, ok2 := any(resolved).(func(http.ResponseWriter, *http.Request) (any, error)); ok2 {
			payloadFactory = pf
		} else {
			msg := fmt.Sprintf(
				"resolver %s/%q returned value that is not a ResolvableFunc", actualType.String(), resolverName,
			)
			logger.Error(msg)
			return zero, fmt.Errorf(msg)
		}
	}

	payload, err := payloadFactory(w, r)
	if err != nil {
		return zero, err
	}
	if payload == nil {
		msg := fmt.Sprintf("resolver %s/%q returned a nil payload", actualType.String(), resolverName)
		logger.Error(msg)
		return zero, fmt.Errorf(msg)
	}
	return payload.(M), nil
}

// ResolveToComponentSafe performs resolution using the named resolver for T, then renders
// using the named view for the concrete resolved model type returned by the resolver.
// If an error occurs, a NopComponent is returned.
func ResolveToComponentSafe[T any](w http.ResponseWriter, r *http.Request, resolverName string, viewName string, v T) templ.Component {
	resolved, err := ResolveToComponent[T](w, r, resolverName, viewName, v)
	if err != nil {
		logger.Assert("Failed to resolve component: "+err.Error(), err != nil, "")
		return templ.NopComponent
	}
	return resolved
}

// ResolveToComponent performs resolution using the named resolver for T, then renders
// using the named view for the concrete resolved model type returned by the resolver.
func ResolveToComponent[T any](w http.ResponseWriter, r *http.Request, resolverName string, viewName string, v T) (templ.Component, error) {
	ensureNamed()

	// Get the actual type of the value passed in
	actualType := reflect.TypeOf(v)

	// 1) Lookup resolver by (actualType, resolverName)
	resolver, ok := findResolver(actualType, resolverName)
	if !ok {
		msg := fmt.Sprintf("no named resolver registered for type %s with name %q", actualType.String(), resolverName)
		logger.Error(msg)
		return nil, fmt.Errorf(msg)
	}

	// 2) Execute resolver - we need to handle the type conversion carefully
	resolved, err := callResolver(resolver, w, r, v)
	if err != nil {
		return nil, err
	}
	if resolved == nil {
		msg := fmt.Sprintf("resolver %s/%q returned nil Resolvable", actualType.String(), resolverName)
		logger.Error(msg)
		return nil, fmt.Errorf(msg)
	}

	// 3) Execute the Resolvable to obtain the concrete payload model
	payloadFactory, ok := resolved.(ResolvableFunc)
	if !ok {
		// Support direct inline func without the type name, just in case
		if pf, ok2 := any(resolved).(func(http.ResponseWriter, *http.Request) (any, error)); ok2 {
			payloadFactory = pf
		} else {
			msg := fmt.Sprintf(
				"resolver %s/%q returned value that is not a ResolvableFunc", actualType.String(), resolverName,
			)
			logger.Error(msg)
			return nil, fmt.Errorf(msg)
		}
	}

	payload, err := payloadFactory(w, r)
	if err != nil {
		return nil, err
	}
	if payload == nil {
		msg := fmt.Sprintf("resolver %s/%q returned a nil payload", actualType.String(), resolverName)
		logger.Error(msg)
		return nil, fmt.Errorf(msg)
	}

	// 4) Lookup view by concrete payload type and viewName
	payloadType := reflect.TypeOf(payload)
	view, ok := findView(payloadType, viewName)
	if !ok {
		msg := fmt.Sprintf("no named view registered for resolved type %s with name %q", payloadType.String(), viewName)
		logger.Error(msg)
		return nil, fmt.Errorf(msg)
	}

	// 5) Invoke the typed view
	comp, err := callView(view, payload)
	if err != nil {
		return nil, err
	}
	return comp, nil
}

func ResolveTypedView[T any](viewName string, payload any) (templ.Component, error) {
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

func ResolveStatic(viewName string) (templ.Component, error) {
	staticReg.mu.RLock()
	view, ok := staticReg.views[viewName]
	staticReg.mu.RUnlock()
	if !ok {
		msg := fmt.Sprintf("no named view registered view with name %q", viewName)
		logger.Error(msg)
		return nil, fmt.Errorf(msg)
	}
	return view, nil
}

func ResolveStaticSafe(viewName string) templ.Component {
	view, err := ResolveStatic(viewName)
	if err != nil {
		logger.Assert("Failed to resolve static view: "+err.Error(), err != nil, "")
		return templ.NopComponent
	}
	return view
}

// callResolver handles calling a resolver with proper type conversion
func callResolver(resolver any, w http.ResponseWriter, r *http.Request, v any) (Resolvable, error) {
	rv := reflect.ValueOf(resolver)
	if rv.Kind() != reflect.Func {
		msg := fmt.Sprintf("resolver is not a function")
		logger.Error(msg)
		return nil, fmt.Errorf(msg)
	}

	rt := rv.Type()
	if rt.NumIn() != 3 || rt.NumOut() != 2 {
		msg := fmt.Sprintf("invalid resolver func signature; expected func(http.ResponseWriter, *http.Request, T) (Resolvable, error)")
		logger.Error(msg)
		return nil, fmt.Errorf(msg)
	}

	// Convert parameters
	wVal := reflect.ValueOf(w)
	rVal := reflect.ValueOf(r)
	vVal := reflect.ValueOf(v)

	// Handle type conversion if needed
	paramType := rt.In(2)
	if !vVal.Type().AssignableTo(paramType) {
		// Try pointer conversion
		if paramType.Kind() == reflect.Ptr && vVal.Type() == paramType.Elem() {
			vVal = vVal.Addr()
		} else if vVal.Type().Kind() == reflect.Ptr && vVal.Type().Elem() == paramType {
			vVal = vVal.Elem()
		} else {
			msg := fmt.Sprintf("value type %s is not assignable to resolver param type %s", vVal.Type(), paramType)
			logger.Error(msg)
			return nil, fmt.Errorf(msg)
		}
	}

	out := rv.Call([]reflect.Value{wVal, rVal, vVal})
	if !out[1].IsNil() {
		return nil, out[1].Interface().(error)
	}

	return out[0].Interface(), nil
}

// Helper to invoke a typed view func(u U) (templ.Component, error) with a payload of unknown static type.
func callView(view any, payload any) (templ.Component, error) {
	rv := reflect.ValueOf(view)
	if rv.Kind() != reflect.Func {
		msg := fmt.Sprintf("view is not a function")
		logger.Error(msg)
		return nil, fmt.Errorf(msg)
	}

	rt := rv.Type()
	if rt.NumIn() != 1 || rt.NumOut() != 2 {
		msg := fmt.Sprintf("invalid view func signature; expected func(U) (templ.Component, error)")
		logger.Error(msg)
		return nil, fmt.Errorf(msg)
	}
	if !rt.Out(1).Implements(reflect.TypeOf((*error)(nil)).Elem()) {
		msg := fmt.Sprintf("invalid view func signature; second return must be error")
		logger.Error(msg)
		return nil, fmt.Errorf(msg)
	}

	payloadVal := reflect.ValueOf(payload)
	paramType := rt.In(0)

	// Handle type conversion if needed
	if !payloadVal.Type().AssignableTo(paramType) {
		// Try pointer conversion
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
		msg := fmt.Sprintf("view did not return templ.Component as first return value")
		logger.Error(msg)
		return nil, fmt.Errorf(msg)
	}
	return comp, nil
}
