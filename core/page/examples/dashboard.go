package examples

import (
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/_app/widget"
	"github.com/iridiumgo/iridium/core/page/panel"
)

func NewDashboard() *panel.CustomPanelPage {
	return panel.NewCustomPanelPage("Dashboard", "/{$}").
		Icon(icons.Angry).
		NavIcon(icons.User).
		Widgets(
			widget.NewStatWidget(),
		)

}
