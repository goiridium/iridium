package menu

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/blocks"
)

type MenuActionConcrete struct {
	blocks.ButtonConcrete
	TopSeparatorBool    bool
	BottomSeparatorBool bool
}

func (mac *MenuActionConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.MenuAction, mac)
}
