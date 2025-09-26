package panel

import (
	"github.com/iridiumgo/iridium-icons/icon"

	"github.com/iridiumgo/iridium/core/action"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/widget"
)

type PanelPageConcrete struct {
	page.BasePage
	page.Navigable
	TitleStr           string
	DescriptionStr     string
	GroupStr           string
	SubPagesArr        []PanelPageConcrete
	HasBreadCrumbsBool bool
	HeaderActionsArr   []action.IActionConcrete
	IconObj            *icon.Icon
	HeaderWidgetsArr   []widget.IWidgetConcrete
}
