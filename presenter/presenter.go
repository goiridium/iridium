package presenter

import (
	stdctx "context"
	"github.com/asosick/iridium/bootstrap"
	"net/http"
	"reflect"

	"github.com/a-h/templ"
)

var SVC *Service

func init() {
	reg := NewRegistry()
	bootstrap.RegisterFrameworkDefaults(reg)
	SVC = NewService(reg, nil)
}

// Resolvable is any object that can produce the data to be presented.
type Resolvable interface {
	Resolve(ctx stdctx.Context) (any, error)
}

// Optionally provide a specific view name; otherwise "default" is used.
type namedView interface {
	ViewName() string
}

// ContextFactory is used to build a request-scoped context.
type ContextFactory func(parent stdctx.Context) stdctx.Context

type Service struct {
	registry       *Registry
	contextFactory ContextFactory
}

func NewService(reg *Registry, cf ContextFactory) *Service {
	return &Service{
		registry:       reg,
		contextFactory: cf,
	}
}

// PresentHTTP resolves value through any registered resolvers (which can build and
// inject your custom contexts using req/writer), then renders it using the matching view.
func (s *Service) PresentHTTP(req *http.Request, w http.ResponseWriter, value any) (templ.Component, error) {
	// Bubble through resolvers until none is found.
	params := ResolveParams{
		Request: req,
		Writer:  w,
		ParentCtx: func() any {
			if s.contextFactory == nil {
				return req.Context()
			}
			return s.contextFactory(req.Context())
		}(),
	}

	cur := value
	for {
		next, ok, err := s.registry.resolveOnce(cur, params)
		if err != nil {
			return nil, err
		}
		if !ok {
			break
		}
		cur = next
		// Guard against accidental infinite loops: if the type didn't change, stop.
		if reflect.TypeOf(cur) == reflect.TypeOf(value) {
			break
		}
		value = cur
	}

	// Determine view name if provided.
	viewName := "default"
	if nv, ok := cur.(namedView); ok {
		viewName = nv.ViewName()
	}

	vf, err := s.registry.findView(cur, viewName)
	if err != nil {
		return nil, err
	}
	return vf(cur)
}
