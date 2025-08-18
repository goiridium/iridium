package routes

import (
	"net/http"
	"sync"
)

type Route struct {
	Method  string       // "GET", "POST", etc.
	Pattern string       // relative to the resource, e.g. "/", "/{id}", "/table/rows"
	Handler http.Handler // http.Handler or wrapper.HandlerFunc
}

type ResourceInterface interface {
	GetName() string
	GetSlug() string
	GetIcon() string
	Routes() []Route // describe; don't mount
}

type Registry struct {
	mu        sync.RWMutex
	factories map[string]func() ResourceInterface
}

func NewRegistry() *Registry {
	return &Registry{factories: map[string]func() ResourceInterface{}}
}

func (r *Registry) Register(slug string, factory func() ResourceInterface) {
	r.mu.Lock()
	defer r.mu.Unlock()
	// Optional: validate slug uniqueness here
	r.factories[slug] = factory
}

func (r *Registry) All() []ResourceInterface {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []ResourceInterface
	for _, f := range r.factories {
		out = append(out, f())
	}
	return out
}

var Global = NewRegistry()
