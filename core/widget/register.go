package widget

import (
	"net/http"
	"reflect"
	"sync"

	"github.com/goiridium/iridium/core/action/traits"
	"github.com/goiridium/iridium/core/callbackerr"
	"github.com/goiridium/iridium/core/logger"
	coreNet "github.com/goiridium/iridium/core/net"
	"github.com/goiridium/iridium/core/report"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/network/wrapper"
)

// Register registers a widget's routes on mux, with the actions it carries
// (a table's row actions, a form's field actions) nested under its slug. A
// hidden widget refuses every one of them (data, rows, forms, actions) with
// 403 for the requests it is hidden from; Hidden may depend on the user, so
// it is checked on every request.
//
// To show a widget on a page, list it in the page's HeaderWidgets or
// FooterWidgets, which render it and register its routes. Register is for a
// widget a page's own content renders with Component(w, r): call it from the
// page's CustomRoutes.
//
// A widget object belongs to one page. Listed on two, it renders with the
// slug registered last on both, so each page's widget loads from the other
// page's routes, with that page's checks; this is logged. Build a new widget
// (and table or form definition) for each page.
func Register(mux wrapper.IMux, w IWidgetResolvable) {
	warnOnSecondSlug(w)
	routes := mux
	if hideable, ok := w.(hiddenForRequest); ok {
		routes = mux.WithMiddleware(refuseHidden(hideable))
	}
	if aw, ok := w.(interface{ GetActionable() *traits.Actionable }); ok {
		traits.NewActionable().PrefixedSubActionable(w.GetSlug(), aw.GetActionable()).Execute(routes)
	}
	w.RegisterRoutes(routes)
	routes.HandleFunc("GET "+w.GetSlug()+refreshRoute, refresh(w))
}

// refreshRoute is the route beneath a widget's slug that renders it on its own.
// Its name leaves the plain ones to the routes a widget type registers itself.
const refreshRoute = "/iridium-widget"

// refresh renders the widget as its page does, in its place, for a browser
// that ctx.RefreshWidget asked to render it again. One the page would leave
// out is refused, and leaves the page (global_widget).
func refresh(w IWidgetResolvable) func(http.ResponseWriter, *http.Request) {
	return func(rw http.ResponseWriter, r *http.Request) {
		r = callbackerr.Request(r)
		placed, _, err := ResolveForPage(rw, r, true, []IWidgetResolvable{w}, nil)
		if err != nil {
			return // The request ended: nobody is there to answer.
		}
		if len(placed) == 0 {
			i18n.Error(r.Context(), rw, "errors.forbidden", http.StatusForbidden)
			return
		}
		rw.Header().Set("Content-Type", "text/html")
		if err := placed[0].Component().Render(r.Context(), rw); err != nil {
			logger.Debug("widget %q was cut short as it rendered: %v", w.GetSlug(), err)
		}
	}
}

// hiddenForRequest is a widget that can tell whether it is hidden for a
// request. Every built-in widget can, through WidgetResolvable.
type hiddenForRequest interface {
	HiddenFor(w http.ResponseWriter, r *http.Request) bool
}

// refuseHidden answers a request to a widget that is hidden for it the way a
// failed action Authorize check does, and one for which a callback deciding that
// (a HiddenFn) failed with the callback's error.
func refuseHidden(w hiddenForRequest) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			r = callbackerr.Request(r)
			hidden := w.HiddenFor(rw, r)
			if err := callbackerr.Err(r.Context()); err != nil {
				report.Failed(r, "widget", err)
				i18n.Error(r.Context(), rw, coreNet.ErrorTranslationKey(err), coreNet.ErrorStatus(err))
				return
			}
			if hidden {
				i18n.Error(r.Context(), rw, "errors.forbidden", http.StatusForbidden)
				return
			}
			next.ServeHTTP(rw, r)
		})
	}
}

// registeredSlugs holds the slug each widget object was registered under.
var registeredSlugs sync.Map

// warnOnSecondSlug logs a widget object registered under a second, different
// slug (see Register).
func warnOnSecondSlug(w IWidgetResolvable) {
	if value := reflect.ValueOf(w); value.Kind() != reflect.Pointer || value.IsNil() {
		return
	}
	slug := w.GetSlug()
	previous, loaded := registeredSlugs.Swap(w, slug)
	if loaded && previous != slug {
		logger.Warn("widget is registered at %s and at %s: it loads from %s on both pages. Build a new widget for each page.", previous, slug, slug)
	}
}
