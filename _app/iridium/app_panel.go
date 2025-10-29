package iridium

import (
	"net/http"

	"github.com/iridiumgo/iridium/_app"

	"github.com/iridiumgo/iridium/_app/resources/user"
	"github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/network/middleware"
	"github.com/iridiumgo/iridium/view/pages"
)

func NewAppPanel(mux *http.ServeMux) *panel.Panel {
	return panel.NewPanel(mux).
		ID("app").
		Path("app").
		Resources(
			user.NewUserResource(),
			// app.NewAppointmentResource(),
		).
		Pages(
			pages.NewDashboardPage(),
			_app.NewGeneralPage(),
		).
		NavStyle(panel.NavLeft).
		Middleware(
			middleware.SetPanel,
			middleware.Spa,
		).
		SetThemePath("./static/theme.css").
		AuthMiddleware()
}
