package menu

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/action/actions"
)

type MenuActionConcrete struct {
	actions.IActionConcrete
	TopSeparatorBool    bool
	BottomSeparatorBool bool
}

func (mac *MenuActionConcrete) HasTopSeperator() bool {
	return mac.TopSeparatorBool
}

func (mac *MenuActionConcrete) HasBottomSeperator() bool {
	return mac.BottomSeparatorBool
}

func (mac *MenuActionConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.MenuAction, mac)
}
