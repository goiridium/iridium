package iridium

import (
	"net/http"

	"github.com/asosick/iridium/app"
	"github.com/asosick/iridium/app/resources/user"
	"github.com/asosick/iridium/core/action"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field/components"
	"github.com/asosick/iridium/core/fieldset"
	"github.com/asosick/iridium/core/layout/menu"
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
		// widget.NewChart(),
		).
		HeaderComponents(
			menu.NewMenuResolvable[*context.ActionContext]().Actions(
				menu.NewResolvableMenuAction[*context.ActionContext](
					*action.NewActionResolvable[*context.ActionContext]("whatever").SetGetContextFunc(
						func(w http.ResponseWriter, r *http.Request) *context.ActionContext {
							return context.NewActionContext(r, w)
						},
					),
				),
			),
			components.NewButtonResolvable[*context.ActionContext]("joe").Label("harry"),
			fieldset.NewTextResolvable[*context.ActionContext]("joe smith"),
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
