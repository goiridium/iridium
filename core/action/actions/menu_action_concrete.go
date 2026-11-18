package actions

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/internal/registry"
)

type MenuActionConcrete struct {
	IActionConcrete
	GroupNameStr string
}

func (mac *MenuActionConcrete) GetGroupName() string {
	return mac.GroupNameStr
}

func (mac *MenuActionConcrete) Component() templ.Component {
	return registry.MustResolveTypedView(views.MenuAction, mac)
}
