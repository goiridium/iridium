package navigation

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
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

// NewNavTopMenu returns an empty top menu: a panel shows the AppName,
// AppDescription and AppIcon of the app it renders for where it sets none
// (see WithAppDefaults).
func NewNavTopMenu() *NavTopMenu {
	return &NavTopMenu{
		Attributes: make(templ.Attributes),
	}
}

// WithAppDefaults returns the menu with cfg's AppName, AppDescription and
// AppIcon in place of a title, description and icon it doesn't have.
func (n NavTopMenu) WithAppDefaults(cfg *config.IridiumConfig) NavTopMenu {
	if n.TitleStr == "" {
		n.TitleStr = cfg.AppName
	}
	if n.DescriptionStr == "" {
		n.DescriptionStr = cfg.AppDescription
	}
	if n.IconObj == nil {
		n.IconObj = cfg.AppIcon
	}
	return n
}

func (n *NavTopMenu) Component() templ.Component {
	return registry.MustResolveTypedView(viewname.NavTopMenu, n)
}
