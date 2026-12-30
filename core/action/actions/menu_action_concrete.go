package actions

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
)

type MenuActionConcrete struct {
	IActionConcrete
	GroupNameStr string
	// Children are the shown items of the action's submenu; an action with
	// children is a submenu trigger.
	Children []*MenuActionConcrete
}

// HasSubmenu reports whether the entry is a submenu trigger.
func (mac *MenuActionConcrete) HasSubmenu() bool {
	return len(mac.Children) > 0
}

func (mac *MenuActionConcrete) GetGroupName() string {
	return mac.GroupNameStr
}

func (mac *MenuActionConcrete) Component() templ.Component {
	return registry.MustResolveTypedView(viewname.MenuAction, mac)
}
