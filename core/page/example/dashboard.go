package example

import (
	"github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

var _ IPanel.IPanelItem = (*panel.CustomPanelPage)(nil)

func GetDefaultDashboard() *panel.CustomPanelPage {
	return panel.NewCustomPanelPage("Dashboard", "/").
		NavigationOrder(-1000).
		Content(Dashboard())
}
