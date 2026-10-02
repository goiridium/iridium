package wrapper

import (
	"net/http"

	"github.com/iridiumgo/iridium/core/logger"
)

type GeneralMux struct {
	baseMux  *http.ServeMux
	prefix   string
	observer func(string)
}

func NewGeneralMux(mux *http.ServeMux) *GeneralMux {
	return &GeneralMux{baseMux: mux}
}

func (g *GeneralMux) HandleFunc(pattern string, handler func(w http.ResponseWriter, r *http.Request)) {
	g.Handle(pattern, http.HandlerFunc(handler))
}

func (g *GeneralMux) Handle(pattern string, handler http.Handler) {
	logger.Debug("GeneralMux.Handle registering: %s", pattern)
	g.baseMux.Handle(pattern, handler)
	if g.observer != nil {
		g.observer((&PrefixMux{prefix: g.prefix}).prefixed(pattern))
	}
}

func (g *GeneralMux) WithMiddleware(middleware ...func(http.Handler) http.Handler) IMux {
	return &MiddlewareMux{
		parent:     g,
		middleware: middleware,
	}
}

// ObserveRoutes reports successfully registered patterns with the mounted path.
// Install it before registering handlers; conflicting patterns still panic in ServeMux.
func (g *GeneralMux) ObserveRoutes(prefix string, observer func(string)) *GeneralMux {
	g.prefix = prefix
	g.observer = observer
	return g
}
