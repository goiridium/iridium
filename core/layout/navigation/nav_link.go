package navigation

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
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
	Depth     int
	Visible   bool
	Navigable bool
	// Locked marks a nav element whose access gate (CanAccess) resolved false
	// for the current request. It stays visible in the sidebar but renders
	// greyed out and cannot be navigated to.
	Locked               bool
	NavigateToFirstChild bool
}

// NewNavLink builds a sidebar leaf. Pass a panel page context to resolve
// request-aware metadata; omitting it preserves the legacy static behavior.
func NewNavLink(prefix string, navEle IPanel.IPanelNavElement, contexts ...*ctxPanel.PanelPage) *NavLink {
	var ctx *ctxPanel.PanelPage
	if len(contexts) > 0 {
		ctx = contexts[0]
	}
	return newNavLink(prefix, navEle, 0, ctx)
}

func newNavLink(prefix string, navEle IPanel.IPanelNavElement, depth int, ctx *ctxPanel.PanelPage) *NavLink {
	return newNavLinkWithConcrete(prefix, navEle, depth, IPanel.ResolveNavElementConcrete(navEle, ctx))
}

func newNavLinkWithConcrete(prefix string, navEle IPanel.IPanelNavElement, depth int, concrete *IPanel.PanelNavElementConcrete) *NavLink {
	navigable := true
	if element, ok := navEle.(interface{ IsNavigable() bool }); ok {
		navigable = element.IsNavigable()
	}
	navigateToFirstChild := false
	if element, ok := navEle.(interface{ ShouldNavigateToFirstChild() bool }); ok {
		navigateToFirstChild = element.ShouldNavigateToFirstChild()
	}
	tooltip := concrete.Tooltip
	if !concrete.HasTooltip {
		tooltip = concrete.Label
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
		Order:                concrete.Order,
		Name:                 concrete.Label,
		Key:                  key,
		URL:                  url,
		Icon:                 concrete.Icon,
		Tooltip:              tooltip,
		Depth:                depth,
		Visible:              concrete.Visible,
		Navigable:            navigable,
		Locked:               concrete.Locked,
		NavigateToFirstChild: navigateToFirstChild,
	}
}

func (nl *NavLink) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.NavLink, nl)
}
