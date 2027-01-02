package page

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/callbackerr"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/logger"
	coreNet "github.com/goiridium/iridium/core/net"
	"github.com/goiridium/iridium/core/report"
	"github.com/goiridium/iridium/core/routes"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/network/wrapper"
)

type IPage interface {
	Slug(string)
	GetRoutePattern() string
	GetComponent(w http.ResponseWriter, r *http.Request) (templ.Component, error)
	RegisterRoutes(mux wrapper.IMux)
	GetMiddleware() []func(http.Handler) http.Handler
	GetSkipPanel() bool
	GetSkipAuth() bool
	GetCustomRoutes() func(mux wrapper.IMux)
}

type BasePage struct {
	NameStr           string
	RoutePatternStr   string
	SlugStr           string
	MiddlewareArr     []func(http.Handler) http.Handler
	AuthMiddlewareArr []func(http.Handler) http.Handler
	SkipPanelBool     bool
	SkipAuthBool      bool
	CustomRoutesFn    func(mux wrapper.IMux)
	// WidgetSlugs holds the slugs of the page's widgets by the names they were
	// given, for ctx.RefreshWidget.
	WidgetSlugs map[string]string
}

func NewBasePage(name string, slug string) BasePage {
	slug = routes.Slugify(slug)
	return BasePage{
		NameStr:         name,
		RoutePatternStr: slug,
		SlugStr:         slug,
		SkipPanelBool:   false,
		SkipAuthBool:    false,
	}
}

func (p *BasePage) RegisterRoutes(
	mux wrapper.IMux,
	getComponent func(w http.ResponseWriter, r *http.Request) (templ.Component, error),
) {

	register := func(h http.HandlerFunc) {
		// The same middleware, in the same order, as the routes beneath the
		// page (GetPageMux): first listed runs first, access checks last.
		finalHandler := tools.ChainHandlers(h, p.pageMiddleware()...)

		logger.Debug("Registering page %s", p.SlugStr)
		pattern := p.SlugStr
		if pattern == "/" {
			// net/http treats "/" as a catch-all; a root page must not answer
			// every unknown URL beneath the panel.
			pattern = "/{$}"
		}
		mux.HandleFunc(pattern, finalHandler.ServeHTTP)
	}
	register(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r = callbackerr.Request(r)
		if navigatesContent(r) {
			if IsStandalone(r.Context()) && !fromSamePage(r) {
				// A standalone page has no panel chrome to keep: arriving
				// from another page, it loads as a document of its own.
				w.Header().Set("HX-Redirect", requestedURI(r))
				w.WriteHeader(http.StatusOK)
				return
			}
			r = r.WithContext(context.WithValue(r.Context(), ctxkeys.ContentNavigation, true))
		}
		comp, err := getComponent(w, r)
		if failed := callbackerr.Err(r.Context()); failed != nil {
			failPageCallback(w, r, p.SlugStr, failed)
			return
		}
		if err != nil {
			reportPage(r, fmt.Sprintf("page %q's component resolution", p.SlugStr), err)
			i18n.Error(r.Context(), w, coreNet.ErrorTranslationKey(err), coreNet.ErrorStatus(err))
			return
		}
		w.Header().Set("Content-Type", "text/html")
		// The page renders into a buffer, so a callback that fails while it
		// renders (a form field's LabelFn, say) sends none of it.
		err = callbackerr.Render(r.Context(), w, comp)
		if failed := callbackerr.Err(r.Context()); failed != nil {
			failPageCallback(w, r, p.SlugStr, failed)
			return
		}
		if err != nil {
			if !cutShort(r, fmt.Sprintf("page %q's render", p.SlugStr), err) {
				report.Errorf(r, "page %q component render failed: %w", p.SlugStr, err)
			}
			i18n.Error(r.Context(), w, "errors.page_view", http.StatusInternalServerError)
			return
		}
	}))

	if p.CustomRoutesFn != nil {
		customMux := p.GetPageMux(mux)
		// Trim so a page at the panel root ("/") does not compose "//route".
		if slug := strings.TrimSuffix(p.SlugStr, "/"); slug != "" {
			customMux = wrapper.NewPrefixMux(customMux, slug)
		}
		p.CustomRoutesFn(customMux)
	}
}

// failPageCallback answers a page request that a builder callback failed
// (callbackerr) with the error, as a 500 unless the error declares another
// status. The headers the request set for the page it gives up go, as
// Recovery drops them.
func failPageCallback(w http.ResponseWriter, r *http.Request, slug string, err error) {
	reportPage(r, fmt.Sprintf("page %q", slug), err)
	coreNet.DropHandlerHeaders(w.Header())
	i18n.Error(r.Context(), w, coreNet.ErrorTranslationKey(err), coreNet.ErrorStatus(err))
}

// reportPage reports err, which fails a page request, unless the request was
// cut short.
func reportPage(r *http.Request, what string, err error) {
	if !cutShort(r, what, err) {
		report.Failed(r, what, err)
	}
}

// cutShort reports whether what failed with err only because the page's
// browser is gone (it went to another page before this one was ready), which
// is logged for debugging and is no failure to report.
func cutShort(r *http.Request, what string, err error) bool {
	if !report.Cancelled(r) {
		return false
	}
	logger.Debug("%s was cut short, as its request was cancelled: %v", what, err)
	return true
}

// SkipPanel, with SkipAuth, serves this page without the panel's
// PanelMiddleware too. On its own it has no effect: the auth middleware runs
// inside the panel middleware, so a page behind authentication gets both.
func (p *BasePage) SkipPanel(on ...bool) *BasePage { p.SkipPanelBool = len(on) == 0 || on[0]; return p }

// SkipAuth serves this page without the panel's AuthMiddleware (for example a
// login page). The panel's PanelMiddleware still applies unless SkipPanel is
// also set. The page's sub-pages and nested pages are behind authentication
// unless they skip it too, and the sidebar and the tabs around this page leave
// out for a guest what is behind it.
func (p *BasePage) SkipAuth(on ...bool) *BasePage { p.SkipAuthBool = len(on) == 0 || on[0]; return p }

func (p *BasePage) GetSkipPanel() bool                      { return p.SkipPanelBool }
func (p *BasePage) GetSkipAuth() bool                       { return p.SkipAuthBool }
func (p *BasePage) GetCustomRoutes() func(mux wrapper.IMux) { return p.CustomRoutesFn }

// AuthMiddleware adds authentication middleware to this page. It isn't meant
// to be used by applications: use the page's Authorize instead.
// It is kept apart from the general middleware so that setting Middleware can
// never drop an access check. Each call adds to the checks already installed,
// so a request must pass all of them.
func (p *BasePage) AuthMiddleware(middleware ...func(next http.Handler) http.Handler) *BasePage {
	p.AuthMiddlewareArr = append(p.AuthMiddlewareArr, middleware...)
	return p
}

func (p *BasePage) GetMiddleware() []func(http.Handler) http.Handler {
	return p.MiddlewareArr
}

func (p *BasePage) SetSlug(value string) {
	p.RoutePatternStr = routes.Slugify(value)
	p.SlugStr = p.RoutePatternStr
}

// GetRoutePattern returns this page's route relative to its owning resource or
// parent page. It remains stable when the page is nested.
func (p *BasePage) GetRoutePattern() string { return p.RoutePatternStr }

// CompileRoute applies a parent route to this page without changing its local
// route pattern. Recompiling is safe and prevents repeated nesting from
// duplicating prefixes.
func (p *BasePage) CompileRoute(parent string) string {
	p.SlugStr = routes.Join(parent, p.RoutePatternStr)
	return p.SlugStr
}

// GetPageMux returns mux wrapped in this page's middleware, for the routes
// registered beneath the page. The page's own route uses the same list.
func (p *BasePage) GetPageMux(mux wrapper.IMux) wrapper.IMux {
	return mux.WithMiddleware(p.pageMiddleware()...)
}

// pageMiddleware is the page's middleware in the order it runs: the general
// middleware first, then the access checks, each first listed first.
func (p *BasePage) pageMiddleware() []func(http.Handler) http.Handler {
	middleware := make([]func(http.Handler) http.Handler, 0, 1+len(p.AuthMiddlewareArr)+len(p.MiddlewareArr))
	middleware = append(middleware, p.withWidgetSlugs)
	middleware = append(middleware, p.MiddlewareArr...)
	return append(middleware, p.AuthMiddlewareArr...)
}

// withWidgetSlugs tells a request which widgets its page has: this page's, or
// none, also beneath a page that has some.
func (p *BasePage) withWidgetSlugs(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxkeys.PageWidgets, p.WidgetSlugs)))
	})
}
