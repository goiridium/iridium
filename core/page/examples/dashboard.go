package examples

import (
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/_app/widget"
	"github.com/iridiumgo/iridium/core/page/panel"
)

func NewDashboard() *panel.CustomPanelPage {
	c := panel.NewCustomPanelPage("Dashboard", "/WHAHDA")
	return panel.NewCustomPanelPage("Dashboard", "/{$}").
		Icon(icons.Angry).
		Title("Dashboard").
		Description("This is the dashboard").
		NavigationGroup("Dashboard").
		NavigationIcon(icons.Anchor).
		SubPages(c).
		HeaderWidgets(
			widget.NewStatWidget(),
		)

}
