package bootstrap

import (
	"fmt"
	"github.com/a-h/templ"
	"net/http"
	"reflect"
	"sync"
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
	namedOnce.Do(func() {
		namedReg.resolvers = make(map[resolverKey]any)
		namedReg.views = make(map[viewKey]any)
		staticReg.views = make(map[staticViewKey]templ.Component)
	})
}

// RegisterNamedResolver registers a resolver for a given type T under a string name.
// Multiple resolvers for the same T can exist, distinguished by name.
func RegisterNamedResolver[T any](name string, fn func(w http.ResponseWriter, r *http.Request, v T) (Resolvable, error)) {
	ensureNamed()
	key := resolverKey{typ: reflect.TypeOf((*T)(nil)).Elem(), name: name}

	namedReg.mu.Lock()
	defer namedReg.mu.Unlock()
	namedReg.resolvers[key] = fn
}

// RegisterNamedView registers a view renderer for a concrete resolved model U under a string name.
// Multiple views for the same U can exist, distinguished by name.
func RegisterNamedView[U any](name string, fn func(u U) (templ.Component, error)) {
	ensureNamed()
	key := viewKey{typ: reflect.TypeOf((*U)(nil)).Elem(), name: name}

	namedReg.mu.Lock()
	defer namedReg.mu.Unlock()
	namedReg.views[key] = fn
}

func RegisterStaticView(name string, component templ.Component) {
	ensureNamed()
	namedReg.mu.Lock()
	defer namedReg.mu.Unlock()
	staticReg.views[name] = component
}

// ResolveToComponent performs resolution using the named resolver for T, then renders
// using the named view for the concrete resolved model type returned by the resolver.
func ResolveToComponent[T any](w http.ResponseWriter, r *http.Request, resolverName string, viewName string, v T) (templ.Component, error) {
	ensureNamed()

	// 1) Lookup resolver by (T, resolverName)
	resKey := resolverKey{typ: reflect.TypeOf((*T)(nil)).Elem(), name: resolverName}

	namedReg.mu.RLock()
	resolver, ok := namedReg.resolvers[resKey]
	namedReg.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("no named resolver registered for type %s with name %q", resKey.typ.String(), resolverName)
	}

	typedResolver, ok := resolver.(func(http.ResponseWriter, *http.Request, T) (Resolvable, error))
	if !ok {
		return nil, fmt.Errorf("invalid resolver signature for %s/%q", resKey.typ.String(), resolverName)
	}

	// 2) Execute resolver to produce a Resolvable (often a ResolvableFunc)
	resolved, err := typedResolver(w, r, v)
	if err != nil {
		return nil, err
	}
	if resolved == nil {
		return nil, fmt.Errorf("resolver %s/%q returned nil Resolvable", resKey.typ.String(), resolverName)
	}

	// 3) Execute the Resolvable to obtain the concrete payload model
	payloadFactory, ok := resolved.(ResolvableFunc)
	if !ok {
		// Support direct inline func without the type name, just in case
		if pf, ok2 := any(resolved).(func(http.ResponseWriter, *http.Request) (any, error)); ok2 {
			payloadFactory = pf
		} else {
			return nil, fmt.Errorf("resolver %s/%q returned value that is not a ResolvableFunc", resKey.typ.String(), resolverName)
		}
	}

	payload, err := payloadFactory(w, r)
	if err != nil {
		return nil, err
	}
	if payload == nil {
		return nil, fmt.Errorf("resolver %s/%q returned a nil payload", resKey.typ.String(), resolverName)
	}

	// 4) Lookup view by concrete payload type and viewName
	payloadType := reflect.TypeOf(payload)
	vKey := viewKey{typ: payloadType, name: viewName}

	namedReg.mu.RLock()
	view, ok := namedReg.views[vKey]
	namedReg.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("no named view registered for resolved type %s with name %q", payloadType.String(), viewName)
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
	vKey := viewKey{typ: payloadType, name: viewName}

	namedReg.mu.RLock()
	view, ok := namedReg.views[vKey]
	namedReg.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("no named view registered for resolved type %s with name %q", payloadType.String(), viewName)
	}

	// 5) Invoke the typed view
	comp, err := callView(view, payload)
	if err != nil {
		return nil, err
	}
	return comp, nil
}

func ResolveStatic(viewName string) (templ.Component, error) {
	namedReg.mu.RLock()
	view, ok := staticReg.views[viewName]
	namedReg.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("no named view registered view with name %q", viewName)
	}
	return view, nil
}

// Helper to invoke a typed view func(u U) (templ.Component, error) with a payload of unknown static type.
func callView(view any, payload any) (templ.Component, error) {
	rv := reflect.ValueOf(view)
	if rv.Kind() != reflect.Func {
		return nil, fmt.Errorf("view is not a function")
	}

	rt := rv.Type()
	if rt.NumIn() != 1 || rt.NumOut() != 2 {
		return nil, fmt.Errorf("invalid view func signature; expected func(U) (templ.Component, error)")
	}
	if !rt.Out(1).Implements(reflect.TypeOf((*error)(nil)).Elem()) {
		return nil, fmt.Errorf("invalid view func signature; second return must be error")
	}

	in := reflect.ValueOf(payload)
	if !in.IsValid() || !in.Type().AssignableTo(rt.In(0)) {
		return nil, fmt.Errorf("payload type %s is not assignable to view param type %s", in.Type(), rt.In(0))
	}

	out := rv.Call([]reflect.Value{in})
	if !out[1].IsNil() {
		return nil, out[1].Interface().(error)
	}

	comp, ok := out[0].Interface().(templ.Component)
	if !ok {
		return nil, fmt.Errorf("view did not return templ.Component as first return value")
	}
	return comp, nil
}
