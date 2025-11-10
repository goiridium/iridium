package iridium

import (
	"net/http"

	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/_app/models"
	"github.com/iridiumgo/iridium/_app/resources/appointments"
	"github.com/iridiumgo/iridium/_app/resources/user"
	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/notification"
	"github.com/iridiumgo/iridium/core/page/examples"
	"github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/network/middleware"
)

func NewAdminPanel(mux *http.ServeMux) *panel.Panel {

	return panel.NewPanel(mux).
		ID("admin").
		Path("admin").
		Resources(
			user.NewUserResource(),
			appointments.GetAppointmentResource(),
			// app.NewAppointmentResource(),
		).
		Pages(
			examples.NewDashboard(),
			//pages.NewDashboardPage(),
			//_app.NewGeneralPage(),
		).
		HeaderActions(
			panel.NewHeaderAction("test").Callback(func(ctx *context.ActionContext) {
				logger.Warn("In here!")
			}),
		).
		LoginPage(
			examples.NewLoginPage[*models.User]().
				Title("Welcome to Iridium Admin").
				Description("Please login to continue").
				Icon(icons.Lock),
		).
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
							session, err := auth.Store.Get(ctx.GetRequest(), "iridium-session")
							if err != nil {
								notification.NewNotification("Could not logout").Send(ctx.Writer)
								return
							}

							// Remove user data
							delete(session.Values, "user_id")

							// Save the session back to the client
							err = session.Save(ctx.GetRequest(), ctx.GetWriter())
							if err != nil {
								notification.NewNotification("Could not logout").Send(ctx.Writer)
								return
							}
							ctx.ReloadCurrentPage()
							notification.NewNotification("Logging you out!").Send(ctx.Writer)
						}),
				),
		).
		NavStyle(panel.NavLeft).
		RootMiddleware(
			middleware.SetPanel,
		).
		PanelMiddleware(
			middleware.Spa,
			middleware.ErrorPages,
		).
		SetThemePath("./static/theme.css").
		AuthMiddleware(
			middleware.RequireAuthMiddleware,
		)
}
