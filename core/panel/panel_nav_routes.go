package panel

import (
	"net/http"

	"github.com/iridiumgo/iridium/network/routes"
)

// registerNavRoutes exposes a fragment endpoint that re-renders the sidebar
// from the panel's current state. Clients can trigger it via an SSE message
// ("iridium-nav-refresh"), an HX-Trigger header, or the
// Alpine.store('nav').refreshSidebar() helper, so navigation content can be
// swapped in place without a full page reload.
func (a *Panel) registerNavRoutes() {
	mux := a.generateStack().Auth
	mux.HandleFunc("GET "+routes.NavRoute, a.navFragment)
}

func (a *Panel) navFragment(w http.ResponseWriter, r *http.Request) {
	concrete := a.Resolve(w, r)
	_ = concrete.CreateNavBar().Component().Render(r.Context(), w)
}
