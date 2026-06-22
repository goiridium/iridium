package navigation

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/core/page/panel/IPanel"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
)

type NavLink struct {
	Order   int
	Name    string
	URL     string
	Icon    *icon.Icon
	Tooltip string
	Visible bool
}

func NewNavLink(prefix string, navEle IPanel.IPanelNavElement) *NavLink {
	return &NavLink{
		Order:   navEle.GetNavOrder(),
		Name:    navEle.GetName(),
		URL:     prefix + navEle.GetSlug(),
		Icon:    navEle.GetNavIcon(),
		Tooltip: navEle.GetNavTooltip(),
		Visible: navEle.IsVisible(),
	}
}

func (nl *NavLink) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.NavLink, nl)
}
