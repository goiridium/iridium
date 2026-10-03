package resources

import (
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/page/panel"
)

// NewRegionPage is a sidebar page whose route has a value ({region}), for the
// specs that check the sidebar links to the region being shown. The sidebar
// shows it only on a region's page, where the value is known.
func NewRegionPage() *panel.CustomPanelPage {
	return panel.NewCustomPanelPage("Region", "regions/{region}").
		NavigationIcon(icons.Building).
		TitleFn(func(ctx *ctxPanel.PanelPage) string {
			return "Region " + ctx.GetRequest().PathValue("region")
		})
}
