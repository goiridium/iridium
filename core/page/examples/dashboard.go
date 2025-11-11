package examples

import (
	netContext "context"
	"io"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/_app/widget"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/blocks/config"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/page/panel"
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
		Callback(func(ctx *context.PanelPageContext) {
			logger.Error("Whats good man!")
			ctx.HXRedirect("/admin/users/1/view")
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
		)

}
