package iridium

import (
	"net/http"

	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/_app"
	"github.com/iridiumgo/iridium/_app/resources/appointments"
	"github.com/iridiumgo/iridium/_app/resources/user"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/notification"
	"github.com/iridiumgo/iridium/core/page/examples"
	"github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/network/middleware"
	"github.com/iridiumgo/iridium/view/pages"
)

func NewAdminPanel(mux *http.ServeMux) *panel.Panel {

	return panel.NewPanel(mux).
		ID("admin").
		Path("admin").
		Resources(
			//user.NewUserResource(),
			appointments.GetAppointmentResource(),
			// app.NewAppointmentResource(),
		).
		Pages(
			pages.NewDashboardPage(),
			_app.NewGeneralPage(),
		).
		HeaderActions(
			panel.NewHeaderAction("test").Callback(func(ctx *context.ActionContext) {
				logger.Warn("In here!")
			}),
		).
		LoginPage(examples.NewLoginPage()).
		UserMenu(
			panel.NewUserMenu().
				Title("Admin").
				Actions(
					panel.NewMenuAction("hello").
						Label("Hello").
						Icon(icons.Album).
						ShortCut("cmd+L").
						Callback(func(ctx *context.PanelMenuContext) {
							logger.Warn("In lammmmoo!")
						}),
					panel.NewMenuAction("logout").
						Label("Logout").
						Icon(icons.LogOut).
						TopSeparator().
						ShortCut("CTRL+K").
						Callback(func(ctx *context.PanelMenuContext) {
							notification.NewNotification("Logging you out!").Send(ctx.Writer)
						}),
				),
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
			//middleware.RequireAuthMiddleware,
			middleware.Spa,
			middleware.ErrorPages,
		).
		SetThemePath("./static/theme.css").
		AuthMiddleware()
}
