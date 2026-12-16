package wrapper

import (
	"fmt"
	"net/http"
	"regexp"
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
	checkPattern(pattern)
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

// routeValueRe matches a pattern's route values, {id} and {path...}. The
// {$} that ends a pattern is not one.
var routeValueRe = regexp.MustCompile(`\{([^{}.$]+)(?:\.\.\.)?\}`)

// checkPattern panics, saying what to change, for a pattern ServeMux refuses
// with a message that names neither the page nor the cause.
func checkPattern(pattern string) {
	if pattern == "" {
		panic(`a page has an empty slug: the page at its panel's root has the slug "/"`)
	}
	seen := map[string]bool{}
	for _, match := range routeValueRe.FindAllStringSubmatch(pattern, -1) {
		name := match[1]
		if seen[name] {
			panic(fmt.Sprintf("the route %q names {%s} twice. A table's routes name its row {id}, so a page showing one needs another name for "+
				"its own record: RecordParam(\"order\") on a record page, or {order} in the page's slug", pattern, name))
		}
		seen[name] = true
	}
}
