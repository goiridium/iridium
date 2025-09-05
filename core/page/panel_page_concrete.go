package page

import (
	"github.com/asosick/iridium-icons/icon"

	"github.com/asosick/iridium/core/action"
	"github.com/asosick/iridium/core/widget"
)

type PanelPageConcrete struct {
	BasePage
	Navigable
	TitleStr           string
	DescriptionStr     string
	GroupStr           string
	SubPagesArr        []PanelPageConcrete
	HasBreadCrumbsBool bool
	HeaderActionsArr   []action.IActionConcrete
	IconObj            *icon.Icon
	HeaderWidgetsArr   []widget.IWidgetConcrete
}
