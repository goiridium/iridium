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

func NewAdminPanel(mux *http.ServeMux) *panel.Panel {
	return panel.NewPanel(mux).
		ID("admin").
		Path("admin").
		Resource(
			user.NewUserResource(),
			app.NewAppointmentResource(),
		).
		RegisterResources(func(mux *wrapper.PanelMux) {
			network.SetupResourceRoutes(user.NewUserResource(), mux)
			network.SetupResourceRoutes(app.NewAppointmentResource(), mux)
		}).
		Pages(
			app.NewLoginPage(),
			app.GeneralPage(),
		).
		NavStyle(panel.NavSide).
		Middleware(
			//middleware.RemoveTrailingSlash,
			middleware.Spa,
		).
		SetThemePath("./static/theme.css").
		AuthMiddleware()
}

//func Resource[T any](r resource.Resource[T]) resource.Resource[T] {
//	network.SetupResourceRoutes(r, mux)
//	return r
//}
//
//func Page[T any](p page.Page[T]) page.Page[T] {
//
//}
