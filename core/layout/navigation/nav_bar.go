package navigation

import (
	"sort"

	"github.com/a-h/templ"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/views"
	"github.com/asosick/iridium/core/collections"
	"github.com/asosick/iridium/core/util"
)

type NavBar struct {
	URLPrefix string
	Links     []*NavLinkGroup
}

func NewNavBar(prefix string, navElements []INavigationGroup) *NavBar {
	links := make([]*NavLinkGroup, 0)
	for _, navEle := range navElements {
		links = append(links, NewNavLinkGroup(prefix, navEle))
	}

	navBar := &NavBar{
		URLPrefix: prefix,
		Links:     links,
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
	return util.UnwrapComponent(bootstrap.ResolveTypedView[NavBar](views.NavBar, nc))
}
