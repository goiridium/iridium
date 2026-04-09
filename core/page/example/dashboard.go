package example

import (
	"github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

func GetDefaultDashboard() IPanel.IPanelPage {
	return panel.NewCustomPanelPage("Dashboard", "/").
		NavigationOrder(-1000).
		SetContent(Dashboard())
}
