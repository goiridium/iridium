package resources

import (
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/page/pages"
)

// NewRegionPage is a sidebar page whose route has a value ({region}), for the
// specs that check the sidebar links to the region being shown. The sidebar
// shows it only on a region's page, where the value is known.
func NewRegionPage() *pages.CustomPanelPage {
	return pages.NewCustomPanelPage("Region", "regions/{region}").
		NavIcon(icons.Building).
		TitleFn(func(ctx *ctxpanel.PanelPage) (string, error) {
			return "Region " + ctx.GetRequest().PathValue("region"), nil
		})
}
