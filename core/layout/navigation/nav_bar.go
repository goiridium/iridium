package navigation

import (
	"sort"
	"strings"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/layout/menu"
	"github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

type NavBar struct {
	URLPrefix                    string
	Links                        []*NavLinkGroup
	UserMenuObj                  *menu.MenuConcrete
	HeaderTemplComponents        []templ.Component
	PersistedNotificationTrigger templ.Component
	HeaderActionsArr             []actions.IActionConcrete
	NavTopMenu                   NavTopMenu
	// GroupOrder optionally pins the display order of sidebar groups by name.
	// Lower values sort first; unspecified groups default to 0 and (via a
	// stable sort) keep their natural insertion order. An empty map leaves
	// ordering unchanged.
	GroupOrder map[string]int
}

func NewNavBar(prefix string,
	navElements []IPanel.IPanelNavElement,
	userMenu *menu.MenuConcrete,
	actions []actions.IActionConcrete,
	templComponents []templ.Component,
	persistedNotificationTrigger templ.Component,
	navTopMenu NavTopMenu,
	groupOrder map[string]int,
) *NavBar {
	links := make([]*NavLinkGroup, 0)
	for _, navEle := range navElements {
		if navEle != nil && navEle.IsNavigationVisible() {
			grp := NewNavLinkGroup(prefix, navEle)
			if !grp.Link.Navigable && !grp.HasSubLinks() {
				continue
			}
			links = append(links, grp)
		}
	}

	navBar := &NavBar{
		URLPrefix:                    prefix,
		Links:                        links,
		UserMenuObj:                  userMenu,
		HeaderTemplComponents:        templComponents,
		PersistedNotificationTrigger: persistedNotificationTrigger,
		HeaderActionsArr:             actions,
		NavTopMenu:                   navTopMenu,
		GroupOrder:                   groupOrder,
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

	// No explicit ordering requested: preserve insertion order, which already
	// follows each link's Order via Sort().
	if len(nb.GroupOrder) == 0 {
		return om
	}

	// Re-emit groups ordered by the panel-provided GroupOrder. The sort is
	// stable, so groups sharing an order value (including the 0 default for
	// unspecified groups) keep their relative insertion order. Use negative
	// values to pull a group above the defaults, positive to push it below.
	items := om.Items()
	sort.SliceStable(items, func(a, b int) bool {
		return nb.GroupOrder[items[a].Key] < nb.GroupOrder[items[b].Key]
	})
	ordered := collections.NewOrderedMap[string, []*NavLinkGroup]()
	for _, pair := range items {
		ordered.Set(pair.Key, pair.Value)
	}
	return ordered
}

func (nb *NavBar) Sort() {
	// Sort groups
	sort.Slice(
		nb.Links, func(i, j int) bool {
			if nb.Links[i].Order != nb.Links[j].Order {
				return nb.Links[i].Order < nb.Links[j].Order
			}
			return strings.ToLower(nb.Links[i].Link.Name) < strings.ToLower(nb.Links[j].Link.Name)
		},
	)

	// Recursively sort each group's descendants by Order.
	for i := range nb.Links {
		nb.Links[i].Sort()
	}
}

func (nc *NavBar) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.NavBar, nc)
}
