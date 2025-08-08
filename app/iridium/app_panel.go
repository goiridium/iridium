package iridium

import (
	"github.com/asosick/iridium/app"
	"github.com/asosick/iridium/core/panel"
	"github.com/asosick/iridium/network"
	"github.com/asosick/iridium/network/middleware"
	"github.com/asosick/iridium/network/wrapper"
	"net/http"
)

func NewAppPanel(mux *http.ServeMux) *panel.Panel {
	return panel.NewPanel(mux).
		ID("app").
		Path("app").
		Resource(
			app.NewAppointmentResource(),
		).
		RegisterResources(func(mux *wrapper.PanelMux) {
			network.SetupResourceRoutes(app.NewAppointmentResource(), mux)
		}).
		Pages(
			app.GeneralPage(),
		).
		NavStyle(panel.NavSide).
		Middleware(
			middleware.Spa,
			//middleware.RemoveTrailingSlash,
		).
		SetThemePath("./static/theme.css").
		AuthMiddleware()
}
