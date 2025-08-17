package presenter

import (
	"fmt"
	"net/http"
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
	mu        sync.RWMutex
	views     map[viewKey]ViewFactory
	resolvers map[reflect.Type]ResolverFactory
}

func NewRegistry() *Registry {
	return &Registry{
		views:     make(map[viewKey]ViewFactory),
		resolvers: make(map[reflect.Type]ResolverFactory),
	}
}
func (r *Registry) Register(t reflect.Type, name string, f ViewFactory) {
	r.mu.Lock()
	r.views[viewKey{t: t, name: name}] = f
	r.mu.Unlock()
}

// ---------- Resolvers ----------

// ResolveParams carries per-request objects needed by resolvers.
// You can extend this later if you want to pass additional infra.
type ResolveParams struct {
	Request *http.Request
	Writer  http.ResponseWriter
	// Parent is for your higher-level context if you use it.
	ParentCtx any // intentionally kept generic to avoid importing std context here
}

// ResolverFactory is a dynamic bridge for a typed resolver.
type ResolverFactory func(value any, p ResolveParams) (any, error)

// RegisterResolver registers a function that transforms TIn into TOut,
// creating any custom contexts you need using ResolveParams.
func RegisterResolver[TIn any, TOut any](r *Registry, fn func(value TIn, p ResolveParams) (TOut, error)) {
	r.mu.Lock()
	defer r.mu.Unlock()

	inType := reflect.TypeOf((*TIn)(nil)).Elem()
	r.resolvers[inType] = func(value any, p ResolveParams) (any, error) {
		v, ok := value.(TIn)
		if !ok {
			return nil, fmt.Errorf("resolver type mismatch: got %T, want %v", value, inType)
		}
		out, err := fn(v, p)
		if err != nil {
			return nil, err
		}
		return any(out), nil
	}
}

// resolveOnce tries to resolve a single step if a resolver exists.
func (r *Registry) resolveOnce(value any, p ResolveParams) (any, bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	t := reflect.TypeOf(value)
	resolver, ok := r.resolvers[t]
	if !ok {
		return value, false, nil
	}
	out, err := resolver(value, p)
	if err != nil {
		return nil, true, err
	}
	return out, true, nil
}

// findView looks up a view factory by value type and an optional view name.
func (r *Registry) findView(value any, name string) (ViewFactory, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	t := reflect.TypeOf(value)
	key := viewKey{t: t, name: name}
	if vf, ok := r.views[key]; ok {
		return vf, nil
	}
	// fall back to "default"
	key = viewKey{t: t, name: "default"}
	if vf, ok := r.views[key]; ok {
		return vf, nil
	}
	return nil, fmt.Errorf("no view registered for type %v (view=%q)", t, name)
}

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
