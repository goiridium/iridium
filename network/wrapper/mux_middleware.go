package wrapper

import (
	"context"
	"net/http"

	"github.com/goiridium/iridium/core/tools"
)

// MiddlewareMux wraps an IMux and applies middleware to every route registered through it.
type MiddlewareMux struct {
	parent     IMux
	middleware []func(http.Handler) http.Handler
}

func (m *MiddlewareMux) WithMiddleware(middleware ...func(http.Handler) http.Handler) IMux {
	// Compose: existing middleware + new middleware
	combined := make([]func(http.Handler) http.Handler, 0, len(m.middleware)+len(middleware))
	combined = append(combined, m.middleware...)
	combined = append(combined, middleware...)
	return &MiddlewareMux{
		parent:     m.parent,
		middleware: combined,
	}
}

func (m *MiddlewareMux) Handle(path string, handler http.Handler) {
	m.parent.Handle(path, tools.ChainHandlers(handler, m.middleware...))
}

func (m *MiddlewareMux) HandleFunc(path string, fn func(http.ResponseWriter, *http.Request)) {
	m.Handle(path, http.HandlerFunc(fn))
}

func (m *MiddlewareMux) appContext() context.Context { return ContextOf(m.parent) }
