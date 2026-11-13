package panel

import (
	"net/http"
	"testing"

	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/network/wrapper"
)

type middlewareTestModel struct {
	ID string
}

// middlewareRecordingMux records registered route patterns while applying
// middleware to each handler, mirroring the real MiddlewareMux behaviour so
// tests can count how many times a middleware wraps a route.
type middlewareRecordingMux struct {
	patterns []string
}

func (m *middlewareRecordingMux) HandleFunc(pattern string, _ func(http.ResponseWriter, *http.Request)) {
	m.patterns = append(m.patterns, pattern)
}

func (m *middlewareRecordingMux) Handle(pattern string, _ http.Handler) {
	m.patterns = append(m.patterns, pattern)
}

func (m *middlewareRecordingMux) WithMiddleware(middleware ...func(http.Handler) http.Handler) wrapper.IMux {
	return &middlewareApplyingMux{parent: m, middleware: middleware}
}

type middlewareApplyingMux struct {
	parent     wrapper.IMux
	middleware []func(http.Handler) http.Handler
}

func (m *middlewareApplyingMux) HandleFunc(pattern string, fn func(http.ResponseWriter, *http.Request)) {
	m.Handle(pattern, http.HandlerFunc(fn))
}

func (m *middlewareApplyingMux) Handle(pattern string, handler http.Handler) {
	for i := len(m.middleware) - 1; i >= 0; i-- {
		handler = m.middleware[i](handler)
	}
	m.parent.Handle(pattern, handler)
}

func (m *middlewareApplyingMux) WithMiddleware(middleware ...func(http.Handler) http.Handler) wrapper.IMux {
	combined := make([]func(http.Handler) http.Handler, 0, len(m.middleware)+len(middleware))
	combined = append(combined, m.middleware...)
	combined = append(combined, middleware...)
	return &middlewareApplyingMux{parent: m.parent, middleware: combined}
}

// countingMiddleware increments wraps each time it wraps a handler — i.e. once
// per route it is applied to. Doubling up on a route (the FormPage regression)
// or skipping a route (the TablePage regression) both show up as a mismatch
// against the number of registered routes.
func countingMiddleware(wraps *int) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		*wraps++
		return next
	}
}

func TestFormPageMiddlewareAppliedOncePerRoute(t *testing.T) {
	wraps := 0
	mux := &middlewareRecordingMux{}

	page := NewStandaloneFormPage[middlewareTestModel]("Home", "/home", form.New[middlewareTestModel](nil)).
		Middleware(countingMiddleware(&wraps))
	page.RegisterRoutes(mux)

	if wraps != len(mux.patterns) {
		t.Fatalf("middleware wrapped %d handlers for %d routes; each route should be wrapped exactly once", wraps, len(mux.patterns))
	}
	if wraps == 0 {
		t.Fatal("expected page middleware to be applied to at least one route")
	}
}

func TestTablePageMiddlewareAppliedOncePerRoute(t *testing.T) {
	wraps := 0
	mux := &middlewareRecordingMux{}

	page := NewStandaloneTablePage[middlewareTestModel]("Home", "/home", table.New[middlewareTestModel](nil)).
		Middleware(countingMiddleware(&wraps))
	page.RegisterRoutes(mux)

	if wraps != len(mux.patterns) {
		t.Fatalf("middleware wrapped %d handlers for %d routes; each route should be wrapped exactly once", wraps, len(mux.patterns))
	}
	if wraps == 0 {
		t.Fatal("expected page middleware to be applied to at least one route")
	}
}
