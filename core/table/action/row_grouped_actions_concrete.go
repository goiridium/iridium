package action

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/blocks"
	"github.com/iridiumgo/iridium/core/layout/menu"
)

type RowGroupedActionsConcrete struct {
	Menu    menu.MenuConcrete
	Trigger blocks.ButtonConcrete
}

// HasVisibleActions reports whether any action in the group is shown.
func (rac *RowGroupedActionsConcrete) HasVisibleActions() bool {
	for _, a := range rac.Menu.MenuActions {
		if a != nil && a.IActionConcrete != nil && !a.GetButtonBlock().IsHidden() {
			return true
		}
	}
	return false
}

func (rac *RowGroupedActionsConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.TableGroupedActions, rac)
}
