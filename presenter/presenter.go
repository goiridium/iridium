package presenter

import (
	stdctx "context"
	"net/http"
	"reflect"

	"github.com/a-h/templ"
)

var SVC *Service
var Reg *Registry

func init() {
	reg := NewRegistry()
	RegisterFrameworkDefaults(reg)

	SVC = NewService(reg, nil)
	RegisterDefaultDecorators(SVC) // apply decorators automatically
	Reg = reg
}

// Resolvable is any object that can produce the data to be presented.
type Resolvable interface {
	Resolve(w http.ResponseWriter, r *http.Request) (any, error)
}

// Optionally provide a specific view name; otherwise "default" is used.
type namedView interface {
	ViewName() string
}

// ContextFactory is used to build a request-scoped context.
type ContextFactory func(parent stdctx.Context, rq any) stdctx.Context

// Decorator can wrap/augment a component before rendering.
type Decorator func(child templ.Component) templ.Component

type Service struct {
	reg        *Registry
	ctxFactory ContextFactory
	decorators []Decorator
}

// NewService constructs the presenter Service.
func NewService(reg *Registry, cf ContextFactory) *Service {
	return &Service{
		reg:        reg,
		ctxFactory: cf,
	}
}

// Allow users to add decorators in code (append order = application order).
func (s *Service) UseDecorators(ds ...Decorator) {
	s.decorators = append(s.decorators, ds...)
}

// Give users access to the underlying registry for advanced customization.
func (s *Service) Registry() *Registry {
	return s.reg
}

// Find and render the appropriate view for a value.
// If value implements Resolvable, resolve it first; then pick the view based on type and optional name.
func (s *Service) present(w http.ResponseWriter, rq *http.Request, value any) (templ.Component, error) {
	// Resolve via interface or registry adapter (if registered).

	if r, ok := value.(Resolvable); ok {
		resolved, err := r.Resolve(w, rq)
		if err != nil {
			return nil, err
		}
		value = resolved
	} else {
		// Try registry-based resolver for this type.
		if rf, ok := s.reg.resolvers[reflect.TypeOf(value)]; ok {
			r, err := rf(w, rq, value)
			if err != nil {
				return nil, err
			}
			resolved, err := r.Resolve(w, rq)
			if err != nil {
				return nil, err
			}
			value = resolved
		}
		// No panic here: value may already be a concrete view model.
	}

	// Determine view key.
	t := reflect.TypeOf(value)
	name := DefaultViewName
	if nv, ok := value.(namedView); ok {
		if vname := nv.ViewName(); vname != "" {
			name = vname
		}
	}

	// Lookup the view factory.
	vf, ok := s.reg.views[viewKey{t: t, name: name}]
	if !ok {
		return nil, ErrViewNotFound{Type: t, Name: name}
	}

	// Build the component.
	comp, err := vf(value)
	if err != nil {
		return nil, err
	}

	// Apply decorators (LIFO to make first-registered be outermost).
	for i := len(s.decorators) - 1; i >= 0; i-- {
		comp = s.decorators[i](comp)
	}
	return comp, nil
}

// Example error to help users debug missing views.
type ErrViewNotFound struct {
	Type reflect.Type
	Name string
}

func (e ErrViewNotFound) Error() string {
	return "no view registered for type " + e.Type.String() + " with name " + e.Name
}

// PresentHTTP writes the rendered component to the response.
// Go
func (s *Service) PresentHTTP(rq *http.Request, w http.ResponseWriter, value any) (templ.Component, error) {
	// Build a base context; allow injection via ContextFactory if provided.
	ctx := rq.Context()
	if s.ctxFactory != nil {
		ctx = s.ctxFactory(ctx, rq)
	}

	v := value

	// Prefer using the registry on the service, not a global.
	// If your Service struct uses a different field name, adjust accordingly.
	reg := s.reg

	// Try to find a resolver for the exact type, then pointer/value fallbacks.
	var rf ResolverFactory
	if reg != nil && reg.resolvers != nil {
		t := reflect.TypeOf(v)

		// Exact type
		if rfx, ok := reg.resolvers[t]; ok {
			rf = rfx
		} else {
			// Try pointer/value alternatives to reduce brittleness
			if t.Kind() == reflect.Ptr {
				if rfx, ok := reg.resolvers[t.Elem()]; ok {
					rf = rfx
				}
			} else {
				if rfx, ok := reg.resolvers[reflect.PointerTo(t)]; ok {
					rf = rfx
				}
			}
		}
	}

	// If we found a resolver, use it to produce the final value
	if rf != nil {
		resolvable, err := rf(w, rq, v)
		if err != nil {
			return nil, err
		}
		out, err := resolvable.Resolve(w, rq)
		if err != nil {
			return nil, err
		}
		v = out
	}

	// Now render the resolved value
	comp, err := s.present(w, rq, v)
	if err != nil {
		return nil, err
	}
	return comp, nil
}

// Go
type ResolvableFunc func(w http.ResponseWriter, r *http.Request) (any, error)

func (f ResolvableFunc) Resolve(w http.ResponseWriter, r *http.Request) (any, error) { return f(w, r) }
