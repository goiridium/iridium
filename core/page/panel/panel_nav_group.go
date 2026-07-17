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
}

func NewPanelNavGroup(name string) *PanelNavGroup {
	group := &PanelNavGroup{
		PanelNavElement: IPanel.NewPanelNavElement(name, routes.Slugify(name)),
	}
	group.Navigable = false
	return group
}

// Pages replaces the pages registered beneath this group. Their routes are
// nested under the group's slug in the same way as ordinary page sub-pages.
func (g *PanelNavGroup) Pages(pages ...IPanel.IPanelPage) *PanelNavGroup {
	for _, page := range pages {
		nestUnder(g.GetSlug(), page)
	}
	g.SubPages = pages
	return g
}

func (g *PanelNavGroup) RegisterRoutes(mux wrapper.IMux) {
	for _, page := range g.GetSubPages() {
		page.RegisterRoutes(mux)
	}
}

func (g *PanelNavGroup) Slug(value string) *PanelNavGroup {
	g.NavigationSlugStr = routes.Slugify(value)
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
