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
	name := navEle.GetName()
	tooltip := name
	if navEle.HasNavTooltip() {
		tooltip = navEle.GetNavTooltip()
	}
	return &NavLink{
		Order:   navEle.GetNavOrder(),
		Name:    name,
		URL:     prefix + navEle.GetSlug(),
		Icon:    navEle.GetNavIcon(),
		Tooltip: tooltip,
		Visible: navEle.IsVisible(),
	}
}

func (nl *NavLink) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.NavLink, nl)
}
