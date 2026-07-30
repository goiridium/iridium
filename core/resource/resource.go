package resource

import (
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/page/panel/IPanel"
	"github.com/iridiumgo/iridium/core/routes"
	"github.com/iridiumgo/iridium/core/table"
	"github.com/iridiumgo/iridium/core/tools"
	"github.com/iridiumgo/iridium/network/wrapper"
)

// BaseResource bundles together all information required for a paritcular resource.
type BaseResource[T core.Model] struct {
	*IPanel.PanelNavElement
	*traits.Actionable
	name     string
	slug     string
	icon     *icon.Icon
	table    table.TableResolvable[T]
	form     form.FormDefinitionResolvable[T]
	driver   tools.Resolvable[*ctxDriver.Resolve, driver.IDriver[T]]
	subPages []IPanel.IPanelPage
}

func NewResource[T core.Model](name string) *BaseResource[T] {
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
		return r.subPages[0].GetSlug()
	}
	return r.GetSlug()
}

func (r *BaseResource[T]) IsPanelResource() {}

func (r *BaseResource[T]) GetName() string                           { return r.name }
func (r *BaseResource[T]) GetSlug() string                           { return r.slug }
func (r *BaseResource[T]) GetIcon() *icon.Icon                       { return r.icon }
func (r *BaseResource[T]) GetTable() table.TableResolvable[T]        { return r.table }
func (r *BaseResource[T]) GetForm() form.FormDefinitionResolvable[T] { return r.form }

// Pages registers sub-pages that live underneath this resource's slug in the
// URL tree (e.g. a custom "/admin/user/analytics" hung off the User resource).
// The resource's slug is prefixed onto each sub-page's slug automatically,
// and actions defined on the sub-page are wired into the resource's action
// tree with the same prefix.
func (r *BaseResource[T]) Pages(pages ...IPanel.IPanelPage) *BaseResource[T] {
	// Register sub pages with prefixed slugs
	for _, p := range pages {
		p.Slug(r.slug + p.GetSlug())
		r.Actionable.PrefixedSubActionable(r.slug, p.GetCarrier())
	}
	r.subPages = pages
	r.NavigationChildren = make([]IPanel.IPanelNavElement, 0, len(pages))
	for _, page := range pages {
		r.NavigationChildren = append(r.NavigationChildren, page)
	}
	return r
}

// Driver sets the persistence backend for this resource. The framework uses
// the driver for table listing, form load/save, and navigation badge counts.
// See driver.IDriver for the contract implementations must honour.
func (r *BaseResource[T]) Driver(d driver.IDriver[T]) *BaseResource[T] {
	r.driver = tools.Resolvable[*ctxDriver.Resolve, driver.IDriver[T]]{IsStatic: true, StaticValue: d}
	return r
}

// DriverFn is a callback alias for Driver
func (r *BaseResource[T]) DriverFn(fn func(ctx *ctxDriver.Resolve) driver.IDriver[T]) *BaseResource[T] {
	r.driver = tools.Resolvable[*ctxDriver.Resolve, driver.IDriver[T]]{IsStatic: false, Resolver: fn}
	return r
}

func (r *BaseResource[T]) GetDriver() tools.Resolvable[*ctxDriver.Resolve, driver.IDriver[T]] {
	return r.driver
}

func (r *BaseResource[T]) RegisterRoutes(mux wrapper.IMux) {
	for _, p := range r.GetSubPages() {
		p.RegisterRoutes(mux)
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
func (r *BaseResource[T]) NavigationHidden() *BaseResource[T] {
	r.PanelNavElement.NavigationVisibleBool = false
	return r
}

// NavigationOrder sets the sort order among siblings in the sidebar.
// Lower numbers appear first. Resources without an explicit order fall
// back to insertion order, so set this when you want a deterministic
// arrangement that survives reordering of registration code.
func (r *BaseResource[T]) NavigationOrder(o int) *BaseResource[T] {
	r.PanelNavElement.NavigationOrderInt = o
	return r
}

// NavigationGroup buckets this resource under a labelled section in the
// sidebar (e.g. "Resources", "Settings", "Reports").  Resources sharing
// the same group string appear together under one heading.  Empty group
// = top-level (no heading).
func (r *BaseResource[T]) NavigationGroup(group string) *BaseResource[T] {
	r.PanelNavElement.NavigationGroupStr = group
	return r
}

// NavigationIcon sets the leading icon shown next to this resource's
// label in the sidebar.  Use a value from the iridium-icons package
// (e.g. icons.Briefcase).
func (r *BaseResource[T]) NavigationIcon(icon *icon.Icon) *BaseResource[T] {
	r.icon = icon
	r.PanelNavElement.NavigationIconObj = icon
	return r
}

// NavigationLabel overrides the text shown for this resource in the
// sidebar.  By default the label tracks the resource name; set this
// when you want the URL/code name to differ from what the user sees
// (e.g. internal name "User" → label "Team Members").
func (r *BaseResource[T]) NavigationLabel(label string) *BaseResource[T] {
	r.PanelNavElement.NavigationLabelStr = label
	return r
}

// NavigationTooltip shows supporting text when the navigation item is hovered.
func (r *BaseResource[T]) NavigationTooltip(tooltip string) *BaseResource[T] {
	r.PanelNavElement.SetNavigationTooltip(tooltip)
	return r
}
