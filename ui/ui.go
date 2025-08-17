package ui

import (
	"context"
	"errors"
	"fmt"
	"github.com/a-h/templ"
	"net/http"
	"reflect"
	"sync"
	"sync/atomic"
)

type Ctx struct {
	Std    context.Context
	Req    *http.Request
	Writer http.ResponseWriter
	// add what you need: DB, user, permissions, telemetry, etc.
}

// ----- View factories -----

type ViewFactory[T any] func(ctx *Ctx, v T) (templ.Component, error)

// compiledFactory is the erased form called in the hot path.
type compiledFactory func(ctx *Ctx, v any) (templ.Component, error)

type viewKey struct {
	t    reflect.Type
	name string
}

// ----- Resolvers (optional, one hop) -----

// Resolver turns an input TIn into a TOut (e.g., build a view model from raw data).
type Resolver[TIn any, TOut any] func(ctx *Ctx, in TIn) (TOut, error)

type resolverFn func(ctx *Ctx, v any) (any, error)

type resolverKey struct {
	in  reflect.Type
	out reflect.Type
}

// ----- Registry with RCU snapshot -----

type snapshot struct {
	views     map[viewKey]compiledFactory
	resolvers map[resolverKey]resolverFn
}

type Registry struct {
	mu   sync.Mutex
	snap atomic.Pointer[snapshot]
}

func NewRegistry() *Registry {
	r := &Registry{}
	r.snap.Store(&snapshot{
		views:     make(map[viewKey]compiledFactory),
		resolvers: make(map[resolverKey]resolverFn),
	})
	return r
}

func typeOf[T any]() reflect.Type { var z *T; return reflect.TypeOf(z).Elem() }

func (r *Registry) RegisterView[T any](name string, vf ViewFactory[T]) {
	t := typeOf[T]()
	wrapped := func(ctx *Ctx, v any) (templ.Component, error) {
		c, ok := v.(T)
		if !ok {
			return nil, fmt.Errorf("view type mismatch: got %T, want %v", v, t)
		}
		return vf(ctx, c)
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	old := r.snap.Load()
	cp := &snapshot{
		views:     make(map[viewKey]compiledFactory, len(old.views)+1),
		resolvers: make(map[resolverKey]resolverFn, len(old.resolvers)),
	}
	for k, f := range old.views {
		cp.views[k] = f
	}
	for k, f := range old.resolvers {
		cp.resolvers[k] = f
	}
	cp.views[viewKey{t: t, name: name}] = wrapped
	r.snap.Store(cp)
}

func (r *Registry) RegisterResolver[TIn any, TOut any](res Resolver[TIn, TOut]) {
	in := typeOf[TIn]()
	out := typeOf[TOut]()
	wrapped := func(ctx *Ctx, v any) (any, error) {
		x, ok := v.(TIn)
		if !ok {
			return nil, fmt.Errorf("resolver type mismatch: got %T, want %v", v, in)
		}
		return res(ctx, x)
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	old := r.snap.Load()
	cp := &snapshot{
		views:     make(map[viewKey]compiledFactory, len(old.views)),
		resolvers: make(map[resolverKey]resolverFn, len(old.resolvers)+1),
	}
	for k, f := range old.views {
		cp.views[k] = f
	}
	for k, f := range old.resolvers {
		cp.resolvers[k] = f
	}
	cp.resolvers[resolverKey{in: in, out: out}] = wrapped
	r.snap.Store(cp)
}

// ----- Service: render with fallback and optional resolve -----

type Service struct {
	registry *Registry
	// optional global decorators (e.g., metrics, tracing). Apply in NewService.
	decorators []Decorator
}

func NewService(r *Registry, decorators ...Decorator) *Service {
	return &Service{registry: r, decorators: decorators}
}

// Try resolve from T to TOut if a resolver exists; otherwise pass through.
func (s *Service) resolveTo[TOut any](ctx *Ctx, v any) (TOut, bool, error) {
	var zero TOut
	snap := s.registry.snap.Load()
	in := reflect.TypeOf(v)
	out := typeOf[TOut]()
	if f, ok := snap.resolvers[resolverKey{in: in, out: out}]; ok {
		nv, err := f(ctx, v)
		if err != nil {
			return zero, true, err
		}
		x, ok := nv.(TOut)
		if !ok {
			return zero, true, fmt.Errorf("resolver produced unexpected type: %T", nv)
		}
		return x, true, nil
	}
	// If the input is already TOut, allow direct pass-through
	if x, ok := v.(TOut); ok {
		return x, true, nil
	}
	return zero, false, nil
}

var ErrViewNotFound = errors.New("view not found")

func (s *Service) Present[T any](ctx *Ctx, name string, v T) (templ.Component, error) {
	snap := s.registry.snap.Load()

	// 1) Exact match for T + name, then default "".
	t := typeOf[T]()
	if f, ok := snap.views[viewKey{t: t, name: name}]; ok {
		return s.applyDecorators(name, t, f)(ctx, v)
	}
	if f, ok := snap.views[viewKey{t: t, name: ""}]; ok {
		return s.applyDecorators("", t, f)(ctx, v)
	}

	// 2) Try resolvers to known target types that have a view.
	// We only attempt one-hop resolve to keep it fast.
	for k, f := range snap.views {
		if k.name != name && k.name != "" {
			continue
		}
		if res, ok := snap.resolvers[resolverKey{in: typeOf[T](), out: k.t}]; ok {
			outV, err := res(ctx, v)
			if err != nil {
				return nil, err
			}
			return s.applyDecorators(k.name, k.t, f)(ctx, outV)
		}
	}
	// 3) Fallback: try any default resolver path
	for k, f := range snap.views {
		if k.name != "" {
			continue
		}
		if res, ok := snap.resolvers[resolverKey{in: typeOf[T](), out: k.t}]; ok {
			outV, err := res(ctx, v)
			if err != nil {
				return nil, err
			}
			return s.applyDecorators(k.name, k.t, f)(ctx, outV)
		}
	}

	return nil, fmt.Errorf("%w: type=%v name=%q", ErrViewNotFound, t, name)
}

// PresentAny is useful when the concrete type isn’t known at compile time.
func (s *Service) PresentAny(ctx *Ctx, name string, v any) (templ.Component, error) {
	vt := reflect.TypeOf(v)
	snap := s.registry.snap.Load()
	if f, ok := snap.views[viewKey{t: vt, name: name}]; ok {
		return s.applyDecorators(name, vt, f)(ctx, v)
	}
	if f, ok := snap.views[viewKey{t: vt, name: ""}]; ok {
		return s.applyDecorators("", vt, f)(ctx, v)
	}
	// try resolvers to any matching view type
	for k, f := range snap.views {
		if k.name != name && k.name != "" {
			continue
		}
		if res, ok := snap.resolvers[resolverKey{in: vt, out: k.t}]; ok {
			outV, err := res(ctx, v)
			if err != nil {
				return nil, err
			}
			return s.applyDecorators(k.name, k.t, f)(ctx, outV)
		}
	}
	return nil, fmt.Errorf("%w: type=%v name=%q", ErrViewNotFound, vt, name)
}

// ----- Decorators (caching/metrics/etc.) -----

type Decorator func(name string, t reflect.Type, f compiledFactory) compiledFactory

func (s *Service) applyDecorators(name string, t reflect.Type, f compiledFactory) compiledFactory {
	w := f
	for i := len(s.decorators) - 1; i >= 0; i-- {
		w = s.decorators[i](name, t, w)
	}
	return w
}
