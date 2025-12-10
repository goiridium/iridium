package iridium

import (
	"net/http"

	"github.com/iridiumgo/iridium/_app/models"
	"github.com/iridiumgo/iridium/_app/resources/appointments"
	"github.com/iridiumgo/iridium/_app/resources/job"
	"github.com/iridiumgo/iridium/_app/resources/job_exact"
	"github.com/iridiumgo/iridium/_app/resources/user"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/layout/menu"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/notification"
	"github.com/iridiumgo/iridium/core/page/examples"
	"github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/network/middleware"
	"github.com/iridiumgo/iridium/view/icon/icons"
)

func NewAdminPanel(mux *http.ServeMux) *panel.Panel {
	return panel.NewPanel(mux).
		ID("admin").
		Path("admin").
		Resources(
			user.NewUserResource(),
			appointments.GetAppointmentResource(),
			job.GetJobResource(),
			job_exact.GetJobResource(),
			// app.NewAppointmentResource(),
		).
		Pages(
			examples.NewDashboard(),
			//pages.NewDashboardPage(),
			//_app.NewGeneralPage(),
		).
		HeaderActions(
			panel.NewHeaderAction("test").Callback(func(ctx *context.ActionContext) {
				notification.NewNotification("Pourriez-vous s'il vous plaît me donner cette paille, que je puisse construire une maison?").Send(ctx)
				ctx.Writer.WriteHeader(http.StatusOK)
				ctx.Writer.Header().Set("Content-Type", "none")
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
				Position(menu.MenuOffSetRight).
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
							ctx.LogoutUser()
						}),
				),
		).
		NavStyle(panel.NavTop).
		RootMiddleware(
			middleware.SetPanel,
			middleware.MaxRequestBodySize,
		).
		PanelMiddleware(
			middleware.Spa,
			middleware.ErrorPages,
		).
		SetThemePath("/static/assets/style.css").
		AuthMiddleware(
			middleware.RequireAuthMiddleware,
		).
		Auth().
		SSE([]func(next http.Handler) http.Handler{
			middleware.SetPanel,
			middleware.RequireAuthMiddleware,
		})
}
