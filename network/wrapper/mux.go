package wrapper

import (
	"net/http"
	"strings"

	"github.com/iridiumgo/iridium/core/logger"
)

type IMux interface {
	HandleFunc(pattern string, handler func(w http.ResponseWriter, r *http.Request))
	Handle(pattern string, handler http.Handler)
	WithMiddleware(middleware ...func(http.Handler) http.Handler) IMux
}

type PanelMux struct {
	baseMux     *http.ServeMux
	subMux      *http.ServeMux
	routePrefix string
}

func NewPanelMux(routePrefix string, base *http.ServeMux, exemptPaths []string,
	panelMiddleware []func(http.Handler) http.Handler, authMiddleware []func(http.Handler) http.Handler,
	rootMiddleware []func(handler http.Handler) http.Handler,
) *PanelMux {
	if routePrefix == "" {
		panic("Route prefix cannot be empty")
	}
	if routePrefix[0] != '/' {
		routePrefix = "/" + routePrefix
	}

	pm := &PanelMux{
		baseMux:     base,
		subMux:      http.NewServeMux(),
		routePrefix: routePrefix,
	}

	// Create panelMiddleware that checks exemptions
	conditionalMiddleware := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Check if current path is exempt from auth
			isExempt := false
			for _, exempt := range exemptPaths {
				if strings.HasPrefix(r.URL.Path, exempt) {
					isExempt = true
					break
				}
			}

			var handler http.Handler = next

			if isExempt {
				// Apply only general panelMiddleware, skip auth
				handler = wrapWithMiddleware(handler, rootMiddleware...)
			} else {
				// Apply all panelMiddleware including auth
				handler = wrapWithMiddleware(handler, panelMiddleware...)
				handler = wrapWithMiddleware(handler, authMiddleware...)
				handler = wrapWithMiddleware(handler, rootMiddleware...)
			}

			handler.ServeHTTP(w, r)
		})
	}

	pm.baseMux.Handle(routePrefix+"/{path...}",
		http.StripPrefix(routePrefix, conditionalMiddleware(pm.subMux)))

	return pm
}

func (pm *PanelMux) WithMiddleware(middleware ...func(http.Handler) http.Handler) IMux {
	return &MiddlewareMux{
		parent:     pm,
		middleware: middleware,
	}
}

func (pm *PanelMux) SubMux() *http.ServeMux {
	return pm.subMux
}

func (pm *PanelMux) Handle(path string, handler http.Handler) {
	path = validatePath(path)
	logger.Debug("Registering route: %s", pm.routePrefix+path)
	pm.subMux.Handle(path, handler)
}

func (pm *PanelMux) HandleFunc(path string, fn func(http.ResponseWriter, *http.Request)) {
	path = validatePath(path)
	logger.Debug("Registering route: %s", pm.routePrefix+path)
	pm.subMux.HandleFunc(path, fn)
}

func wrapWithMiddleware(h http.Handler, middleware ...func(http.Handler) http.Handler) http.Handler {
	for i := len(middleware) - 1; i >= 0; i-- {
		h = middleware[i](h)
	}
	return h
}

// TODO - It'd be better to wrap all route construction in a type with a string builder to always build
// correct strings rather than relying on a final cleanup. This can come in the future.
func validatePath(path string) string {
	if path == "" {
		panic("Route path cannot be empty")
	}

	if path[0] != '/' {
		path = "/" + path
	}

	// Fix multiple consecutive slashes
	for strings.Contains(path, "//") {
		path = strings.ReplaceAll(path, "//", "/")
		logger.Warn("Fixed multiple slashes in route path: %s", path)
	}

	// Remove trailing slash unless it's root
	if len(path) > 1 && path[len(path)-1] == '/' {
		path = path[:len(path)-1]
		logger.Warn("Removed trailing slash from route path: %s", path)
	}

	return path
}
