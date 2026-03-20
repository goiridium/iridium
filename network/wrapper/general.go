package wrapper

import (
	"net/http"

	"github.com/iridiumgo/iridium/core/logger"
)

type GeneralMux struct {
	baseMux *http.ServeMux
}

func NewGeneralMux(mux *http.ServeMux) *GeneralMux {
	return &GeneralMux{baseMux: mux}
}

func (g *GeneralMux) HandleFunc(pattern string, handler func(w http.ResponseWriter, r *http.Request)) {
	g.baseMux.HandleFunc(pattern, handler)
}

func (g *GeneralMux) Handle(pattern string, handler http.Handler) {
	logger.Debug("GeneralMux.Handle registering: %s", pattern)
	g.baseMux.Handle(pattern, handler)
}

func (g *GeneralMux) WithMiddleware(middleware ...func(http.Handler) http.Handler) IMux {
	return &MiddlewareMux{
		parent:     g,
		middleware: middleware,
	}
}
