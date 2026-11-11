package actions

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap"
	"github.com/goiridium/iridium/bootstrap/views"
)

type MenuActionConcrete struct {
	IActionConcrete
	GroupNameStr string
}

func (mac *MenuActionConcrete) GetGroupName() string {
	return mac.GroupNameStr
}

func (mac *MenuActionConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.MenuAction, mac)
}
