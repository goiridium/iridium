package panel

import (
	"github.com/asosick/iridium-icons/icon"

	"github.com/asosick/iridium/core/action"
	"github.com/asosick/iridium/core/page"
	"github.com/asosick/iridium/core/widget"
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
