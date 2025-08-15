package iridium

import (
	"github.com/asosick/iridium/app"
	"github.com/asosick/iridium/app/resources/user"
	"github.com/asosick/iridium/core/panel"
	"github.com/asosick/iridium/network/middleware"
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
