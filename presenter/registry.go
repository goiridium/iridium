package presenter

import (
	"fmt"
	"reflect"

	"github.com/a-h/templ"
)

// ViewFactory is an internal adapter that wraps type-safe factories.
type ViewFactory func(value any) (templ.Component, error)
type ResolverFactory func(v any) (Resolvable, error)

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
