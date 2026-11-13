package resource

import (
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/action/traits"
	"github.com/goiridium/iridium/core/context/ctxPanel"
	"github.com/goiridium/iridium/core/page/panel/IPanel"
	"github.com/goiridium/iridium/core/routes"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/network/wrapper"
	"github.com/iridiumgo/iridium-icons/icon"
)

// BaseResource groups the pages of one model under a slug and a sidebar
// entry. Each page's table or form has its own driver.
type BaseResource[T core.Model] struct {
	*IPanel.PanelNavElement
	*traits.Actionable
	name     string
	slug     string
	icon     *icon.Icon
	subPages []IPanel.IPanelPage
	// accessChecks guard every page of the resource (CanAccess).
	accessChecks []func(ctx *ctxPanel.PanelPage) bool
}

// New starts a resource named name for the model T: a group of its pages.
func New[T core.Model](name string) *BaseResource[T] {
	slug := routes.Slugify(name)

	return &BaseResource[T]{
		name:            name,
		slug:            slug,
		PanelNavElement: IPanel.NewPanelNavElement(name, slug),
		Actionable:      traits.NewActionable(),
	}
}

func (r *BaseResource[T]) GetSubPages() []IPanel.IPanelPage {
	return r.subPages
}

func (r *BaseResource[T]) GetNavigationDestination() string {
	if len(r.subPages) > 0 {
		return routes.Join(r.slug, r.subPages[0].GetRoutePattern())
	}
	return r.GetSlug()
}

func (r *BaseResource[T]) IsPanelResource() {}

func (r *BaseResource[T]) GetName() string     { return r.name }
func (r *BaseResource[T]) GetSlug() string     { return r.slug }
func (r *BaseResource[T]) GetIcon() *icon.Icon { return r.icon }

// Pages replaces the resource's sub-pages, which live underneath this
// resource's slug in the URL tree (e.g. a custom "/admin/user/analytics" hung
// off the User resource). The resource's slug is prefixed onto each sub-page's
// slug automatically, and actions defined on the sub-page are wired into the
// resource's action tree with the same prefix.
func (r *BaseResource[T]) Pages(pages ...IPanel.IPanelPage) *BaseResource[T] {
	r.subPages = pages
	r.NavigationChildren = make([]IPanel.IPanelNavElement, 0, len(pages))
	for _, page := range pages {
		r.NavigationChildren = append(r.NavigationChildren, page)
	}
	return r
}

// CanAccess restricts the resource, and every page of it, to the requests fn
// allows; the rest get the 403 access-denied error. Checks stack like
// middleware: each call adds one, and a request must also pass the page's
// own CanAccess. The resource leaves the sidebar when denied, or shows
// greyed out with ShowDeniedNavigation.
func (r *BaseResource[T]) CanAccess(fn func(ctx *ctxPanel.PanelPage) bool) *BaseResource[T] {
	r.AddAccessCheck(fn)
	r.accessChecks = append(r.accessChecks, fn)
	return r
}

// ShowDeniedNavigation shows the resource greyed out and not clickable in
// the sidebar when its CanAccess refuses the request, where it would be left
// out.
func (r *BaseResource[T]) ShowDeniedNavigation(on ...bool) *BaseResource[T] {
	r.ShowDeniedNavigationBool = len(on) == 0 || on[0]
	return r
}

// RegisterRoutes registers every page of the resource on mux.
func (r *BaseResource[T]) RegisterRoutes(mux wrapper.IMux) {
	if len(r.accessChecks) > 0 {
		mux = mux.WithMiddleware(IPanel.AccessMiddleware(r.accessChecks...))
	}
	for _, p := range r.GetSubPages() {
		p.CompileRoute(r.slug)
		p.RegisterRoutes(mux)
	}
}

// RegisterTieredRoutes registers each page of the resource on the tier of
// the panel's stack its SkipAuth and SkipPanel ask for. The panel uses it.
func (r *BaseResource[T]) RegisterTieredRoutes(stack *wrapper.PanelMuxStack) {
	if len(r.accessChecks) > 0 {
		stack = stack.WithMiddleware(IPanel.AccessMiddleware(r.accessChecks...))
	}
	for _, p := range r.GetSubPages() {
		p.CompileRoute(r.slug)
		p.RegisterRoutes(stack.MuxFor(p))
	}
}

// Slug overrides the URL path segment for this resource.  By default the
// slug is derived from the resource name (Slugify), so "User Accounts"
// becomes "user-accounts".  Set this when you want stable URLs that don't
// follow the name (e.g. a public-facing /admin/users that you don't want
// to break if the display name later changes).
func (r *BaseResource[T]) Slug(slug string) *BaseResource[T] {
	r.slug = slug
	r.PanelNavElement.NavigationSlugStr = slug
	return r
}

// NavHidden suppresses this resource from the sidebar entirely.
// Useful for resources that exist only as click-through targets (e.g. a
// detail page reached from another resource's row action) where having
// them in the navbar would be noise.
func (r *BaseResource[T]) NavHidden(on ...bool) *BaseResource[T] {
	tools.SetFieldValue(&r.PanelNavElement.NavigationVisibleBool, len(on) > 0 && !on[0])
	return r
}

// NavHiddenFn is a callback alias for NavHidden. It is evaluated
// each time the navigation bar is (re)built for a request, e.g. on a full page
// load or an explicit navigation refresh swap.
func (r *BaseResource[T]) NavHiddenFn(fn func(ctx *ctxPanel.PanelPage) bool) *BaseResource[T] {
	tools.SetFieldValue(&r.PanelNavElement.NavigationVisibleBool, func(ctx *ctxPanel.PanelPage) bool { return !fn(ctx) })
	return r
}

// NavVisible explicitly shows this resource in the sidebar. Visible is
// the default; use this to override a shared base resource that hid it.
func (r *BaseResource[T]) NavVisible(on ...bool) *BaseResource[T] {
	tools.SetFieldValue(&r.PanelNavElement.NavigationVisibleBool, len(on) == 0 || on[0])
	return r
}

// NavVisibleFn is a callback alias for NavVisible, evaluated per request.
func (r *BaseResource[T]) NavVisibleFn(fn func(ctx *ctxPanel.PanelPage) bool) *BaseResource[T] {
	tools.SetFieldValue(&r.PanelNavElement.NavigationVisibleBool, fn)
	return r
}

// NavOrder sets the sort order among siblings in the sidebar.
// Lower numbers appear first. Entries without an order (IPanel.DefaultOrder,
// 1000) keep the order they were registered in, so set this when you want an
// arrangement that survives reordering of registration code.
func (r *BaseResource[T]) NavOrder(o int) *BaseResource[T] {
	tools.SetFieldValue(&r.PanelNavElement.NavigationOrderInt, o)
	return r
}

// NavOrderFn is a callback alias for NavOrder.
func (r *BaseResource[T]) NavOrderFn(fn func(ctx *ctxPanel.PanelPage) int) *BaseResource[T] {
	tools.SetFieldValue(&r.PanelNavElement.NavigationOrderInt, fn)
	return r
}

// NavGroup buckets this resource under a labelled section in the
// sidebar (e.g. "Resources", "Settings", "Reports").  Resources sharing
// the same group string appear together under one heading.  Empty group
// = top-level (no heading).
func (r *BaseResource[T]) NavGroup(group string) *BaseResource[T] {
	tools.SetFieldValue(&r.PanelNavElement.NavigationGroupStr, group)
	return r
}

// NavGroupFn is a callback alias for NavGroup.
func (r *BaseResource[T]) NavGroupFn(fn func(ctx *ctxPanel.PanelPage) string) *BaseResource[T] {
	tools.SetFieldValue(&r.PanelNavElement.NavigationGroupStr, fn)
	return r
}

// NavIcon sets the leading icon shown next to this resource's
// label in the sidebar.  Use a value from the iridium-icons package
// (e.g. icons.Briefcase).
func (r *BaseResource[T]) NavIcon(icon *icon.Icon) *BaseResource[T] {
	r.icon = icon
	tools.SetFieldValue(&r.PanelNavElement.NavigationIconObj, icon)
	return r
}

// NavIconFn is a callback alias for NavIcon.
func (r *BaseResource[T]) NavIconFn(fn func(ctx *ctxPanel.PanelPage) *icon.Icon) *BaseResource[T] {
	tools.SetFieldValue(&r.PanelNavElement.NavigationIconObj, fn)
	return r
}

// NavLabel overrides the text shown for this resource in the
// sidebar.  By default the label tracks the resource name; set this
// when you want the URL/code name to differ from what the user sees
// (e.g. internal name "User" → label "Team Members").
func (r *BaseResource[T]) NavLabel(label string) *BaseResource[T] {
	tools.SetFieldValue(&r.PanelNavElement.NavigationLabelStr, label)
	return r
}

// NavLabelFn is a callback alias for NavLabel.
func (r *BaseResource[T]) NavLabelFn(fn func(ctx *ctxPanel.PanelPage) string) *BaseResource[T] {
	tools.SetFieldValue(&r.PanelNavElement.NavigationLabelStr, fn)
	return r
}

// NavTooltip shows supporting text when the navigation item is hovered.
func (r *BaseResource[T]) NavTooltip(tooltip string) *BaseResource[T] {
	r.PanelNavElement.SetNavigationTooltip(tooltip)
	return r
}

// NavTooltipFn is a callback alias for NavTooltip.
func (r *BaseResource[T]) NavTooltipFn(fn func(ctx *ctxPanel.PanelPage) string) *BaseResource[T] {
	tools.SetFieldValue(&r.PanelNavElement.NavigationTooltipStr, fn)
	return r
}
