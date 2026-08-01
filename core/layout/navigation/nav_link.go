package navigation

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/core/page/panel/IPanel"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
)

type NavLink struct {
	Order                int
	Name                 string
	Key                  string
	URL                  string
	Icon                 *icon.Icon
	Tooltip              string
	Depth                int
	Visible              bool
	Navigable            bool
	NavigateToFirstChild bool
}

func NewNavLink(prefix string, navEle IPanel.IPanelNavElement) *NavLink {
	return newNavLink(prefix, navEle, 0)
}

func newNavLink(prefix string, navEle IPanel.IPanelNavElement, depth int) *NavLink {
	name := navEle.GetNavigationLabel()
	tooltip := name
	if navEle.HasNavigationTooltip() {
		tooltip = navEle.GetNavigationTooltip()
	}
	navigable := true
	if element, ok := navEle.(interface{ IsNavigable() bool }); ok {
		navigable = element.IsNavigable()
	}
	navigateToFirstChild := false
	if element, ok := navEle.(interface{ ShouldNavigateToFirstChild() bool }); ok {
		navigateToFirstChild = element.ShouldNavigateToFirstChild()
	}
	url := ""
	key := prefix + navEle.GetSlug()
	if navigable {
		destination := navEle.GetSlug()
		if element, ok := navEle.(interface{ GetNavigationDestination() string }); ok {
			destination = element.GetNavigationDestination()
		}
		if element, ok := navEle.(interface{ IsFullURL() bool }); ok && element.IsFullURL() {
			url = destination
		} else {
			url = prefix + destination
		}
	}
	return &NavLink{
		Order:                navEle.GetNavigationOrder(),
		Name:                 name,
		Key:                  key,
		URL:                  url,
		Icon:                 navEle.GetNavigationIcon(),
		Tooltip:              tooltip,
		Depth:                depth,
		Visible:              navEle.IsNavigationVisible(),
		Navigable:            navigable,
		NavigateToFirstChild: navigateToFirstChild,
	}
}

func (nl *NavLink) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.NavLink, nl)
}
