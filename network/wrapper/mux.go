package wrapper

import (
	"fmt"
	"net/http"
)

type PanelMux struct {
	baseMux     *http.ServeMux
	subMux      *http.ServeMux
	routePrefix string
}

func NewPanelMux(routePrefix string, base *http.ServeMux, middleware ...func(http.Handler) http.Handler) *PanelMux {
	if routePrefix == "" {
		routePrefix = "/admin"
	}
	if routePrefix[0] != '/' {
		routePrefix = "/" + routePrefix
	}

	pm := &PanelMux{
		baseMux:     base,
		subMux:      http.NewServeMux(),
		routePrefix: routePrefix,
	}

	// Wrap the sub-mux with all middleware
	wrapped := wrapWithMiddleware(pm.subMux, middleware...)

	// Mount under both exact path and subtree, stripping the prefix
	pm.baseMux.Handle(routePrefix, http.StripPrefix(routePrefix, wrapped))
	pm.baseMux.Handle(routePrefix+"/", http.StripPrefix(routePrefix, wrapped))

	return pm
}

// SubMux exposes the sub-mux that callers can register routes on.
// Every handler registered here will be reachable under the prefixed path
// and automatically run through the middleware chain.
func (pm *PanelMux) SubMux() *http.ServeMux {
	return pm.subMux
}

// Convenience: register handler directly against the sub-mux
func (pm *PanelMux) Register(path string, handler http.Handler) {
	fmt.Println("Registering route: " + pm.routePrefix + path)
	pm.subMux.Handle(path, handler)
}

func (pm *PanelMux) HandleFunc(path string, fn func(http.ResponseWriter, *http.Request)) {
	fmt.Println("Registering route: " + pm.routePrefix + path)
	pm.subMux.HandleFunc(path, fn)
}

func wrapWithMiddleware(h http.Handler, middleware ...func(http.Handler) http.Handler) http.Handler {
	// Apply in reverse so the first middleware passed is the outermost
	for i := len(middleware) - 1; i >= 0; i-- {
		h = middleware[i](h)
	}
	return h
}
