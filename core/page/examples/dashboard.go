package examples

import (
	netContext "context"
	"io"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/blocks/config"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/core/widget/table"
	"github.com/iridiumgo/iridium/view/icon/icons"
	"iridium_forge/iridium/models"
	"iridium_forge/iridium/resources/appointments"
	"iridium_forge/iridium/widget"
)

func NewDashboard() *panel.CustomPanelPage {
	c := panel.NewCustomPanelPage("Dashboard", "/WHAHDA").
		SetContent(
			templ.ComponentFunc(func(ctx netContext.Context, w io.Writer) error {
				w.Write([]byte(`
				<h1>Welcome to the Dashboard!</h1>
			`))
				return nil
			}),
		)
	testAction := actions.NewActionResolvable[*context.PanelPageContext]("hello").
		Label("View First Appointment").
		Callback(func(ctx *context.PanelPageContext) {
			ctx.HXRedirect("/appointments/1/view")
		}).
		Style(config.ButtonStyleDestructive).
		Icon(icons.Sigma)

	return panel.NewCustomPanelPage("Dashboard", "/{$}").
		Title("Dashboard").
		NavigationOrder(0).
		Description("This is the dashboard").
		NavigationGroup("Dashboard").
		NavigationIcon(icons.Anchor).
		SubPages(c).
		HeaderActions(testAction).
		HeaderWidgets(
			widget.NewStatWidget(),
			widget.NewChart(),
			table.NewResolvableTableWidget[models.Appointment]("a", appointments.GetAppointmentTable()),
			table.NewResolvableTableWidget[models.Appointment]("abb", appointments.GetAppointmentTable().FEId("awdahwd")),
		)

}
