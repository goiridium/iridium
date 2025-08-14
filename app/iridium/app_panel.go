package iridium

import (
	"github.com/asosick/iridium/app"
	"github.com/asosick/iridium/app/resources/user"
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
			user.NewUserResource(),
			app.NewAppointmentResource(),
		).
		RegisterResources(func(mux *wrapper.PanelMux) {
			network.SetupResourceRoutes(user.NewUserResource(), mux)
			network.SetupResourceRoutes(app.NewAppointmentResource(), mux)
		}).
		Pages(
			app.NewGeneralPage(),
		).
		NavStyle(panel.NavSide).
		Middleware(
			middleware.SetPanel,
			middleware.Spa,
		).
		SetThemePath("./static/theme.css").
		AuthMiddleware()
}
