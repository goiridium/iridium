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

// NavigationHidden suppresses this resource from the sidebar entirely.
// Useful for resources that exist only as click-through targets (e.g. a
// detail page reached from another resource's row action) where having
// them in the navbar would be noise.
func (r *BaseResource[T]) NavigationHidden(on ...bool) *BaseResource[T] {
	tools.SetFieldValue(&r.PanelNavElement.NavigationVisibleBool, len(on) > 0 && !on[0])
	return r
}

// NavigationHiddenFn is a callback alias for NavigationHidden. It is evaluated
// each time the navigation bar is (re)built for a request, e.g. on a full page
// load or an explicit navigation refresh swap.
func (r *BaseResource[T]) NavigationHiddenFn(fn func(ctx *ctxPanel.PanelPage) bool) *BaseResource[T] {
	tools.SetFieldValue(&r.PanelNavElement.NavigationVisibleBool, func(ctx *ctxPanel.PanelPage) bool { return !fn(ctx) })
	return r
}

// NavigationVisible explicitly shows this resource in the sidebar. Visible is
// the default; use this to override a shared base resource that hid it.
func (r *BaseResource[T]) NavigationVisible(on ...bool) *BaseResource[T] {
	tools.SetFieldValue(&r.PanelNavElement.NavigationVisibleBool, len(on) == 0 || on[0])
	return r
}

// NavigationVisibleFn is a callback alias for NavigationVisible, evaluated per request.
func (r *BaseResource[T]) NavigationVisibleFn(fn func(ctx *ctxPanel.PanelPage) bool) *BaseResource[T] {
	tools.SetFieldValue(&r.PanelNavElement.NavigationVisibleBool, fn)
	return r
}

// NavigationOrder sets the sort order among siblings in the sidebar.
// Lower numbers appear first. Entries without an order (IPanel.DefaultOrder,
// 1000) keep the order they were registered in, so set this when you want an
// arrangement that survives reordering of registration code.
func (r *BaseResource[T]) NavigationOrder(o int) *BaseResource[T] {
	tools.SetFieldValue(&r.PanelNavElement.NavigationOrderInt, o)
	return r
}

// NavigationOrderFn is a callback alias for NavigationOrder.
func (r *BaseResource[T]) NavigationOrderFn(fn func(ctx *ctxPanel.PanelPage) int) *BaseResource[T] {
	tools.SetFieldValue(&r.PanelNavElement.NavigationOrderInt, fn)
	return r
}

// NavigationGroup buckets this resource under a labelled section in the
// sidebar (e.g. "Resources", "Settings", "Reports").  Resources sharing
// the same group string appear together under one heading.  Empty group
// = top-level (no heading).
func (r *BaseResource[T]) NavigationGroup(group string) *BaseResource[T] {
	tools.SetFieldValue(&r.PanelNavElement.NavigationGroupStr, group)
	return r
}

// NavigationGroupFn is a callback alias for NavigationGroup.
func (r *BaseResource[T]) NavigationGroupFn(fn func(ctx *ctxPanel.PanelPage) string) *BaseResource[T] {
	tools.SetFieldValue(&r.PanelNavElement.NavigationGroupStr, fn)
	return r
}

// NavigationIcon sets the leading icon shown next to this resource's
// label in the sidebar.  Use a value from the iridium-icons package
// (e.g. icons.Briefcase).
func (r *BaseResource[T]) NavigationIcon(icon *icon.Icon) *BaseResource[T] {
	r.icon = icon
	tools.SetFieldValue(&r.PanelNavElement.NavigationIconObj, icon)
	return r
}

// NavigationIconFn is a callback alias for NavigationIcon.
func (r *BaseResource[T]) NavigationIconFn(fn func(ctx *ctxPanel.PanelPage) *icon.Icon) *BaseResource[T] {
	tools.SetFieldValue(&r.PanelNavElement.NavigationIconObj, fn)
	return r
}

// NavigationLabel overrides the text shown for this resource in the
// sidebar.  By default the label tracks the resource name; set this
// when you want the URL/code name to differ from what the user sees
// (e.g. internal name "User" → label "Team Members").
func (r *BaseResource[T]) NavigationLabel(label string) *BaseResource[T] {
	tools.SetFieldValue(&r.PanelNavElement.NavigationLabelStr, label)
	return r
}

// NavigationLabelFn is a callback alias for NavigationLabel.
func (r *BaseResource[T]) NavigationLabelFn(fn func(ctx *ctxPanel.PanelPage) string) *BaseResource[T] {
	tools.SetFieldValue(&r.PanelNavElement.NavigationLabelStr, fn)
	return r
}

// NavigationTooltip shows supporting text when the navigation item is hovered.
func (r *BaseResource[T]) NavigationTooltip(tooltip string) *BaseResource[T] {
	r.PanelNavElement.SetNavigationTooltip(tooltip)
	return r
}

// NavigationTooltipFn is a callback alias for NavigationTooltip.
func (r *BaseResource[T]) NavigationTooltipFn(fn func(ctx *ctxPanel.PanelPage) string) *BaseResource[T] {
	tools.SetFieldValue(&r.PanelNavElement.NavigationTooltipStr, fn)
	return r
}
