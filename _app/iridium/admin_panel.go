package iridium

import (
	"net/http"

	"github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/network/middleware"
)

func NewAdminPanel(mux *http.ServeMux) *panel.Panel {

	return panel.NewPanel(mux).
		ID("admin").
		Path("admin").
		Resources(
		//user.NewUserResource(),
		//appointments.GetAppointmentResource(),
		// app.NewAppointmentResource(),
		).
		Pages(
		//pages.NewDashboardPage(),
		//_app.NewGeneralPage(),
		).

		// HeaderActions(
		// // action.NewActionResolvable[*context.ActionContext]("test").Button(
		// // 	components.NewButtonResolvable[*context.ActionContext]("hello").Label("Header Action"),
		// // ).Handler(
		// // 	func(ctx *context.ActionContext) {
		// // 		logger.Warn("HELLO")
		// // 	},
		// // ),
		// ).
		NavStyle(panel.NavLeft).
		Middleware(
			middleware.SetPanel,
			middleware.Spa,
			middleware.ErrorPages,
		).
		SetThemePath("./static/theme.css").
		AuthMiddleware()
}
