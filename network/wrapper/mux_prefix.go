package wrapper

import (
	"context"
	"net/http"
	"strings"
)

// PrefixMux wraps an IMux and prepends a prefix to every route registered through it.
type PrefixMux struct {
	parent IMux
	prefix string
}

func NewPrefixMux(parent IMux, prefix string) IMux {
	return &PrefixMux{parent: parent, prefix: prefix}
}

func (p *PrefixMux) HandleFunc(pattern string, handler func(http.ResponseWriter, *http.Request)) {
	p.parent.HandleFunc(p.prefixed(pattern), handler)
}

func (p *PrefixMux) Handle(pattern string, handler http.Handler) {
	p.parent.Handle(p.prefixed(pattern), handler)
}

// prefixed puts the prefix in front of the pattern's path, after the method
// of a method-qualified pattern ("POST /sync" becomes "POST <prefix>/sync").
func (p *PrefixMux) prefixed(pattern string) string {
	if i := strings.IndexAny(pattern, " \t"); i > 0 && !strings.Contains(pattern[:i], "/") {
		return pattern[:i] + " " + p.prefix + strings.TrimLeft(pattern[i:], " \t")
	}
	return p.prefix + pattern
}

func (p *PrefixMux) WithMiddleware(middleware ...func(http.Handler) http.Handler) IMux {
	return &PrefixMux{
		parent: p.parent.WithMiddleware(middleware...),
		prefix: p.prefix,
	}
}

func (p *PrefixMux) appContext() context.Context { return ContextOf(p.parent) }
