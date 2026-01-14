package example

import (
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/page/panel"
)

func GetDefaultDashboard() page.IPage {
	return panel.NewCustomPanelPage("Dashboard", "/").
		SetContent(Dashboard())
}
