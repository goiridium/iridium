package panel

import (
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/core/page/panel/IPanel"
	"github.com/iridiumgo/iridium/core/routes"
	"github.com/iridiumgo/iridium/network/wrapper"
)

// PanelNavGroup organizes panel pages beneath a navigation-only parent. The
// group scopes its child routes but does not register a route of its own.
type PanelNavGroup struct {
	*IPanel.PanelNavElement
	RoutePatternStr          string
	ChildrenArr              []IPanel.IPanelGroupChild
	NavigateToFirstChildBool bool
}

func NewPanelNavGroup(name string) *PanelNavGroup {
	group := &PanelNavGroup{
		PanelNavElement: IPanel.NewPanelNavElement(name, routes.Slugify(name)),
		RoutePatternStr: routes.Slugify(name),
	}
	group.Navigable = false
	return group
}

func (g *PanelNavGroup) IsPanelGroupChild() {}

// Children replaces the pages, links, and navigation groups beneath this
// group. Direct page children share a page-tab strip; nested groups own their
// own tab sets.
func (g *PanelNavGroup) Children(children ...IPanel.IPanelGroupChild) *PanelNavGroup {
	for _, child := range g.ChildrenArr {
		if page, ok := child.(IPanel.IPanelPage); ok {
			page.SetPageTabs(nil)
		}
	}

	directPages := make([]IPanel.IPanelPage, 0, len(children))
	g.NavigationChildren = make([]IPanel.IPanelNavElement, 0, len(children))
	for _, child := range children {
		g.NavigationChildren = append(g.NavigationChildren, child)
		if page, ok := child.(IPanel.IPanelPage); ok {
			directPages = append(directPages, page)
		}
	}

	var tabs []IPanel.IPanelPageTab
	if len(directPages) > 1 {
		tabs = make([]IPanel.IPanelPageTab, 0, len(directPages))
		for _, page := range directPages {
			tabs = append(tabs, page)
		}
	}
	for _, page := range directPages {
		page.SetPageTabs(tabs)
	}
	g.ChildrenArr = children
	return g
}

// NestUnder prefixes this group's navigation path and every route below it.
func (g *PanelNavGroup) NestUnder(parentSlug string) {
	g.NavigationSlugStr = routes.Join(parentSlug, g.RoutePatternStr)
	for _, child := range g.ChildrenArr {
		nestGroupChildUnder(g.GetSlug(), child)
	}
}

func nestGroupChildUnder(parentSlug string, child IPanel.IPanelGroupChild) {
	switch item := child.(type) {
	case IPanel.IPanelPage:
		item.CompileRoute(parentSlug)
	case IPanel.IPanelNavGroup:
		item.NestUnder(parentSlug)
	}
}

func (g *PanelNavGroup) RegisterRoutes(mux wrapper.IMux) {
	for _, child := range g.ChildrenArr {
		child.RegisterRoutes(mux)
	}
}

func (g *PanelNavGroup) Slug(value string) *PanelNavGroup {
	g.RoutePatternStr = routes.Slugify(value)
	g.NavigationSlugStr = g.RoutePatternStr
	return g
}

func (g *PanelNavGroup) NavigationLabel(value string) *PanelNavGroup {
	g.NavigationLabelStr = value
	return g
}

func (g *PanelNavGroup) NavigationTooltip(value string) *PanelNavGroup {
	g.SetNavigationTooltip(value)
	return g
}

func (g *PanelNavGroup) NavigationGroup(value string) *PanelNavGroup {
	g.NavigationGroupStr = value
	return g
}

func (g *PanelNavGroup) NavigationIcon(value *icon.Icon) *PanelNavGroup {
	g.NavigationIconObj = value
	return g
}

func (g *PanelNavGroup) NavigationOrder(value int) *PanelNavGroup {
	g.NavigationOrderInt = value
	return g
}

func (g *PanelNavGroup) NavigationHidden() *PanelNavGroup {
	g.NavigationVisibleBool = false
	return g
}

// NavigateToFirstChild makes the group label link to its first visible page in
// navigation order. The chevron remains available for expanding the group.
func (g *PanelNavGroup) NavigateToFirstChild() *PanelNavGroup {
	g.NavigateToFirstChildBool = true
	return g
}

func (g *PanelNavGroup) ShouldNavigateToFirstChild() bool {
	return g.NavigateToFirstChildBool
}
