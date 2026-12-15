package panel

import (
	"net/http"

	"github.com/goiridium/iridium/core/callbackerr"
	coreNet "github.com/goiridium/iridium/core/net"
	"github.com/goiridium/iridium/core/report"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/network/routes"
)

// registerNavRoutes exposes a fragment endpoint that re-renders the sidebar
// from the panel's current state. Clients can trigger it via an SSE message
// ("iridium-nav-refresh"), an HX-Trigger header, or the
// Alpine.store('nav').refreshSidebar() helper, so navigation content can be
// swapped in place without a full page reload. Links built from route values
// are filled from the signed copy of the shown page's values the refresh
// sends (see NavRouteToken).
func (a *Panel) registerNavRoutes() {
	mux := a.generateStack().Auth
	mux.HandleFunc("GET "+routes.NavRoute, a.navFragment)
}

func (a *Panel) navFragment(w http.ResponseWriter, r *http.Request) {
	r = callbackerr.Request(a.withNavRoute(r))
	concrete := a.Resolve(w, r)
	// The sidebar renders into a buffer: a builder callback that failed
	// resolving it or as it renders (a page's NavLabelFn) fails the request,
	// and none of it is sent.
	err := callbackerr.Render(r.Context(), w, concrete.GetNavBar().Component())
	if failed := callbackerr.Err(r.Context()); failed != nil {
		report.Failed(r, "navigation refresh", failed)
		coreNet.DropHandlerHeaders(w.Header())
		i18n.Error(r.Context(), w, coreNet.ErrorTranslationKey(failed), coreNet.ErrorStatus(failed))
		return
	}
	if err != nil {
		report.Errorf(r, "navigation refresh render failed: %w", err)
		i18n.Error(r.Context(), w, "errors.internal", http.StatusInternalServerError)
	}
}
