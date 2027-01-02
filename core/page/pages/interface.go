package pages

import (
	"net/http"
	"sync"

	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core/action/traits"
	"github.com/goiridium/iridium/core/attributes/shortcuts"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/page"
	"github.com/goiridium/iridium/core/routes"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/core/widget"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/network/wrapper"
)

type IPanelPage interface {
	page.IPage
	IPanelItem
	IPanelPageTab
	GetHeaderWidgets() []widget.IWidgetResolvable
	GetFooterWidgets() []widget.IWidgetResolvable
	GetCarrier() *traits.Actionable
	GetSubPages() []IPanelPage
	GetNestedPageGroups() []NestedPageGroup
	CompileRoute(parent string)
	URL(r *http.Request, values ...routes.Value) (string, error)
	GetPageTabs() []IPanelPageTab
	SetPageTabs([]IPanelPageTab)
	IsPanelGroupChild()
}

// NestedPageGroup mounts child-resource pages beneath a stable collection
// segment. Unlike SubPages, nested pages do not join the parent's page tabs.
type NestedPageGroup struct {
	Segment string
	Pages   []IPanelPage
}

// IPanelItem is a top-level item that can be registered with a panel. Pages,
// resources, and navigation-only groups all implement this contract.
type IPanelItem interface {
	IPanelNavElement
	RegisterRoutes(mux wrapper.IMux)
}

// IPanelGroupChild limits navigation-group children to pages, nested groups,
// and route-free navigation links. Resources remain top-level panel items.
type IPanelGroupChild interface {
	IPanelItem
	IsPanelGroupChild()
}

// IPanelNavGroup is a navigation-only container. It owns child items and
// navigation metadata, but does not expose a page route.
type IPanelNavGroup interface {
	IPanelGroupChild
	NestUnder(parentSlug string)
}

type IPanelNavElement interface {
	GetSlug() string
	GetNavigationLabel() string
	GetNavigationOrder() int
	GetNavigationIcon() *icon.Icon
	GetNavigationGroup() string
	GetNavigationTooltip() string
	HasNavigationTooltip() bool
	IsNavigationVisible() bool
	GetNavigationChildren() []IPanelNavElement
}

// IResolvableNavElement is the optional request-aware navigation contract.
// Built-in elements implement it through PanelNavElement; legacy custom
// elements can continue to provide static navigation metadata through
// IPanelNavElement.
type IResolvableNavElement interface {
	ResolveNavElement(ctx *ctxpanel.PanelPage) *PanelNavElementConcrete
}

// IPanelPageTab describes how a panel page appears in its shared page-tab strip.
// It is deliberately separate from sidebar navigation so either surface can be
// configured without changing the other.
type IPanelPageTab interface {
	GetSlug() string
	GetPageTabLabel() string
	GetPageTabOrder() int
	GetPageTabIcon() *icon.Icon
	IsPageTabVisible() bool
	GetPageTabShortcut() *shortcuts.Shortcut
	IsPageTabShortcutHidden() bool
}

// IResolvablePageTab is the optional request-aware page-tab contract. Built-in
// page tabs implement it through PanelPageTab; legacy custom tabs continue to
// work with their static metadata methods.
type IResolvablePageTab interface {
	ResolvePageTab(ctx *ctxpanel.PanelPage) *PageTabConcrete
}

type PanelNavElement struct {
	NavigationVisibleBool tools.Resolvable[*ctxpanel.PanelPage, bool]
	Navigable             bool
	NavigationGroupStr    tools.Resolvable[*ctxpanel.PanelPage, string]
	NavigationOrderInt    tools.Resolvable[*ctxpanel.PanelPage, int]
	NavigationSlugStr     string
	NavigationLabelStr    tools.Resolvable[*ctxpanel.PanelPage, string]
	NavigationIconObj     tools.Resolvable[*ctxpanel.PanelPage, *icon.Icon]
	NavigationTooltipStr  tools.Resolvable[*ctxpanel.PanelPage, string]
	NavigationChildren    []IPanelNavElement
	// NavigationAccess resolves whether the current user may access this
	// element. When it denies, the element is locked: it leaves the sidebar
	// and the page tabs, or shows greyed out and not clickable when
	// ShowDeniedNavigationBool or the panel's NavShowDenied says so, unless
	// it denies as not found (auth.DenyAsNotFound). It is wired by Authorize; the
	// default allows.
	NavigationAccess tools.Resolvable[*ctxpanel.PanelPage, auth.Response]
	// ShowDeniedNavigationBool shows this element greyed out when it is
	// locked, where the panel would hide it.
	ShowDeniedNavigationBool bool
}

func NewPanelNavElement(name string, slug string) *PanelNavElement {
	return &PanelNavElement{
		NavigationLabelStr:    tools.Resolvable[*ctxpanel.PanelPage, string]{StaticValue: name, IsStatic: true},
		NavigationSlugStr:     slug,
		NavigationOrderInt:    tools.Resolvable[*ctxpanel.PanelPage, int]{StaticValue: DefaultOrder, IsStatic: true},
		NavigationChildren:    make([]IPanelNavElement, 0),
		NavigationVisibleBool: tools.Resolvable[*ctxpanel.PanelPage, bool]{StaticValue: true, IsStatic: true},
		NavigationAccess:      tools.Resolvable[*ctxpanel.PanelPage, auth.Response]{StaticValue: auth.Allow(), IsStatic: true},
		Navigable:             true,
	}
}

func (n *PanelNavElement) GetNavigationLabel() string {
	return n.NavigationLabelStr.GetStatic()
}

func (n *PanelNavElement) GetSlug() string {
	return routes.Slugify(n.NavigationSlugStr)
}

func (n *PanelNavElement) GetNavigationOrder() int {
	return n.NavigationOrderInt.GetStatic()
}

func (n *PanelNavElement) GetNavigationIcon() *icon.Icon {
	return n.NavigationIconObj.GetStatic()
}

func (n *PanelNavElement) GetNavigationGroup() string {
	return n.NavigationGroupStr.GetStatic()
}

func (n *PanelNavElement) GetNavigationTooltip() string {
	return n.NavigationTooltipStr.GetStatic()
}

func (n *PanelNavElement) HasNavigationTooltip() bool {
	return n.NavigationTooltipStr.IsStatic || n.NavigationTooltipStr.Resolver != nil
}

func (n *PanelNavElement) IsNavigationVisible() bool {
	return n.NavigationVisibleBool.GetStatic()
}

func (n *PanelNavElement) SetNavigationTooltip(tooltip string) {
	tools.SetFieldValue(&n.NavigationTooltipStr, tooltip)
}

// ResolveNavElement resolves this element's per-request navigation metadata
// (label, icon, tooltip, group, order, visibility, access lock) through the
// registered PanelNavElement resolver. Every nav build happens inside a
// request (full page loads and the nav-refresh fragment), so ctx is always
// available.
func (n *PanelNavElement) ResolveNavElement(ctx *ctxpanel.PanelPage) *PanelNavElementConcrete {
	return registry.MustResolveConcreteWithContext[*PanelNavElement, *PanelNavElementConcrete, *ctxpanel.PanelPage](
		ctx, resolvers.PanelNavElementResolver, n,
	)
}

// PanelNavElementConcrete is the per-request resolved form of a nav element's
// metadata. The navigation bar is built from these values, so dynamic
// Navigation*Fn configurations are evaluated exactly once per (re)build.
type PanelNavElementConcrete struct {
	Label      string
	Icon       *icon.Icon
	Tooltip    string
	HasTooltip bool
	Group      string
	Order      int
	// Visible is false for an element hidden with NavHidden, and for
	// a locked one unless ShowDenied.
	Visible bool
	// Locked marks an element whose access check (Authorize)
	// denied. When shown, it renders greyed out and cannot be navigated to.
	Locked bool
	// ShowDenied says a locked element is shown greyed out rather than
	// hidden: the element's NavShowDenied or the panel's.
	ShowDenied bool
}

// ResolveNavElementConcrete resolves request-aware metadata when available and
// falls back to the legacy static navigation contract for custom elements.
func ResolveNavElementConcrete(element IPanelNavElement, ctx *ctxpanel.PanelPage) *PanelNavElementConcrete {
	if ctx != nil {
		if resolver, ok := element.(IResolvableNavElement); ok {
			return resolver.ResolveNavElement(ctx)
		}
	}
	return &PanelNavElementConcrete{
		Label:      element.GetNavigationLabel(),
		Icon:       element.GetNavigationIcon(),
		Tooltip:    element.GetNavigationTooltip(),
		HasTooltip: element.HasNavigationTooltip(),
		Group:      element.GetNavigationGroup(),
		Order:      element.GetNavigationOrder(),
		Visible:    element.IsNavigationVisible(),
	}
}

func (n *PanelNavElement) IsNavigable() bool {
	return n.Navigable
}

func (n *PanelNavElement) GetNavigationChildren() []IPanelNavElement {
	return n.NavigationChildren
}

type PanelPageTab struct {
	PageTabVisibleBool      tools.Resolvable[*ctxpanel.PanelPage, bool]
	PageTabOrderInt         tools.Resolvable[*ctxpanel.PanelPage, int]
	PageTabLabelStr         tools.Resolvable[*ctxpanel.PanelPage, string]
	PageTabIconObj          tools.Resolvable[*ctxpanel.PanelPage, *icon.Icon]
	PageTabShortcutObj      *shortcuts.Shortcut
	HidePageTabShortcutBool bool
	PageTabs                []IPanelPageTab
}

func NewPanelPageTab(name string) *PanelPageTab {
	return &PanelPageTab{
		PageTabVisibleBool: tools.Resolvable[*ctxpanel.PanelPage, bool]{StaticValue: true, IsStatic: true},
		PageTabOrderInt:    tools.Resolvable[*ctxpanel.PanelPage, int]{StaticValue: DefaultOrder, IsStatic: true},
		PageTabLabelStr:    tools.Resolvable[*ctxpanel.PanelPage, string]{StaticValue: name, IsStatic: true},
	}
}

func (t *PanelPageTab) GetPageTabLabel() string {
	return t.PageTabLabelStr.GetStatic()
}

func (t *PanelPageTab) GetPageTabOrder() int {
	return t.PageTabOrderInt.GetStatic()
}

func (t *PanelPageTab) GetPageTabIcon() *icon.Icon {
	return t.PageTabIconObj.GetStatic()
}

func (t *PanelPageTab) IsPageTabVisible() bool {
	return t.PageTabVisibleBool.GetStatic()
}

func (t *PanelPageTab) GetPageTabShortcut() *shortcuts.Shortcut {
	return t.PageTabShortcutObj
}

func (t *PanelPageTab) IsPageTabShortcutHidden() bool {
	return t.HidePageTabShortcutBool
}

// ResolvePageTab resolves this tab's per-request metadata (label, icon,
// order, visibility, shortcut) through the registered PageTab resolver.
func (t *PanelPageTab) ResolvePageTab(ctx *ctxpanel.PanelPage) *PageTabConcrete {
	return registry.MustResolveConcreteWithContext[*PanelPageTab, *PageTabConcrete, *ctxpanel.PanelPage](
		ctx, resolvers.PageTabResolver, t,
	)
}

// ResolvePageTabConcrete resolves request-aware metadata when available and
// falls back to the legacy static page-tab contract for custom tabs.
func ResolvePageTabConcrete(tab IPanelPageTab, ctx *ctxpanel.PanelPage) *PageTabConcrete {
	if ctx != nil {
		if resolver, ok := tab.(IResolvablePageTab); ok {
			return resolver.ResolvePageTab(ctx)
		}
	}
	return &PageTabConcrete{
		Name:         tab.GetPageTabLabel(),
		IconObj:      tab.GetPageTabIcon(),
		Shortcut:     tab.GetPageTabShortcut(),
		HideShortcut: tab.IsPageTabShortcutHidden(),
		Order:        tab.GetPageTabOrder(),
		Visible:      tab.IsPageTabVisible(),
	}
}

// PageTabConcrete is a single tab rendered above a panel page. It links to
// either the parent page or one of its sub-pages, with IsActive set when the
// current request is for that tab's URL. Order and Visible are resolved per
// request too, so tab strips can reorder or hide themselves dynamically.
type PageTabConcrete struct {
	Name         string
	URL          string
	IconObj      *icon.Icon
	Shortcut     *shortcuts.Shortcut
	HideShortcut bool
	IsActive     bool
	Order        int
	Visible      bool
	// Locked marks the tab of a page whose Authorize refuses the request,
	// shown greyed out because of NavShowDenied.
	Locked bool
}

func (t *PanelPageTab) SetPageTabShortcut(shortcut string) {
	t.PageTabShortcutObj = shortcuts.NewShortcut(shortcut)
}

func (t *PanelPageTab) GetPageTabs() []IPanelPageTab {
	return t.PageTabs
}

func (t *PanelPageTab) SetPageTabs(tabs []IPanelPageTab) {
	t.PageTabs = tabs
}

// AddAccessCheck adds an Authorize check to the element's lock: every check
// added must allow, as on the routes they guard, and the first that denies
// is the element's answer. A check that returns an error locks the element
// and fails the request that renders it (the page, or the sidebar's
// refresh), as a NavHiddenFn's error does.
func (n *PanelNavElement) AddAccessCheck(fn func(ctx *ctxpanel.PanelPage) (auth.Response, error)) {
	previous := n.NavigationAccess
	tools.SetFieldCallback(&n.NavigationAccess, "Authorize", func(ctx *ctxpanel.PanelPage) (auth.Response, error) {
		// A check before this one that failed leaves the zero Response,
		// which denies.
		if access := previous.Get(ctx); !access.Allowed {
			return access, nil
		}
		return fn(ctx)
	})
}

// AccessMiddleware answers each request one of checks denies with that
// denial, as a page's Authorize does, and one a check fails (returns an
// error for) with the error. Navigation groups and resources put it in
// front of every page beneath them.
func AccessMiddleware(checks ...func(ctx *ctxpanel.PanelPage) (auth.Response, error)) func(http.Handler) http.Handler {
	check := func(ctx *ctxpanel.PanelPage) (auth.Response, error) {
		for _, check := range checks {
			if access, err := check(ctx); err != nil || !access.Allowed {
				return access, err
			}
		}
		return auth.Allow(), nil
	}
	return pageAccess(panelPageContext, check)
}

// PanelShowsDeniedNavigation reports whether the panel serving ctx's request
// shows locked entries greyed out (Panel.NavShowDenied) instead of
// hiding them. Outside a panel's request it is false.
func PanelShowsDeniedNavigation(ctx *ctxpanel.PanelPage) bool {
	if ctx == nil || ctx.Request == nil {
		return false
	}
	p, ok := ctx.Request.Context().Value(ctxkeys.Panel).(interface{ DeniedNavShown() bool })
	return ok && p.DeniedNavShown()
}

// BehindSignIn reports whether the panel's sign-in keeps ctx's user from
// element, a page, navigation group or resource of the panel. Only a request
// for a page that skips the sign-in (SkipAuth) has such a user: the sidebar and
// the tabs around that page leave element out.
func BehindSignIn(element IPanelNavElement, ctx *ctxpanel.PanelPage) bool {
	if open, ok := element.(interface{ GetSkipAuth() bool }); ok && (open.GetSkipAuth() || wrapper.IsLoginPage(element)) {
		return false
	}
	return ctx != nil && !page.LetsIn(ctx.Request)
}

// DefaultOrder is the navigation and page tab order of an element that sets
// none. Elements of the same order keep the order they were registered in
// (PanelItems, Pages, SubPages), so by default the sidebar and the page tabs
// follow registration; an order below DefaultOrder sorts before them, one
// above it after.
const DefaultOrder = 1000

// RegisterNavResolvers registers the resolvers that turn PanelNavElement and
// PanelPageTab into their per-request concrete forms (PanelNavElementConcrete
// and PageTabConcrete). It is called automatically by the panel page
// registration and is safe to call repeatedly.
var registerNavResolversOnce sync.Once

func RegisterNavResolvers() {
	registerNavResolversOnce.Do(func() {
		registry.RegisterContextResolver[*PanelNavElement, *PanelNavElementConcrete, *ctxpanel.PanelPage](
			resolvers.PanelNavElementResolver,
			func(ctx *ctxpanel.PanelPage, v *PanelNavElement) (*PanelNavElementConcrete, error) {
				access := v.NavigationAccess.Get(ctx)
				locked := !access.Allowed
				// One denied as not found is left out wherever it is.
				showDenied := (v.ShowDeniedNavigationBool || PanelShowsDeniedNavigation(ctx)) && !access.Hides()
				return &PanelNavElementConcrete{
					Label:      v.NavigationLabelStr.Get(ctx),
					Icon:       v.NavigationIconObj.Get(ctx),
					Tooltip:    v.NavigationTooltipStr.Get(ctx),
					HasTooltip: v.NavigationTooltipStr.IsStatic || v.NavigationTooltipStr.Resolver != nil,
					Group:      v.NavigationGroupStr.Get(ctx),
					Order:      v.NavigationOrderInt.Get(ctx),
					Visible:    v.NavigationVisibleBool.Get(ctx) && (!locked || showDenied),
					Locked:     locked,
					ShowDenied: showDenied,
				}, nil
			},
		)
		registry.RegisterContextResolver[*PanelPageTab, *PageTabConcrete, *ctxpanel.PanelPage](
			resolvers.PageTabResolver,
			func(ctx *ctxpanel.PanelPage, v *PanelPageTab) (*PageTabConcrete, error) {
				return &PageTabConcrete{
					Name:         v.PageTabLabelStr.Get(ctx),
					IconObj:      v.PageTabIconObj.Get(ctx),
					Shortcut:     v.PageTabShortcutObj,
					HideShortcut: v.HidePageTabShortcutBool,
					Order:        v.PageTabOrderInt.Get(ctx),
					Visible:      v.PageTabVisibleBool.Get(ctx),
				}, nil
			},
		)
	})
}
