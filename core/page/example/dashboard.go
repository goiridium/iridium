package example

import (
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/page/pages"
)

var _ pages.IPanelItem = (*pages.CustomPanelPage)(nil)

func GetDefaultDashboard() *pages.CustomPanelPage {
	return pages.NewCustomPanelPage("Dashboard", "/").
		NavIcon(icons.LayoutDashboard).
		NavOrder(-1000).
		Content(Dashboard())
}
