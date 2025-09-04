package iridium

import (
	"net/http"

	"github.com/asosick/iridium/app"
	"github.com/asosick/iridium/app/resources/user"
	"github.com/asosick/iridium/app/widget"
	"github.com/asosick/iridium/core/panel"
	"github.com/asosick/iridium/network/middleware"
	"github.com/asosick/iridium/view/pages"
)

func NewAdminPanel(mux *http.ServeMux) *panel.Panel {
	return panel.NewPanel(mux).
		ID("admin").
		Path("admin").
		Resource(
			user.NewUserResource(),
			app.NewAppointmentResource(),
		).
		Pages(
			pages.NewDashboardPage(),
			app.NewGeneralPage(),
		).
		Widgets(
			widget.NewChart(),
		).
		NavStyle(panel.NavLeft).
		Middleware(
			middleware.SetPanel,
			middleware.Spa,
			middleware.ErrorPages,
		).
		SetThemePath("./static/theme.css").
		AuthMiddleware()
}

// func Resource[T any](r resource.Resource[T]) resource.Resource[T] {
//	network.SetupResourceRoutes(r, mux)
//	return r
// }
//
// func Page[T any](p page.Page[T]) page.Page[T] {
//
// }
