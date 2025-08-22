package page

import (
	"github.com/asosick/iridium/core/action"
	"github.com/asosick/iridium/core/widget"
)

type ConcretePanelPage struct {
	BasePage
	Description    string
	HasBreadCrumbs bool
	HeaderActions  []action.IConcreteAction
	Icon           string
	HeaderWidgets  []widget.IConcreteWidget
}
