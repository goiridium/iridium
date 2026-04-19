package wrapper

import "net/http"

// PrefixMux wraps an IMux and prepends a prefix to every route registered through it.
type PrefixMux struct {
	parent IMux
	prefix string
}

func NewPrefixMux(parent IMux, prefix string) IMux {
	return &PrefixMux{parent: parent, prefix: prefix}
}

func (p *PrefixMux) HandleFunc(pattern string, handler func(http.ResponseWriter, *http.Request)) {
	p.parent.HandleFunc(p.prefix+pattern, handler)
}

func (p *PrefixMux) Handle(pattern string, handler http.Handler) {
	p.parent.Handle(p.prefix+pattern, handler)
}

func (p *PrefixMux) WithMiddleware(middleware ...func(http.Handler) http.Handler) IMux {
	return &PrefixMux{
		parent: p.parent.WithMiddleware(middleware...),
		prefix: p.prefix,
	}
}
