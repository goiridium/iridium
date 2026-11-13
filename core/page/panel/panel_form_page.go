package panel

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/context"
	"github.com/goiridium/iridium/core/context/ctxPanel"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/field/fieldUtil"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page/panel/IPanel"
	util2 "github.com/goiridium/iridium/core/page/util"
	"github.com/goiridium/iridium/core/routes"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/core/widget"
	"github.com/goiridium/iridium/network/wrapper"
	"github.com/iridiumgo/iridium-icons/icon"
)

type panelFormPageContext = *ctxPanel.PanelPage

// PanelFormPage is the shared backbone for form-shaped panel pages.
// Resources don't construct this directly; instead, end users build it
// through the operation-flavored variants the alias generator emits:
// CreatePage, EditPage, and ViewPage (see core/page/panel/IPanel and
// the generated aliases in iridium/resources/<resource>/<resource>_resource.go).
//
// Each variant pre-configures the form's lifecycle for its purpose
// (Create vs. Edit-on-existing-record vs. read-only View) but they all
// share the chrome, header actions, sub-page tabs and
// auth gates wired up here.
type PanelFormPage[T core.Model] struct {
	*FormPage[T]
	*PanelPageResolvable[panelFormPageContext]
	viewResolverFn func(w http.ResponseWriter, r *http.Request, form *form.FormConcrete) (templ.Component, error)
}

func NewPanelFormPage[T core.Model](name string, slug string, f *form.FormDefinitionResolvable[T]) *PanelFormPage[T] {
	registerFormPageResolvers[T]()
	slug = routes.Slugify(slug)
	return &PanelFormPage[T]{
		FormPage:            NewStandaloneFormPage[T](name, slug, f),
		PanelPageResolvable: NewPanelPage[panelFormPageContext](name, slug, f.Actionable),
	}
}

func (ptp *PanelFormPage[T]) RegisterRoutes(mux wrapper.IMux) {
	scopedMux := ptp.GetPageMux(mux)

	form.RegisterRoutes[T](ptp.Form, scopedMux)
	ptp.BasePage.RegisterRoutes(mux, ptp.GetComponent)
	ptp.RegisterWidgets(scopedMux, ptp.SlugStr)
	ptp.registerChildren(scopedMux)
	ptp.RegisterCarrier(scopedMux)
}

func (pfp *PanelFormPage[T]) GetComponent(w http.ResponseWriter, r *http.Request) (templ.Component, error) {
	return bootstrap.ResolveComponentFromResolvableWithRequest[*PanelFormPage[T], *PanelPageInstance, *ctxPanel.PanelPage](
		w, r, resolvers.FormPanelPageResolver, views.PanelPage, pfp,
	)
}

// View overrides the renderer for this form page entirely.  By default
// the form is rendered through the FormViewBase view (form chrome +
// fields).  Pass a custom function here when you want full control over
// the layout — e.g. wrapping the form in a multi-column dashboard, or
// inlining additional sections around it.  The provided FormConcrete is
// the fully-resolved form ready to be embedded in your component.
func (pfp *PanelFormPage[T]) View(fn func(w http.ResponseWriter, r *http.Request, f *form.FormConcrete) (templ.Component, error)) *PanelFormPage[T] {
	pfp.viewResolverFn = fn
	return pfp
}

// CanAccess installs an auth gate on this page.  fn returns true to
// allow the request through; false answers with the 403 access-denied
// error.  Useful
// for page-level authorization that's stricter than the panel's default
// auth middleware.  Each call adds a check: a request must pass every
// one.
// The predicate is also stored for the sidebar and the page tabs, which
// leave this page out when access is denied, or show it greyed out and not
// clickable with ShowDeniedNavigation (here or on the panel).
func (fp *PanelFormPage[T]) CanAccess(fn func(ctx *ctxPanel.PanelPage) bool) *PanelFormPage[T] {
	addNavigationAccessCheck(fp.PanelPageResolvable.PanelNavElement, fn)
	fp.AuthMiddleware(func(next http.Handler) http.Handler {
		return http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				if fn(&ctxPanel.PanelPage{
					Context: context.NewContext(r, w),
				}) {
					next.ServeHTTP(w, r)
					return
				}
				denyPageAccess(w, r)
				return
			},
		)
	})
	return fp
}

// ---------- Form pass-through setters ----------
//
// These setters tunnel through to the underlying FormResolvable so the
// page can be configured in one chain rather than having to reach for
// the form definition separately.

// SlugResolver overrides how the form's slug is parsed for incoming
// requests.  Most pages don't need this — the framework picks a
// reasonable default based on whether the slug contains "{id}".  Use
// this when your routes use a non-default ID parameter shape (e.g. a
// composite key, a slug instead of an int).
func (ptp *PanelFormPage[T]) SlugResolver(resolver routes.SlugResolverConfig) *PanelFormPage[T] {
	ptp.FormPage.Form.SlugResolver(resolver)
	return ptp
}

// Operation tags the form with one of the FormOperation values
// (Create / Edit / View). See more in the form.Operation function.
func (ptp *PanelFormPage[T]) Operation(operation string) *PanelFormPage[T] {
	ptp.FormPage.Form.FormDefinition.Operation(operation)
	return ptp
}

func (ptp *PanelFormPage[T]) Slug(slug string) {
	ptp.FormPage.Slug(slug)
	ptp.NavigationSlugStr = ptp.BasePage.SlugStr
}

// Route overrides the conventional route generated from the page name.
func (ptp *PanelFormPage[T]) Route(pattern string) *PanelFormPage[T] {
	ptp.Slug(pattern)
	return ptp
}

// CompileRoute mounts this page and its descendants beneath parent.
func (ptp *PanelFormPage[T]) CompileRoute(parent string) {
	fullRoute := ptp.BasePage.CompileRoute(parent)
	ptp.Form.SetSlug(fullRoute)
	ptp.NavigationSlugStr = fullRoute
	ptp.prefixCarrier(parent)
	ptp.compileChildren(fullRoute)
}

// GENERATED METHODS - DO NOT EDIT MANUALLY
// Generated by: go run tools/generate_builders/main.go
// To regenerate: go generate ./...

// Title sets the title of the page.
func (cpp *PanelFormPage[T]) Title(value string) *PanelFormPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.TitleStr, value)
	return cpp
}

// TitleFn is a callback alias for Title.
func (cpp *PanelFormPage[T]) TitleFn(fn func(ctx *ctxPanel.PanelPage) string) *PanelFormPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.TitleStr, fn)
	return cpp
}

// Description sets the description of the page.
func (cpp *PanelFormPage[T]) Description(value string) *PanelFormPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.DescriptionStr, value)
	return cpp
}

// DescriptionFn is a callback alias for Description.
func (cpp *PanelFormPage[T]) DescriptionFn(fn func(ctx *ctxPanel.PanelPage) string) *PanelFormPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.DescriptionStr, fn)
	return cpp
}

// Attributes adds attributes to the native panel-page root. A class joins the
// root's own classes.
func (cpp *PanelFormPage[T]) Attributes(attributes templ.Attributes) *PanelFormPage[T] {
	cpp.PanelPageResolvable.AttributesObj = attributes
	return cpp
}

// HeaderAttributes adds attributes to the native panel-page header.
func (cpp *PanelFormPage[T]) HeaderAttributes(attributes templ.Attributes) *PanelFormPage[T] {
	cpp.PanelPageResolvable.HeaderAttributesObj = attributes
	return cpp
}

// HeaderComponents renders components in the native page action area after
// the page's resolved header actions.
func (cpp *PanelFormPage[T]) HeaderComponents(components ...templ.Component) *PanelFormPage[T] {
	cpp.PanelPageResolvable.HeaderComponentsArr = components
	return cpp
}

// HeaderWidgets accepts a list of widgets to be displayed in the header of the page.
func (cpp *PanelFormPage[T]) HeaderWidgets(widgets ...widget.IWidgetResolvable) *PanelFormPage[T] {
	cpp.PanelPageResolvable.HeaderWidgetsArr = widgets
	return cpp
}

// FooterWidgets accepts a list of widgets to be displayed in the footer of the page (beneath the submit for a form page).
func (cpp *PanelFormPage[T]) FooterWidgets(widgets ...widget.IWidgetResolvable) *PanelFormPage[T] {
	cpp.PanelPageResolvable.FooterWidgetsArr = widgets
	return cpp
}

// HeaderActions accepts a list of actions to be displayed on the right side of the header of the page.
func (cpp *PanelFormPage[T]) HeaderActions(headerActions ...actions.IActionResolvable[T]) *PanelFormPage[T] {
	cpp.PanelPageResolvable.HeaderActionsArr = make([]actions.IHeaderAction, 0, len(headerActions))
	cpp.PanelPageResolvable.Carrier.RemoveSource(headerActionsRoutes)
	for _, a := range headerActions {
		cpp.PanelPageResolvable.Carrier.PrefixedSubActionableFrom(headerActionsRoutes, util2.CleanSlug(cpp.SlugStr), a.GetActionable())
		cpp.PanelPageResolvable.HeaderActionsArr = append(cpp.PanelPageResolvable.HeaderActionsArr, a)
	}
	return cpp
}

// HeaderColumns sets a per-breakpoint grid column count for the page's header
// widgets so they render beside each other. Keys are breakpoint names ("xs",
// "sm", "md", "lg", "xl", "2xl"). Without it, header widgets stack vertically.
func (cpp *PanelFormPage[T]) HeaderColumns(columns map[string]int) *PanelFormPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.HeaderColumnsMap, columns)
	return cpp
}

// HeaderColumnsFixed is shorthand for the same header column count at every breakpoint.
func (cpp *PanelFormPage[T]) HeaderColumnsFixed(columns int) *PanelFormPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.HeaderColumnsMap, fieldUtil.ColumnSpanFixed(columns))
	return cpp
}

// FooterColumns sets a per-breakpoint grid column count for the page's footer widgets.
func (cpp *PanelFormPage[T]) FooterColumns(columns map[string]int) *PanelFormPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.FooterColumnsMap, columns)
	return cpp
}

// FooterColumnsFixed is shorthand for the same footer column count at every breakpoint.
func (cpp *PanelFormPage[T]) FooterColumnsFixed(columns int) *PanelFormPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.FooterColumnsMap, fieldUtil.ColumnSpanFixed(columns))
	return cpp
}

// NavigationLabel sets the page label in the sidebar.
func (cpp *PanelFormPage[T]) NavigationLabel(value string) *PanelFormPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.NavigationLabelStr, value)
	return cpp
}

// NavigationLabelFn is a callback alias for NavigationLabel. It is evaluated
// each time the navigation bar is (re)built for a request, e.g. on a full page
// load or an explicit navigation refresh swap.
func (cpp *PanelFormPage[T]) NavigationLabelFn(fn func(ctx *ctxPanel.PanelPage) string) *PanelFormPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.NavigationLabelStr, fn)
	return cpp
}

// NavigationTooltip shows supporting text when the navigation item is hovered.
func (cpp *PanelFormPage[T]) NavigationTooltip(value string) *PanelFormPage[T] {
	cpp.PanelNavElement.SetNavigationTooltip(value)
	return cpp
}

// NavigationTooltipFn is a callback alias for NavigationTooltip.
func (cpp *PanelFormPage[T]) NavigationTooltipFn(fn func(ctx *ctxPanel.PanelPage) string) *PanelFormPage[T] {
	tools.SetFieldValue(&cpp.PanelNavElement.NavigationTooltipStr, fn)
	return cpp
}

// NavigationGroup sets the group of the page in the navigation bar.
func (cpp *PanelFormPage[T]) NavigationGroup(value string) *PanelFormPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.NavigationGroupStr, value)
	return cpp
}

// NavigationGroupFn is a callback alias for NavigationGroup.
func (cpp *PanelFormPage[T]) NavigationGroupFn(fn func(ctx *ctxPanel.PanelPage) string) *PanelFormPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.NavigationGroupStr, fn)
	return cpp
}

// NavigationIcon sets the icon of the page in the navigation bar.
func (cpp *PanelFormPage[T]) NavigationIcon(value *icon.Icon) *PanelFormPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.NavigationIconObj, value)
	return cpp
}

// NavigationIconFn is a callback alias for NavigationIcon.
func (cpp *PanelFormPage[T]) NavigationIconFn(fn func(ctx *ctxPanel.PanelPage) *icon.Icon) *PanelFormPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.NavigationIconObj, fn)
	return cpp
}

// NavigationOrder sets the order of the page in the navigation bar, relative to the other entries in the same group:
// lower first. Entries without one (IPanel.DefaultOrder, 1000) keep the order they were registered in.
func (cpp *PanelFormPage[T]) NavigationOrder(value int) *PanelFormPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.NavigationOrderInt, value)
	return cpp
}

// NavigationOrderFn is a callback alias for NavigationOrder.
func (cpp *PanelFormPage[T]) NavigationOrderFn(fn func(ctx *ctxPanel.PanelPage) int) *PanelFormPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.NavigationOrderInt, fn)
	return cpp
}

// NavigationHidden will hide the following page from your navigation bar (the
// sidebar). It remains reachable and still appears in the page-tab strip;
// use PageTabHidden to hide it from the tabs instead.
func (cpp *PanelFormPage[T]) NavigationHidden(on ...bool) *PanelFormPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.NavigationVisibleBool, len(on) > 0 && !on[0])
	return cpp
}

// NavigationHiddenFn is a callback alias for NavigationHidden. It is evaluated
// each time the navigation bar is (re)built for a request, so a page can hide
// itself per user. A page whose CanAccess refuses the request is already left
// out (see ShowDeniedNavigation).
func (cpp *PanelFormPage[T]) NavigationHiddenFn(fn func(ctx *ctxPanel.PanelPage) bool) *PanelFormPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.NavigationVisibleBool, func(ctx *ctxPanel.PanelPage) bool { return !fn(ctx) })
	return cpp
}

// NavigationVisible explicitly shows this page in the sidebar. Visible is the
// default, so this is mainly useful to override a shared base page that hid it.
func (cpp *PanelFormPage[T]) NavigationVisible(on ...bool) *PanelFormPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.NavigationVisibleBool, len(on) == 0 || on[0])
	return cpp
}

// NavigationVisibleFn is a callback alias for NavigationVisible, evaluated per request.
func (cpp *PanelFormPage[T]) NavigationVisibleFn(fn func(ctx *ctxPanel.PanelPage) bool) *PanelFormPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.NavigationVisibleBool, fn)
	return cpp
}

// ShowDeniedNavigation shows this page greyed out and not clickable in the
// sidebar and the page tabs when its CanAccess refuses the request, where it
// would be left out. The panel's ShowDeniedNavigation does this for every page.
func (cpp *PanelFormPage[T]) ShowDeniedNavigation(on ...bool) *PanelFormPage[T] {
	cpp.PanelPageResolvable.ShowDeniedNavigationBool = len(on) == 0 || on[0]
	return cpp
}

// PageTabLabel sets the label shown in the shared page-tab strip.
func (cpp *PanelFormPage[T]) PageTabLabel(value string) *PanelFormPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.PageTabLabelStr, value)
	return cpp
}

// PageTabLabelFn is a callback alias for PageTabLabel.
func (cpp *PanelFormPage[T]) PageTabLabelFn(fn func(ctx *ctxPanel.PanelPage) string) *PanelFormPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.PageTabLabelStr, fn)
	return cpp
}

// PageTabIcon sets the icon shown in the shared page-tab strip.
func (cpp *PanelFormPage[T]) PageTabIcon(value *icon.Icon) *PanelFormPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.PageTabIconObj, value)
	return cpp
}

// PageTabIconFn is a callback alias for PageTabIcon.
func (cpp *PanelFormPage[T]) PageTabIconFn(fn func(ctx *ctxPanel.PanelPage) *icon.Icon) *PanelFormPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.PageTabIconObj, fn)
	return cpp
}

// PageTabOrder sets the page's order among sibling page tabs: lower first. Tabs without one (IPanel.DefaultOrder,
// 1000) keep the order they were registered in.
func (cpp *PanelFormPage[T]) PageTabOrder(value int) *PanelFormPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.PageTabOrderInt, value)
	return cpp
}

// PageTabOrderFn is a callback alias for PageTabOrder.
func (cpp *PanelFormPage[T]) PageTabOrderFn(fn func(ctx *ctxPanel.PanelPage) int) *PanelFormPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.PageTabOrderInt, fn)
	return cpp
}

// PageTabHidden hides this page from the page-tab strip while leaving
// it in the sidebar (the inverse of NavigationHidden). Useful for a sub-page you
// want reachable from the side nav but not shown as a tab on its siblings.
func (cpp *PanelFormPage[T]) PageTabHidden(on ...bool) *PanelFormPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.PageTabVisibleBool, len(on) > 0 && !on[0])
	return cpp
}

// PageTabHiddenFn is a callback alias for PageTabHidden.
func (cpp *PanelFormPage[T]) PageTabHiddenFn(fn func(ctx *ctxPanel.PanelPage) bool) *PanelFormPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.PageTabVisibleBool, func(ctx *ctxPanel.PanelPage) bool { return !fn(ctx) })
	return cpp
}

// PageTabVisible explicitly shows this page in the page-tab strip. Visible is
// the default, so this is mainly useful to override a shared base page that hid it.
func (cpp *PanelFormPage[T]) PageTabVisible(on ...bool) *PanelFormPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.PageTabVisibleBool, len(on) == 0 || on[0])
	return cpp
}

// PageTabVisibleFn is a callback alias for PageTabVisible, evaluated per request.
func (cpp *PanelFormPage[T]) PageTabVisibleFn(fn func(ctx *ctxPanel.PanelPage) bool) *PanelFormPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.PageTabVisibleBool, fn)
	return cpp
}

// PageTabShortcut sets the keyboard shortcut that opens this page from
// its shared page-tab strip.
func (cpp *PanelFormPage[T]) PageTabShortcut(shortcut string) *PanelFormPage[T] {
	cpp.PanelPageTab.SetPageTabShortcut(shortcut)
	return cpp
}

// HidePageTabShortcut hides the shortcut badge from the tab label while
// keeping the keyboard shortcut active.
func (cpp *PanelFormPage[T]) HidePageTabShortcut(on ...bool) *PanelFormPage[T] {
	cpp.PanelPageTab.HidePageTabShortcutBool = len(on) == 0 || on[0]
	return cpp
}

// SubPages groups pages that belong to the same resource. The pages share a
// tab strip and each route is composed beneath this page.
func (cpp *PanelFormPage[T]) SubPages(pages ...IPanel.IPanelPage) *PanelFormPage[T] {
	cpp.PanelPageResolvable.setSubPages(pages)
	return cpp
}

// NestedPages mounts child-resource pages beneath segment. Nested pages keep
// their own navigation and tabs, so relationship drill-downs remain isolated
// from the parent resource's SubPages.
func (cpp *PanelFormPage[T]) NestedPages(segment string, pages ...IPanel.IPanelPage) *PanelFormPage[T] {
	cpp.PanelPageResolvable.addNestedPages(segment, pages)
	return cpp
}

// CustomRoutes allows passes you a mux allowing you to register routes under this page, with this page's middleware.
// This is useful for custom pages, or if you've included custom component on your page that need some sort of backend route form functionality.
func (cpp *PanelFormPage[T]) CustomRoutes(fn func(mux wrapper.IMux)) *PanelFormPage[T] {
	cpp.CustomRoutesFn = fn
	return cpp
}

// Middleware accepts a list of custom middleware to be applied to the page itself. It replaces all custom middleware with what is provided.
// The page keeps its own copy of the list, so AppendMiddleware never writes into the caller's.
func (cpp *PanelFormPage[T]) Middleware(middleware ...func(http.Handler) http.Handler) *PanelFormPage[T] {
	cpp.MiddlewareArr = append([]func(http.Handler) http.Handler(nil), middleware...)
	return cpp
}

// AppendMiddleware accepts a list of custom middleware to be appended to the page's current list of middleware.
func (cpp *PanelFormPage[T]) AppendMiddleware(middleware ...func(next http.Handler) http.Handler) *PanelFormPage[T] {
	cpp.MiddlewareArr = append(cpp.MiddlewareArr, middleware...)
	return cpp
}

// ContentSize determines the content size of the page, based on the supplied enum.PageSize
func (cpp *PanelFormPage[T]) ContentSize(value enum.PageSize) *PanelFormPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.ContentSizeEnum, value)
	return cpp
}

// ContentSizeFn is a callback alias for ContentSize
func (cpp *PanelFormPage[T]) ContentSizeFn(fn func(ctx *ctxPanel.PanelPage) enum.PageSize) *PanelFormPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.ContentSizeEnum, fn)
	return cpp
}

// VerticalPadding controls the vertical spacing around and within the page.
func (cpp *PanelFormPage[T]) VerticalPadding(value enum.PageVerticalPadding) *PanelFormPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.VerticalPaddingStr, value)
	return cpp
}

// VerticalPaddingFn resolves the page's vertical spacing per request.
func (cpp *PanelFormPage[T]) VerticalPaddingFn(fn func(ctx *ctxPanel.PanelPage) enum.PageVerticalPadding) *PanelFormPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.VerticalPaddingStr, fn)
	return cpp
}

// CompactVerticalPadding reduces the vertical spacing around and within the page.
func (cpp *PanelFormPage[T]) CompactVerticalPadding() *PanelFormPage[T] {
	return cpp.VerticalPadding(enum.PageVerticalPaddingCompact)
}

// NoVerticalPadding removes the vertical spacing around and within the page.
func (cpp *PanelFormPage[T]) NoVerticalPadding() *PanelFormPage[T] {
	return cpp.VerticalPadding(enum.PageVerticalPaddingNone)
}

// SkipPanel, with SkipAuth, serves this page without the panel's
// PanelMiddleware too. On its own it has no effect: the auth middleware runs
// inside the panel middleware, so a page behind authentication gets both.
func (p *PanelFormPage[T]) SkipPanel(on ...bool) *PanelFormPage[T] {
	p.SkipPanelBool = len(on) == 0 || on[0]
	return p
}

// SkipAuth serves this page without the panel's AuthMiddleware (for example a
// login page). The panel's PanelMiddleware still applies unless SkipPanel is
// also set. The page's sub-pages and nested pages are behind authentication
// unless they skip it too.
func (p *PanelFormPage[T]) SkipAuth(on ...bool) *PanelFormPage[T] {
	p.SkipAuthBool = len(on) == 0 || on[0]
	return p
}

// END GENERATED METHODS
