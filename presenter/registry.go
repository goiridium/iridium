package presenter

import (
	"fmt"
	"reflect"
	"sync"

	"github.com/a-h/templ"
)

// ViewFactory is an internal adapter that wraps type-safe factories.
type ViewFactory func(value any) (templ.Component, error)

type viewKey struct {
	t    reflect.Type
	name string
}

type Registry struct {
	mu    sync.RWMutex
	views map[viewKey]ViewFactory
}

func NewRegistry() *Registry {
	return &Registry{
		views: make(map[viewKey]ViewFactory),
	}
}

// Non-generic method (valid in Go).
func (r *Registry) Register(t reflect.Type, name string, f ViewFactory) {
	r.mu.Lock()
	r.views[viewKey{t: t, name: name}] = f
	r.mu.Unlock()
}

func (r *Registry) Get(t reflect.Type, name string) (ViewFactory, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	f, ok := r.views[viewKey{t: t, name: name}]
	return f, ok
}

// Ergonomic, type-safe TOP-LEVEL helpers (allowed generics).
func RegisterView[T any](r *Registry, f func(T) templ.Component) {
	RegisterViewNamed[T](r, "default", f)
}

func RegisterViewNamed[T any](r *Registry, name string, f func(T) templ.Component) {
	t := reflect.TypeOf((*T)(nil)).Elem()

	r.Register(t, name, func(v any) (templ.Component, error) {
		casted, ok := v.(T)
		if !ok {
			return nil, fmt.Errorf("view factory type mismatch: got %T, want %v", v, t)
		}
		return f(casted), nil
	})
}
