package navigation

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/config"
)

type NavTopMenu struct {
	IconObj        *icon.Icon
	TitleStr       string
	DescriptionStr string
	LinkStr        string
	Attributes     templ.Attributes
	IsAction       bool
	HiddenBool     bool
}

func NewNavTopMenu() *NavTopMenu {
	tm := &NavTopMenu{
		TitleStr:       config.Config.AppName,
		DescriptionStr: config.Config.AppDescription,
		LinkStr:        "",
		IconObj:        config.Config.AppIcon,
		Attributes:     make(templ.Attributes),
		HiddenBool:     false,
	}
	return tm
}

func (n *NavTopMenu) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.NavTopMenu, n)
}
