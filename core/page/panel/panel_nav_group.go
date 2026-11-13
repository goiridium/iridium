package panel

import (
	"github.com/goiridium/iridium/core/context/ctxPanel"
	"github.com/goiridium/iridium/core/page/panel/IPanel"
	"github.com/goiridium/iridium/core/routes"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/network/wrapper"
	"github.com/iridiumgo/iridium-icons/icon"
)

// PanelNavGroup organizes panel pages beneath a navigation-only parent. The
// group scopes its child routes but does not register a route of its own.
type PanelNavGroup struct {
	*IPanel.PanelNavElement
	RoutePatternStr          string
	ChildrenArr              []IPanel.IPanelGroupChild
	NavigateToFirstChildBool bool
	accessChecks             []func(ctx *ctxPanel.PanelPage) bool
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

// CanAccess restricts the group, and every page beneath it, to the requests
// fn allows; the rest get the 403 access-denied error. Checks stack like
// middleware: each call adds one, and a request must also pass those of a
// parent group and the page's own CanAccess. The group leaves the sidebar
// when denied, or shows greyed out with ShowDeniedNavigation.
func (g *PanelNavGroup) CanAccess(fn func(ctx *ctxPanel.PanelPage) bool) *PanelNavGroup {
	g.AddAccessCheck(fn)
	g.accessChecks = append(g.accessChecks, fn)
	return g
}

// ShowDeniedNavigation shows the group greyed out and not clickable in the
// sidebar when its CanAccess refuses the request, where it would be left out.
func (g *PanelNavGroup) ShowDeniedNavigation(on ...bool) *PanelNavGroup {
	g.ShowDeniedNavigationBool = len(on) == 0 || on[0]
	return g
}

// RegisterRoutes registers every child of the group on mux.
func (g *PanelNavGroup) RegisterRoutes(mux wrapper.IMux) {
	if len(g.accessChecks) > 0 {
		mux = mux.WithMiddleware(IPanel.AccessMiddleware(g.accessChecks...))
	}
	for _, child := range g.ChildrenArr {
		child.RegisterRoutes(mux)
	}
}

// RegisterTieredRoutes registers each page beneath the group on the tier of
// the panel's stack its SkipAuth and SkipPanel ask for. The panel uses it.
func (g *PanelNavGroup) RegisterTieredRoutes(stack *wrapper.PanelMuxStack) {
	if len(g.accessChecks) > 0 {
		stack = stack.WithMiddleware(IPanel.AccessMiddleware(g.accessChecks...))
	}
	for _, child := range g.ChildrenArr {
		switch item := child.(type) {
		case IPanel.IPanelPage:
			item.RegisterRoutes(stack.MuxFor(item))
		case wrapper.TieredRegisterer:
			item.RegisterTieredRoutes(stack)
		default:
			child.RegisterRoutes(stack.Auth)
		}
	}
}

func (g *PanelNavGroup) Slug(value string) *PanelNavGroup {
	g.RoutePatternStr = routes.Slugify(value)
	g.NavigationSlugStr = g.RoutePatternStr
	return g
}

func (g *PanelNavGroup) NavigationLabel(value string) *PanelNavGroup {
	tools.SetFieldValue(&g.NavigationLabelStr, value)
	return g
}

func (g *PanelNavGroup) NavigationTooltip(value string) *PanelNavGroup {
	g.SetNavigationTooltip(value)
	return g
}

func (g *PanelNavGroup) NavigationGroup(value string) *PanelNavGroup {
	tools.SetFieldValue(&g.NavigationGroupStr, value)
	return g
}

func (g *PanelNavGroup) NavigationIcon(value *icon.Icon) *PanelNavGroup {
	tools.SetFieldValue(&g.NavigationIconObj, value)
	return g
}

func (g *PanelNavGroup) NavigationOrder(value int) *PanelNavGroup {
	tools.SetFieldValue(&g.NavigationOrderInt, value)
	return g
}

func (g *PanelNavGroup) NavigationHidden(on ...bool) *PanelNavGroup {
	tools.SetFieldValue(&g.NavigationVisibleBool, len(on) > 0 && !on[0])
	return g
}

// NavigationLabelFn is a callback alias for NavigationLabel. It is evaluated
// each time the navigation bar is (re)built for a request, e.g. on a full page
// load or an explicit navigation refresh swap.
func (g *PanelNavGroup) NavigationLabelFn(fn func(ctx *ctxPanel.PanelPage) string) *PanelNavGroup {
	tools.SetFieldValue(&g.NavigationLabelStr, fn)
	return g
}

// NavigationTooltipFn is a callback alias for NavigationTooltip.
func (g *PanelNavGroup) NavigationTooltipFn(fn func(ctx *ctxPanel.PanelPage) string) *PanelNavGroup {
	tools.SetFieldValue(&g.NavigationTooltipStr, fn)
	return g
}

// NavigationGroupFn is a callback alias for NavigationGroup.
func (g *PanelNavGroup) NavigationGroupFn(fn func(ctx *ctxPanel.PanelPage) string) *PanelNavGroup {
	tools.SetFieldValue(&g.NavigationGroupStr, fn)
	return g
}

// NavigationIconFn is a callback alias for NavigationIcon.
func (g *PanelNavGroup) NavigationIconFn(fn func(ctx *ctxPanel.PanelPage) *icon.Icon) *PanelNavGroup {
	tools.SetFieldValue(&g.NavigationIconObj, fn)
	return g
}

// NavigationOrderFn is a callback alias for NavigationOrder.
func (g *PanelNavGroup) NavigationOrderFn(fn func(ctx *ctxPanel.PanelPage) int) *PanelNavGroup {
	tools.SetFieldValue(&g.NavigationOrderInt, fn)
	return g
}

// NavigationHiddenFn is a callback alias for NavigationHidden.
func (g *PanelNavGroup) NavigationHiddenFn(fn func(ctx *ctxPanel.PanelPage) bool) *PanelNavGroup {
	tools.SetFieldValue(&g.NavigationVisibleBool, func(ctx *ctxPanel.PanelPage) bool { return !fn(ctx) })
	return g
}

// NavigationVisible explicitly shows this group in the sidebar. Visible is the default.
func (g *PanelNavGroup) NavigationVisible(on ...bool) *PanelNavGroup {
	tools.SetFieldValue(&g.NavigationVisibleBool, len(on) == 0 || on[0])
	return g
}

// NavigationVisibleFn is a callback alias for NavigationVisible, evaluated per request.
func (g *PanelNavGroup) NavigationVisibleFn(fn func(ctx *ctxPanel.PanelPage) bool) *PanelNavGroup {
	tools.SetFieldValue(&g.NavigationVisibleBool, fn)
	return g
}

// NavigateToFirstChild makes the group label link to its first visible page in
// navigation order. The chevron remains available for expanding the group.
func (g *PanelNavGroup) NavigateToFirstChild(on ...bool) *PanelNavGroup {
	g.NavigateToFirstChildBool = len(on) == 0 || on[0]
	return g
}

func (g *PanelNavGroup) ShouldNavigateToFirstChild() bool {
	return g.NavigateToFirstChildBool
}
