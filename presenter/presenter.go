package presenter

import (
	"context"
	"fmt"
	"reflect"

	"github.com/a-h/templ"
)

// Resolvable is any object that can produce the data to be presented.
type Resolvable interface {
	Resolve(ctx context.Context) (any, error)
}

// Optionally provide a specific view name; otherwise "default" is used.
type namedView interface {
	ViewName() string
}

// ContextFactory is used to build a request-scoped context.
type ContextFactory func(parent context.Context) context.Context

type Service struct {
	registry       *Registry
	contextFactory ContextFactory
}

type Option func(*Service)

func WithRegistry(r *Registry) Option {
	return func(s *Service) { s.registry = r }
}

func WithContextFactory(cf ContextFactory) Option {
	return func(s *Service) { s.contextFactory = cf }
}

// WithDefaults lets you register framework/app defaults during construction.
func WithDefaults(registrar func(r *Registry)) Option {
	return func(s *Service) {
		if s.registry == nil {
			s.registry = NewRegistry()
		}
		registrar(s.registry)
	}
}

func NewService(opts ...Option) *Service {
	s := &Service{
		registry:       NewRegistry(),
		contextFactory: func(parent context.Context) context.Context { return parent }, // no-op default
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// Present resolves the data from a Resolvable, selects the view by (type, name),
// and returns the templ.Component. If the named view is missing, it falls back to "default".
func (s *Service) Present(ctx context.Context, r Resolvable) (templ.Component, error) {
	if s.contextFactory != nil {
		ctx = s.contextFactory(ctx)
	}

	value, err := r.Resolve(ctx)
	if err != nil {
		return nil, err
	}

	name := "default"
	if nv, ok := r.(namedView); ok && nv.ViewName() != "" {
		name = nv.ViewName()
	}

	t := reflect.TypeOf(value)

	// Try the named view first.
	if vf, ok := s.registry.Get(t, name); ok {
		return vf(value)
	}
	// Fallback to default (if different).
	if name != "default" {
		if vf, ok := s.registry.Get(t, "default"); ok {
			return vf(value)
		}
	}

	return nil, fmt.Errorf("no view factory registered for type %v (name=%q)", t, name)
}

func (s *Service) Registry() *Registry {
	return s.registry
}
