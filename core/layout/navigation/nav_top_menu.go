package navigation

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/internal/registry"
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

// NewNavTopMenu returns an empty top menu: a panel shows the app's AppName,
// AppDescription and AppIcon where it sets none, read when it renders (see
// WithAppDefaults), so a panel built before the app's configuration still
// shows it.
func NewNavTopMenu() *NavTopMenu {
	return &NavTopMenu{
		Attributes: make(templ.Attributes),
	}
}

// WithAppDefaults returns the menu with the app's AppName, AppDescription and
// AppIcon in place of a title, description and icon it doesn't have.
func (n NavTopMenu) WithAppDefaults() NavTopMenu {
	if n.TitleStr == "" {
		n.TitleStr = config.Config.AppName
	}
	if n.DescriptionStr == "" {
		n.DescriptionStr = config.Config.AppDescription
	}
	if n.IconObj == nil {
		n.IconObj = config.Config.AppIcon
	}
	return n
}

func (n *NavTopMenu) Component() templ.Component {
	return registry.MustResolveTypedView(views.NavTopMenu, n)
}
