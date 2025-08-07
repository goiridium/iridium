package iridium

import (
	"github.com/asosick/iridium/app"
	"github.com/asosick/iridium/app/resources/user"
	"github.com/asosick/iridium/core/panel"
	"github.com/asosick/iridium/network/middleware"
)

func NewAdminPanel() *panel.Panel {
	return panel.NewPanel().
		ID("admin").
		Path("admin").
		Resource(
			user.NewUserResource(),
			app.NewAppointmentResource(),
		).
		Pages(
			app.NewLoginPage(),
			app.GeneralPage(),
		).
		NavStyle(panel.NavTop).
		Middleware(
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
