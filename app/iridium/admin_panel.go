package iridium

import (
	"net/http"

	"github.com/asosick/iridium/app"
	"github.com/asosick/iridium/app/resources/user"
	"github.com/asosick/iridium/core/action"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field/components"
	"github.com/asosick/iridium/core/logger"
	"github.com/asosick/iridium/core/panel"
	"github.com/asosick/iridium/network/middleware"
	"github.com/asosick/iridium/view/pages"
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
