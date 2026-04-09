package navigation

import (
	"sort"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/layout/menu"
	"github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

type NavBar struct {
	URLPrefix             string
	Links                 []*NavLinkGroup
	UserMenuObj           *menu.MenuConcrete
	HeaderTemplComponents []templ.Component
	HeaderActionsArr      []actions.IActionConcrete
	NavTopMenu            NavTopMenu
}

func NewNavBar(prefix string,
	navElements []IPanel.IPanelNavElement,
	userMenu *menu.MenuConcrete,
	actions []actions.IActionConcrete,
	templComponents []templ.Component,
	navTopMenu NavTopMenu,
) *NavBar {
	links := make([]*NavLinkGroup, 0)
	for _, navEle := range navElements {
		if navEle != nil && navEle.IsVisible() {
			grp := NewNavLinkGroup(prefix, navEle)
			links = append(links, grp)
		}
	}

	navBar := &NavBar{
		URLPrefix:             prefix,
		Links:                 links,
		UserMenuObj:           userMenu,
		HeaderTemplComponents: templComponents,
		HeaderActionsArr:      actions,
		NavTopMenu:            navTopMenu,
	}
	navBar.Sort()
	return navBar
}

func (nb *NavBar) GroupedLinks() *collections.OrderedMap[string, []*NavLinkGroup] {
	om := collections.NewOrderedMap[string, []*NavLinkGroup]()
	for _, g := range nb.Links {
		if existing, ok := om.Get(g.Group); ok {
			existing = append(existing, g)
			om.Set(g.Group, existing)
		} else {
			om.Set(g.Group, []*NavLinkGroup{g})
		}
	}
	return om
}

func (nb *NavBar) Sort() {
	// Sort groups
	sort.Slice(
		nb.Links, func(i, j int) bool {
			return nb.Links[i].Order < nb.Links[j].Order
		},
	)

	// Sort sublinks inside each group
	for i := range nb.Links {
		sort.Slice(
			nb.Links[i].SubLinks, func(a, b int) bool {
				return nb.Links[i].SubLinks[a].Order < nb.Links[i].SubLinks[b].Order
			},
		)
	}
}

func (nc *NavBar) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.NavBar, nc)
}
