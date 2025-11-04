package wrapper

import (
	"net/http"

	"github.com/iridiumgo/iridium/core/logger"
)

type IMux interface {
	HandleFunc(pattern string, handler func(w http.ResponseWriter, r *http.Request))
	Handle(pattern string, handler http.Handler)
}

type PanelMux struct {
	baseMux     *http.ServeMux
	subMux      *http.ServeMux
	routePrefix string
}

func NewPanelMux(routePrefix string, base *http.ServeMux, middleware ...func(http.Handler) http.Handler) *PanelMux {
	if routePrefix == "" {
		panic("FormRoute prefix cannot be empty")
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

	pm.baseMux.Handle(routePrefix+"/{path...}", http.StripPrefix(routePrefix, wrapped))
	return pm
}

func NewPanelMuxSingleRoute(routePrefix string, base *http.ServeMux, middleware ...func(http.Handler) http.Handler) *PanelMux {
	if routePrefix == "" {
		panic("FormRoute prefix cannot be empty")
	}
	if routePrefix[0] != '/' {
		routePrefix = "/" + routePrefix
	}

	pm := &PanelMux{
		baseMux:     base,
		subMux:      http.NewServeMux(),
		routePrefix: routePrefix,
	}

	return pm
}

func (pm *PanelMux) SubMux() *http.ServeMux {
	return pm.subMux
}

func (pm *PanelMux) Handle(path string, handler http.Handler) {
	logger.Debug("Registering route: %s", pm.routePrefix+path)
	pm.subMux.Handle(path, handler)
}

func (pm *PanelMux) HandleFunc(path string, fn func(http.ResponseWriter, *http.Request)) {
	logger.Debug("Registering route: %s", pm.routePrefix+path)
	pm.subMux.HandleFunc(path, fn)
}

func wrapWithMiddleware(h http.Handler, middleware ...func(http.Handler) http.Handler) http.Handler {
	for i := len(middleware) - 1; i >= 0; i-- {
		h = middleware[i](h)
	}
	return h
}
