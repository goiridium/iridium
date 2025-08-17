package presenter

import (
	"fmt"
	"net/http"
	"reflect"

	"github.com/a-h/templ"
)

// ViewFactory is an internal adapter that wraps type-safe factories.
type ViewFactory func(value any) (templ.Component, error)
type ResolverFactory func(w http.ResponseWriter, r *http.Request, v any) (Resolvable, error)

type viewKey struct {
	t    reflect.Type
	name string
}

type Registry struct {
	views     map[viewKey]ViewFactory
	resolvers map[reflect.Type]ResolverFactory
}

// Existing constructor remains unchanged.
func NewRegistry() *Registry {
	return &Registry{
		views:     make(map[viewKey]ViewFactory),
		resolvers: make(map[reflect.Type]ResolverFactory),
	}
}

// Existing untyped registration (no change).
func (r *Registry) Register(t reflect.Type, name string, f ViewFactory) {
	r.views[viewKey{t: t, name: name}] = f
}

// Helper: default view name used when none provided.
const DefaultViewName = "default"

// Helper to get reflect.Type for T.
func typeOf[T any]() reflect.Type {
	var zero *T
	return reflect.TypeOf(zero).Elem()
}

// FIX: Use a generic, package-level function instead of a generic method.
func RegisterView[T any](r *Registry, name string, vf func(v T) (templ.Component, error)) {
	t := typeOf[T]()
	wrapped := func(value any) (templ.Component, error) {
		c, ok := value.(T)
		if !ok {
			return nil, fmt.Errorf("view type mismatch: got %T, want %v", value, t)
		}
		return vf(c)
	}
	r.Register(t, name, wrapped)
}

// RegisterResolver wires a typed resolver into the untyped map safely.
// It accepts values assignable to T and also registers pointer/value counterparts
// to avoid common pointer-mismatch issues.
func RegisterResolver[T any](reg *Registry, f func(w http.ResponseWriter, r *http.Request, v T) (Resolvable, error)) {
	if reg.resolvers == nil {
		reg.resolvers = make(map[reflect.Type]ResolverFactory)
	}

	tt := typeOf[T]() // reflect.Type of T

	adapter := func(w http.ResponseWriter, r *http.Request, v any) (Resolvable, error) {
		rv := reflect.ValueOf(v)
		if !rv.IsValid() {
			return nil, fmt.Errorf("resolver: got <nil>, want %v", tt)
		}

		// Fast path: exact or assignable type
		if rv.Type().AssignableTo(tt) {
			return f(w, r, rv.Convert(tt).Interface().(T))
		}

		// Try pointer/value shims to be forgiving:
		// - If v is a value and T is a pointer, take address (if addressable)
		if tt.Kind() == reflect.Ptr && rv.CanAddr() && rv.Addr().Type().AssignableTo(tt) {
			return f(w, r, rv.Addr().Convert(tt).Interface().(T))
		}
		// - If v is a pointer and T is a value, dereference (if possible)
		if rv.Kind() == reflect.Ptr && rv.Elem().IsValid() && rv.Elem().Type().AssignableTo(tt) {
			return f(w, r, rv.Elem().Convert(tt).Interface().(T))
		}

		return nil, fmt.Errorf("resolver: expected %v, got %v", tt, rv.Type())
	}

	// Register exact T
	reg.resolvers[tt] = adapter

	// Also register pointer/value counterpart to reduce mismatches.
	if tt.Kind() == reflect.Ptr {
		reg.resolvers[tt.Elem()] = adapter
	} else {
		reg.resolvers[reflect.PointerTo(tt)] = adapter
	}
}
