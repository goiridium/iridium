package pages

import (
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/routes"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/network/wrapper"
)

// PanelNavGroup organizes panel pages beneath a navigation-only parent. The
// group scopes its child routes but does not register a route of its own.
type PanelNavGroup struct {
	*PanelNavElement
	RoutePatternStr          string
	ChildrenArr              []IPanelGroupChild
	NavigateToFirstChildBool bool
	accessChecks             []func(ctx *ctxpanel.PanelPage) (auth.Response, error)
}

func NewPanelNavGroup(name string) *PanelNavGroup {
	group := &PanelNavGroup{
		PanelNavElement: NewPanelNavElement(name, routes.Slugify(name)),
		RoutePatternStr: routes.Slugify(name),
	}
	group.Navigable = false
	return group
}

func (g *PanelNavGroup) IsPanelGroupChild() {}

// Children replaces the pages, links, and navigation groups beneath this
// group. Direct page children share a page-tab strip; nested groups own their
// own tab sets.
func (g *PanelNavGroup) Children(children ...IPanelGroupChild) *PanelNavGroup {
	for _, child := range g.ChildrenArr {
		if page, ok := child.(IPanelPage); ok {
			page.SetPageTabs(nil)
		}
	}

	directPages := make([]IPanelPage, 0, len(children))
	g.NavigationChildren = make([]IPanelNavElement, 0, len(children))
	for _, child := range children {
		g.NavigationChildren = append(g.NavigationChildren, child)
		if page, ok := child.(IPanelPage); ok {
			directPages = append(directPages, page)
		}
	}

	var tabs []IPanelPageTab
	if len(directPages) > 1 {
		tabs = make([]IPanelPageTab, 0, len(directPages))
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

func nestGroupChildUnder(parentSlug string, child IPanelGroupChild) {
	switch item := child.(type) {
	case IPanelPage:
		item.CompileRoute(parentSlug)
	case IPanelNavGroup:
		item.NestUnder(parentSlug)
	}
}

// Authorize restricts the group, and every page beneath it, to the requests
// fn allows; the rest are answered with the denial, 403 unless it says
// otherwise (auth.DenyAsNotFound, auth.DenyWithStatus). Checks stack like
// middleware: each call adds one, and a request must also pass those of a
// parent group and the page's own. The group leaves the sidebar when
// denied, or shows greyed out with NavShowDenied unless it is denied as not
// found.
// A check that returns an error fails the request: a route it guards is
// answered with the error, and the sidebar or page that shows the entry
// fails rather than show it.
func (g *PanelNavGroup) Authorize(fn func(ctx *ctxpanel.PanelPage) (auth.Response, error)) *PanelNavGroup {
	fn = authorizeCheck(fn)
	g.AddAccessCheck(fn)
	g.accessChecks = append(g.accessChecks, fn)
	return g
}

// NavShowDenied shows the group greyed out and not clickable in the
// sidebar when its Authorize refuses the request, where it would be left out.
func (g *PanelNavGroup) NavShowDenied(on ...bool) *PanelNavGroup {
	g.ShowDeniedNavigationBool = len(on) == 0 || on[0]
	return g
}

// RegisterRoutes registers every child of the group on mux.
func (g *PanelNavGroup) RegisterRoutes(mux wrapper.IMux) {
	if len(g.accessChecks) > 0 {
		mux = mux.WithMiddleware(AccessMiddleware(g.accessChecks...))
	}
	for _, child := range g.ChildrenArr {
		child.RegisterRoutes(mux)
	}
}

// RegisterTieredRoutes registers each page beneath the group on the tier of
// the panel's stack its SkipAuth and SkipPanel ask for. The panel uses it.
func (g *PanelNavGroup) RegisterTieredRoutes(stack *wrapper.PanelMuxStack) {
	if len(g.accessChecks) > 0 {
		stack = stack.WithMiddleware(AccessMiddleware(g.accessChecks...))
	}
	for _, child := range g.ChildrenArr {
		switch item := child.(type) {
		case IPanelPage:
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

func (g *PanelNavGroup) NavLabel(value string) *PanelNavGroup {
	tools.SetFieldValue(&g.NavigationLabelStr, value)
	return g
}

func (g *PanelNavGroup) NavTooltip(value string) *PanelNavGroup {
	g.SetNavigationTooltip(value)
	return g
}

func (g *PanelNavGroup) NavGroup(value string) *PanelNavGroup {
	tools.SetFieldValue(&g.NavigationGroupStr, value)
	return g
}

func (g *PanelNavGroup) NavIcon(value *icon.Icon) *PanelNavGroup {
	tools.SetFieldValue(&g.NavigationIconObj, value)
	return g
}

func (g *PanelNavGroup) NavOrder(value int) *PanelNavGroup {
	tools.SetFieldValue(&g.NavigationOrderInt, value)
	return g
}

func (g *PanelNavGroup) NavHidden(on ...bool) *PanelNavGroup {
	tools.SetFieldValue(&g.NavigationVisibleBool, len(on) > 0 && !on[0])
	return g
}

// NavLabelFn is a callback alias for NavLabel. It is evaluated
// each time the navigation bar is (re)built for a request, e.g. on a full page
// load or an explicit navigation refresh swap.
func (g *PanelNavGroup) NavLabelFn(fn func(ctx *ctxpanel.PanelPage) (string, error)) *PanelNavGroup {
	tools.SetFieldValue(&g.NavigationLabelStr, fn)
	return g
}

// NavTooltipFn is a callback alias for NavTooltip.
func (g *PanelNavGroup) NavTooltipFn(fn func(ctx *ctxpanel.PanelPage) (string, error)) *PanelNavGroup {
	tools.SetFieldValue(&g.NavigationTooltipStr, fn)
	return g
}

// NavGroupFn is a callback alias for NavGroup.
func (g *PanelNavGroup) NavGroupFn(fn func(ctx *ctxpanel.PanelPage) (string, error)) *PanelNavGroup {
	tools.SetFieldValue(&g.NavigationGroupStr, fn)
	return g
}

// NavIconFn is a callback alias for NavIcon.
func (g *PanelNavGroup) NavIconFn(fn func(ctx *ctxpanel.PanelPage) (*icon.Icon, error)) *PanelNavGroup {
	tools.SetFieldValue(&g.NavigationIconObj, fn)
	return g
}

// NavOrderFn is a callback alias for NavOrder.
func (g *PanelNavGroup) NavOrderFn(fn func(ctx *ctxpanel.PanelPage) (int, error)) *PanelNavGroup {
	tools.SetFieldValue(&g.NavigationOrderInt, fn)
	return g
}

// NavHiddenFn is a callback alias for NavHidden.
func (g *PanelNavGroup) NavHiddenFn(fn func(ctx *ctxpanel.PanelPage) (bool, error)) *PanelNavGroup {
	tools.SetFieldValue(&g.NavigationVisibleBool, tools.NotFn(fn))
	return g
}

// NavVisible explicitly shows this group in the sidebar. Visible is the default.
func (g *PanelNavGroup) NavVisible(on ...bool) *PanelNavGroup {
	tools.SetFieldValue(&g.NavigationVisibleBool, len(on) == 0 || on[0])
	return g
}

// NavVisibleFn is a callback alias for NavVisible, evaluated per request.
func (g *PanelNavGroup) NavVisibleFn(fn func(ctx *ctxpanel.PanelPage) (bool, error)) *PanelNavGroup {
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
