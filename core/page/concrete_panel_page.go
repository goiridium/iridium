package page

import (
	"github.com/asosick/iridium-icons/icon"

	"github.com/asosick/iridium/core/action"
	"github.com/asosick/iridium/core/widget"
)

type ConcretePanelPage struct {
	BasePage
	TitleStr           string
	DescriptionStr     string
	HasBreadCrumbsBool bool
	HeaderActionsArr   []action.IConcreteAction
	IconObj            *icon.Icon
	HeaderWidgetsArr   []widget.IConcreteWidget
}
