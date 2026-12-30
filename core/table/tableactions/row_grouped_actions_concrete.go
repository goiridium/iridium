package tableactions

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/blocks"
	"github.com/goiridium/iridium/core/layout/menu"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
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
	return registry.MustResolveTypedView(viewname.TableGroupedActions, rac)
}
