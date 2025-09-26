package iridium

import (
	"net/http"

	"github.com/iridiumgo/iridium/app"
	"github.com/iridiumgo/iridium/app/resources/user"
	"github.com/iridiumgo/iridium/core/action"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/network/middleware"
	"github.com/iridiumgo/iridium/view/pages"
)

func NewAdminPanel(mux *http.ServeMux) *panel.Panel {
	return panel.NewPanel(mux).
		ID("admin").
		Path("admin").
		Resources(
			user.NewUserResource(),
			app.NewAppointmentResource(),
		).
		Pages(
			pages.NewDashboardPage(),
			app.NewGeneralPage(),
		).
		Widgets(
		// widget.NewChart(),
		).
		HeaderActions(
			action.NewActionResolvable[*context.ActionContext]("test").Button(
				components.NewButtonResolvable[*context.ActionContext]("hello").Label("Header Action"),
			).Handler(
				func(ctx *context.ActionContext) {
					logger.Warn("HELLO")
				},
			),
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
