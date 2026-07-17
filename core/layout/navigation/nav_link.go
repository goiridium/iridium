package navigation

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/core/page/panel/IPanel"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
)

type NavLink struct {
	Order     int
	Name      string
	Key       string
	URL       string
	Icon      *icon.Icon
	Tooltip   string
	Visible   bool
	Navigable bool
}

func NewNavLink(prefix string, navEle IPanel.IPanelNavElement) *NavLink {
	name := navEle.GetName()
	tooltip := name
	if navEle.HasNavTooltip() {
		tooltip = navEle.GetNavTooltip()
	}
	navigable := true
	if element, ok := navEle.(interface{ IsNavigable() bool }); ok {
		navigable = element.IsNavigable()
	}
	url := ""
	key := prefix + navEle.GetSlug()
	if navigable {
		url = key
	}
	return &NavLink{
		Order:     navEle.GetNavOrder(),
		Name:      name,
		Key:       key,
		URL:       url,
		Icon:      navEle.GetNavIcon(),
		Tooltip:   tooltip,
		Visible:   navEle.IsVisible(),
		Navigable: navigable,
	}
}

func (nl *NavLink) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.NavLink, nl)
}
