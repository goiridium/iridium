package wrapper

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/goiridium/iridium/network/routes"
)

type GeneralMux struct {
	baseMux  *http.ServeMux
	prefix   string
	observer func(string)
	ctx      context.Context
}

func NewGeneralMux(mux *http.ServeMux) *GeneralMux {
	return &GeneralMux{baseMux: mux}
}

func (g *GeneralMux) HandleFunc(pattern string, handler func(w http.ResponseWriter, r *http.Request)) {
	g.Handle(pattern, http.HandlerFunc(handler))
}

func (g *GeneralMux) Handle(pattern string, handler http.Handler) {
	checkPattern(pattern)
	g.baseMux.Handle(pattern, readSegments(pattern, nameRow(pattern, handler)))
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

// InContext gives the mux the context of the app that serves its routes. See
// ContextOf.
func (g *GeneralMux) InContext(ctx context.Context) *GeneralMux {
	g.ctx = ctx
	return g
}

func (g *GeneralMux) appContext() context.Context {
	if g.ctx == nil {
		return context.Background()
	}
	return g.ctx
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
			panic(fmt.Sprintf("the route %q names {%s} twice. A page beneath another record's page needs a name of its own for "+
				"its record: RecordParam(\"order\") on a record page, or {order} in the page's slug", pattern, name))
		}
		seen[name] = true
	}
}

// readSegments gives a handler its route's values as routes.Segment got them. A
// catch-all's value is several segments, and stays as it is.
func readSegments(pattern string, handler http.Handler) http.Handler {
	var names []string
	for _, match := range routeValueRe.FindAllStringSubmatch(pattern, -1) {
		if !strings.HasSuffix(match[0], "...}") {
			names = append(names, match[1])
		}
	}
	if len(names) == 0 {
		return handler
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for _, name := range names {
			r.SetPathValue(name, routes.SegmentValue(r.PathValue(name)))
		}
		handler.ServeHTTP(w, r)
	})
}

// nameRow lets what runs on a table's row routes read the row and the column
// as "id" and "column", unless the page showing the table has a value of that
// name in its own route.
func nameRow(pattern string, handler http.Handler) http.Handler {
	var names [][2]string
	for _, name := range [][2]string{{"id", routes.TableRowParam}, {"column", routes.TableColumnParam}} {
		if strings.Contains(pattern, "{"+name[1]+"}") && !strings.Contains(pattern, "{"+name[0]+"}") {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		return handler
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for _, name := range names {
			r.SetPathValue(name[0], r.PathValue(name[1]))
		}
		handler.ServeHTTP(w, r)
	})
}
