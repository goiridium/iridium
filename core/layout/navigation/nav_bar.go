package navigation

import (
	"slices"
	"sort"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/layout/menu"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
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
	// RouteParams names the route values ({team}) the sidebar's visible links
	// are filled from, sorted. The browser rebuilds the sidebar when the page
	// shown changes one of them.
	RouteParams []string
	// RouteToken is the signed copy of the page's route values the sidebar's
	// refresh sends back, set by the panel when RouteParams isn't empty.
	RouteToken string
	// ModernSidebar is set for the panel's modern sidebar style: the sidebar
	// then carries the top bar's controls and the button that pins it open.
	ModernSidebar bool
	// HideCollapser is the panel's HideCollapser, which also removes the
	// modern sidebar's pin button.
	HideCollapser bool
	// PriorityHeaderActions are the header actions kept in sight (Priority):
	// the modern sidebar shows them as entries above the user menu instead
	// of in its bottom row. HeaderActionsArr still holds them, for the top
	// bar.
	PriorityHeaderActions []actions.IActionConcrete
	// PersistedNotificationEntry is the notification bell as one of those
	// entries, which the modern sidebar shows in place of the trigger.
	PersistedNotificationEntry templ.Component
}

// SidebarRowActions returns the header actions for the modern sidebar's
// bottom row: those not kept in sight as entries.
func (nb *NavBar) SidebarRowActions() []actions.IActionConcrete {
	if len(nb.PriorityHeaderActions) == 0 {
		return nb.HeaderActionsArr
	}
	row := make([]actions.IActionConcrete, 0, len(nb.HeaderActionsArr))
	for _, action := range nb.HeaderActionsArr {
		if !slices.Contains(nb.PriorityHeaderActions, action) {
			row = append(row, action)
		}
	}
	return row
}

// NewNavBar preserves the original static-construction API. Use
// NewNavBarWithContext when request-aware metadata must be evaluated.
func NewNavBar(prefix string,
	navElements []pages.IPanelNavElement,
	userMenu *menu.MenuConcrete,
	actions []actions.IActionConcrete,
	templComponents []templ.Component,
	persistedNotificationTrigger templ.Component,
	navTopMenu NavTopMenu,
	groupOrder map[string]int,
) *NavBar {
	return newNavBar(prefix, navElements, nil, userMenu, actions, templComponents, persistedNotificationTrigger, navTopMenu, groupOrder)
}

// NewNavBarWithContext builds the sidebar tree for a specific request, so
// per-request navigation metadata (labels, icons, visibility, Authorize locks)
// is evaluated via the provided panel page context. Every request-aware build
// happens inside a request (full page loads and the nav-refresh fragment).
func NewNavBarWithContext(prefix string,
	navElements []pages.IPanelNavElement,
	ctx *ctxpanel.PanelPage,
	userMenu *menu.MenuConcrete,
	actions []actions.IActionConcrete,
	templComponents []templ.Component,
	persistedNotificationTrigger templ.Component,
	navTopMenu NavTopMenu,
	groupOrder map[string]int,
) *NavBar {
	return newNavBar(prefix, navElements, ctx, userMenu, actions, templComponents, persistedNotificationTrigger, navTopMenu, groupOrder)
}

// newNavBar is the shared implementation of NewNavBar. The ctx is threaded
// through the whole tree so every element's per-request metadata is resolved
// once.
func newNavBar(prefix string,
	navElements []pages.IPanelNavElement,
	ctx *ctxpanel.PanelPage,
	userMenu *menu.MenuConcrete,
	actions []actions.IActionConcrete,
	templComponents []templ.Component,
	persistedNotificationTrigger templ.Component,
	navTopMenu NavTopMenu,
	groupOrder map[string]int,
) *NavBar {
	// Every nav build goes through here, so this is the guaranteed place to
	// register the nav element resolvers — including panels that never
	// construct a page (e.g. resource- or group-only panels).
	pages.RegisterNavResolvers()

	links := make([]*NavLinkGroup, 0)
	var routeParams []string
	for _, navEle := range navElements {
		if navEle == nil {
			continue
		}
		concrete := pages.ResolveNavElementConcrete(navEle, ctx)
		if !concrete.Visible {
			continue
		}
		grp := newNavLinkGroupWithConcrete(prefix, navEle, 0, ctx, concrete)
		routeParams = append(routeParams, grp.routeParams...)
		// Locked (access-denied) elements stay visible as greyed-out
		// entries; only elements that are neither navigable nor locked
		// and carry no children are dropped.
		if !grp.Link.Navigable && !grp.Link.Locked && !grp.HasSubLinks() {
			continue
		}
		links = append(links, grp)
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
		RouteParams:                  slices.Compact(slices.Sorted(slices.Values(routeParams))),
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
	sort.SliceStable(
		nb.Links, func(i, j int) bool {
			return navLinkGroupLess(nb.Links[i], nb.Links[j])
		},
	)

	// Recursively sort each group's descendants by Order.
	for i := range nb.Links {
		nb.Links[i].Sort()
	}
}

func (nc *NavBar) Component() templ.Component {
	return registry.MustResolveTypedView(viewname.NavBar, nc)
}
