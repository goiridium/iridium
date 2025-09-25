package iridium

import (
	"net/http"

	"github.com/asosick/iridium/app"
	"github.com/asosick/iridium/app/resources/user"
	"github.com/asosick/iridium/core/panel"
	"github.com/asosick/iridium/network/middleware"
	"github.com/asosick/iridium/view/pages"
)

func NewAppPanel(mux *http.ServeMux) *panel.Panel {
	return panel.NewPanel(mux).
		ID("app").
		Path("app").
		Resources(
			user.NewUserResource(),
			app.NewAppointmentResource(),
		).
		Pages(
			pages.NewDashboardPage(),
			app.NewGeneralPage(),
		).
		NavStyle(panel.NavLeft).
		Middleware(
			middleware.SetPanel,
			middleware.Spa,
		).
		SetThemePath("./static/theme.css").
		AuthMiddleware()
}
