package widget

import (
	"net/http"

	"github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/i18n"
	"github.com/iridiumgo/iridium/network/wrapper"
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
func Register(mux wrapper.IMux, w IWidgetResolvable) {
	routes := mux
	if hideable, ok := w.(hiddenForRequest); ok {
		routes = mux.WithMiddleware(refuseHidden(hideable))
	}
	if aw, ok := w.(interface{ GetActionable() *traits.Actionable }); ok {
		traits.NewActionable().PrefixedSubActionable(w.GetSlug(), aw.GetActionable()).Execute(routes)
	}
	w.RegisterRoutes(routes)
}

// hiddenForRequest is a widget that can tell whether it is hidden for a
// request. Every built-in widget can, through WidgetResolvable.
type hiddenForRequest interface {
	HiddenFor(w http.ResponseWriter, r *http.Request) bool
}

// refuseHidden answers a request to a widget that is hidden for it the way a
// failed action Can check does.
func refuseHidden(w hiddenForRequest) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			if w.HiddenFor(rw, r) {
				i18n.Error(r.Context(), rw, "errors.forbidden", http.StatusForbidden)
				return
			}
			next.ServeHTTP(rw, r)
		})
	}
}
