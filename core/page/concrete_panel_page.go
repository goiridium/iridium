package page

import (
	"github.com/asosick/iridium/core/action"
	"github.com/asosick/iridium/core/widget"
)

type ConcretePanelPage struct {
	BasePage
	DescriptionStr     string
	HasBreadCrumbsBool bool
	HeaderActionsArr   []action.IConcreteAction
	IconStr            string
	HeaderWidgetsArr   []widget.IConcreteWidget
}
