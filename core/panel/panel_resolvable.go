package panel

import (
	"context"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/action/traits"
	"github.com/goiridium/iridium/core/auth/guard"
	"github.com/goiridium/iridium/core/context/ctxaction"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/layout/menu"
	"github.com/goiridium/iridium/core/layout/navigation"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/resource"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/network/routes"
	"github.com/goiridium/iridium/network/sse"
	"github.com/goiridium/iridium/network/wrapper"
)

type NavigationStyle string

type TopBarVisibility string

const (
	NavTop           NavigationStyle  = "top"
	NavLeft          NavigationStyle  = "left"
	TopBarVisible    TopBarVisibility = "visible"
	TopBarHidden     TopBarVisibility = "hidden"
	TopBarRevealable TopBarVisibility = "revealable"
)

// SidebarStyle is how the left sidebar looks and behaves on a desktop (see the
// panel's SidebarStyle). Phones keep a top bar and a drawer in either style.
type SidebarStyle string

const (
	// SidebarModern, the default, keeps the sidebar collapsed to its icons
	// until the pointer rests beside it, then opens it over the content. It
	// has no top bar on a desktop: the top bar's controls sit in the
	// sidebar's bottom row, and the notifications bell above the user menu.
	SidebarModern SidebarStyle = "modern"
	// SidebarTraditional keeps the sidebar beside the content, full or
	// collapsed to its icons, with the top bar above the content.
	SidebarTraditional SidebarStyle = "traditional"
)

type Panel struct {
	*traits.Actionable
	id                     string
	path                   string
	resources              map[string]resource.INavigableResource
	panelPages             map[string]pages.IPanelPage
	panelItems             []pages.IPanelItem
	pages                  []page.IPage
	themePath              string
	navStyle               NavigationStyle
	middleware             []func(next http.Handler) http.Handler
	panelMiddleware        []func(next http.Handler) http.Handler
	authMiddleware         []func(next http.Handler) http.Handler
	sseMiddleware          []func(next http.Handler) http.Handler
	baseMux                *http.ServeMux
	subMux                 *http.ServeMux
	routeObserver          func(string)
	appContext             func(context.Context) context.Context
	muxStack               *wrapper.PanelMuxStack
	routeMux               wrapper.IMux
	LoginMux               wrapper.IMux
	UserMenuObj            *menu.MenuResolvable[*ctxpanel.PanelMenu, any]
	HeaderActionsArr       []*actions.ActionResolvable[*ctxaction.Action, *ctxaction.Action, any]
	HeaderTemplComponents  []templ.Component
	topBarVisibility       TopBarVisibility
	topBarRevealableFn     func(ctx *ctxbase.Context) (bool, error)
	hideCollapser          bool
	hideThemeSwitcher      bool
	hideSidebarSwitcher    bool
	sidebarStyle           SidebarStyle
	sidebarStyleFn         func(ctx *ctxbase.Context) (SidebarStyle, error)
	persistedNotifications notification.PersistedCentre
	SSEBroker              *sse.Broker
	IsAuthenticated        bool
	NavTopMenu             navigation.NavTopMenu
	navTopAction           *actions.ActionResolvable[*ctxaction.Action, *ctxaction.Action, any]
	navGroupOrder          map[string]int
	showDeniedNavigation   bool
}

// New starts a panel whose routes register on mux. Give it an ID and a Path.
func New(mux *http.ServeMux) *Panel {
	return &Panel{
		resources:        make(map[string]resource.INavigableResource),
		panelPages:       make(map[string]pages.IPanelPage),
		path:             routes.DefaultRoutePrefixAdmin,
		id:               routes.DefaultNamePrefixAdmin,
		baseMux:          mux,
		Actionable:       traits.NewActionable(),
		navStyle:         NavLeft,
		sidebarStyle:     SidebarModern,
		topBarVisibility: TopBarVisible,
		NavTopMenu:       *navigation.NewNavTopMenu(),
	}
}

func (a *Panel) Resolve(w http.ResponseWriter, r *http.Request) *PanelConcrete {
	if r.Context().Value(ctxkeys.Panel) == nil {
		// The navigation reads the panel's settings from the request, which
		// carries the panel on every route the panel serves.
		r = r.WithContext(context.WithValue(r.Context(), ctxkeys.Panel, a))
	}
	topBarVisibility := a.resolveTopBarVisibility(w, r)

	// The routes of the panel's actions and of its notifications are behind the
	// sign-in: a guest on a page that skips it gets none that leads there.
	letIn := page.LetsIn(r)
	if !letIn {
		r = r.WithContext(actions.LinksOnly(r.Context()))
	}

	var concreteActions, priorityActions []actions.IActionConcrete
	for _, act := range a.HeaderActionsArr {
		// An action that can't resolve for this request is left out.
		if concrete := act.Resolve(&ctxaction.Action{Context: ctxbase.NewContext(r, w)}); concrete != nil {
			concreteActions = append(concreteActions, concrete)
			if act.IsPriority() {
				priorityActions = append(priorityActions, concrete)
			}
		}
	}

	var concreteMenu *menu.MenuConcrete
	if a.UserMenuObj != nil {
		concreteMenu = a.UserMenuObj.ResolveToConcrete(&ctxpanel.PanelMenu{
			Context: ctxbase.NewContext(r, w),
		})
		if !letIn && len(concreteMenu.GetMenuGroups()) == 0 {
			concreteMenu = nil
		}
	}

	headerComponents := GetDefaultHeaderTemplComponents(a.hideThemeSwitcher, a.hideSidebarSwitcher)
	var persistedTrigger, persistedEntry, persistedCentre templ.Component
	if a.persistedNotifications != nil && letIn {
		ctx := ctxbase.NewContext(r, w)
		if account, ok := ctx.User(); ok {
			count, err := a.persistedNotifications.UnreadCount(r.Context(), account.GetID())
			if err != nil {
				logger.Error("persisted notification count failed: %v", err)
			} else {
				persistedTrigger = persistedNotificationTrigger(a.path, count)
				persistedEntry = persistedNotificationEntry(a.path, count)
				persistedCentre = persistedNotificationSlideOver(a.path)
			}
		}
	}
	headerComponents = append(headerComponents, a.HeaderTemplComponents...)

	navTopMenu := a.NavTopMenu.WithAppDefaults(config.From(r.Context()))
	if a.navTopAction != nil {
		resolvedAction := a.navTopAction.Resolve(&ctxaction.Action{
			Context: ctxbase.NewContext(r, w),
		})
		if resolvedAction != nil && !resolvedAction.GetButtonBlock().IsHidden() {
			actionAttributes := resolvedAction.GetButtonBlock().AttributesMap
			navTopMenu.Attributes = make(templ.Attributes, len(a.NavTopMenu.Attributes)+len(actionAttributes))
			maps.Copy(navTopMenu.Attributes, a.NavTopMenu.Attributes)
			maps.Copy(navTopMenu.Attributes, actionAttributes)
			navTopMenu.IsAction = true
		}
	}

	// The nav bar is resolved once per request, alongside the header actions
	// and user menu it renders. Resolve runs only on shell-rendering paths
	// (full page loads and the nav-refresh fragment).
	navBar := navigation.NewNavBarWithContext(
		a.path,
		a.navElements(),
		ctxpanel.NewPanelPageContext(r, w),
		concreteMenu,
		concreteActions,
		headerComponents,
		persistedTrigger,
		navTopMenu,
		a.navGroupOrder,
	)
	if len(navBar.RouteParams) > 0 {
		navBar.RouteToken = a.NavRouteToken(r)
	}
	sidebarStyle := a.resolveSidebarStyle(w, r)
	navBar.ModernSidebar = sidebarStyle == SidebarModern
	navBar.HideCollapser = a.hideCollapser
	navBar.PriorityHeaderActions = priorityActions
	navBar.PersistedNotificationEntry = persistedEntry

	return &PanelConcrete{
		id:                           a.id,
		path:                         a.path,
		ThemePath:                    a.themePath,
		navStyle:                     a.navStyle,
		HeaderActionsArr:             concreteActions,
		HeaderTemplComponents:        headerComponents,
		PersistedNotificationTrigger: persistedTrigger,
		PersistedNotificationCentre:  persistedCentre,
		TopBarVisibility:             topBarVisibility,
		HideCollapser:                a.hideCollapser,
		HideSidebarSwitcher:          a.hideSidebarSwitcher,
		SidebarStyle:                 sidebarStyle,
		UserMenuObj:                  concreteMenu,
		NavTopMenu:                   navTopMenu,
		navBarObj:                    navBar,
	}
}

func (a *Panel) resolveTopBarVisibility(w http.ResponseWriter, r *http.Request) TopBarVisibility {
	if a.topBarRevealableFn == nil {
		return a.topBarVisibility
	}
	ctx := ctxbase.NewContext(r, w)
	if tools.Call(&ctx, "RevealTopBarFn", a.topBarRevealableFn) {
		return TopBarRevealable
	}
	return TopBarVisible
}

// NavShowDenied shows the sidebar entries and page tabs of pages the
// user's Authorize refuses greyed out and not clickable, instead of leaving
// them out. A page, navigation group or resource can show its own with its
// NavShowDenied while the panel hides the rest.
func (a *Panel) NavShowDenied(on ...bool) *Panel {
	a.showDeniedNavigation = len(on) == 0 || on[0]
	return a
}

// DeniedNavShown reports whether NavShowDenied was set.
func (a *Panel) DeniedNavShown() bool {
	return a.showDeniedNavigation
}

// NavGroupOrder pins the display order of sidebar navigation groups by name.
// Lower integers sort earlier. Groups omitted from the map default to 0 and
// keep their natural order relative to one another (a stable sort), so you only
// need to list the groups you care about - use negative values to lift a group
// above the unlisted ones and positive values to push it below.
//
//	panel.NavGroupOrder(map[string]int{"Admin": -1, "Reports": 1})
func (a *Panel) NavGroupOrder(order map[string]int) *Panel {
	a.navGroupOrder = order
	return a
}

func (a *Panel) ID(id string) *Panel {
	a.id = id
	return a
}

// Path sets the URL prefix under which this panel is mounted, such as "admin"
// or "/admin"; a leading "/" is added. A panel needs a path of its own: it
// can't be mounted at the site root, so Path("") and Path("/") panic.
func (a *Panel) Path(path string) *Panel {
	if path != "" && path[0] != '/' {
		path = "/" + path
	}
	if strings.Trim(path, "/") == "" {
		panic(fmt.Sprintf("panel.Path(%q): a panel needs a path such as \"admin\"; it can't be mounted at the site root", path))
	}
	a.path = path
	return a
}

// PanelItems appends to the panel's top-level navigation tree. Pages, resources,
// and navigation-only groups can be mixed in the order they should appear.
func (a *Panel) PanelItems(items ...pages.IPanelItem) *Panel {
	for _, item := range items {
		a.panelItems = append(a.panelItems, item)
		switch typed := item.(type) {
		case resource.INavigableResource:
			a.resources[typed.GetSlug()] = typed
		case pages.IPanelPage:
			a.panelPages[typed.GetSlug()] = typed
		}
	}
	return a
}

// StandalonePages replaces the panel's chrome-less pages. Pages are served at
// the panel's Path but *without* the panel chrome (no nav, no header): the
// panel's middleware still runs, but Spa leaves their response as they render
// it. Use this for login, landing, or any public-facing route that shares the
// panel's URL prefix and middleware but should render as a standalone page.
//
// For the pages that appear in the panel's sidebar/navigation, use PanelItems.
func (a *Panel) StandalonePages(pageV ...page.IPage) *Panel {
	a.pages = pageV
	return a
}

// NavStyle selects the panel's navigation layout (sidebar vs top nav).
func (a *Panel) NavStyle(style NavigationStyle) *Panel {
	a.navStyle = style
	return a
}

// HideTopBar removes the page header when the panel uses left-side navigation
// in the traditional sidebar style (the modern style has no top bar on a
// desktop). What the header holds goes with it: the header actions, the
// notification bell, the theme and sidebar position switchers and the collapse
// button. The user menu, in the sidebar, stays, and so does a phone's header.
// HideTopBar(false) shows it again, unless RevealTopBar made it revealable.
func (a *Panel) HideTopBar(on ...bool) *Panel {
	if len(on) > 0 && !on[0] {
		if a.topBarVisibility == TopBarHidden {
			a.topBarVisibility = TopBarVisible
		}
		return a
	}
	a.topBarVisibility = TopBarHidden
	a.topBarRevealableFn = nil
	return a
}

// RevealTopBar keeps the page header collapsed until the pointer approaches the top of the page
// or Tab reaches one of its controls, in the traditional sidebar style. On a touch screen, which
// has no pointer to approach with, the header stays out. RevealTopBar(false) shows it again,
// unless HideTopBar hid it.
func (a *Panel) RevealTopBar(on ...bool) *Panel {
	if len(on) > 0 && !on[0] {
		if a.topBarVisibility == TopBarRevealable {
			a.topBarVisibility = TopBarVisible
		}
		a.topBarRevealableFn = nil
		return a
	}
	a.topBarVisibility = TopBarRevealable
	a.topBarRevealableFn = nil
	return a
}

// RevealTopBarFn makes the page header revealable when the callback returns true.
func (a *Panel) RevealTopBarFn(fn func(ctx *ctxbase.Context) (bool, error)) *Panel {
	a.topBarRevealableFn = fn
	return a
}

// HideCollapser removes the sidebar collapse button from the page header, and
// the modern sidebar's pin button.
func (a *Panel) HideCollapser(on ...bool) *Panel {
	a.hideCollapser = len(on) == 0 || on[0]
	return a
}

// HideThemeSwitcher removes the built-in light and dark mode control.
func (a *Panel) HideThemeSwitcher(on ...bool) *Panel {
	a.hideThemeSwitcher = len(on) == 0 || on[0]
	return a
}

// HideSidebarSwitcher removes the built-in sidebar position control.
func (a *Panel) HideSidebarSwitcher(on ...bool) *Panel {
	a.hideSidebarSwitcher = len(on) == 0 || on[0]
	return a
}

// SidebarStyle picks how the left sidebar looks and behaves on a desktop.
//
// SidebarModern, the default, keeps the sidebar collapsed to its icons until
// the pointer rests beside it for a moment (passing on the way to the content
// doesn't open it; a tap opens it on a touch screen). It then opens over the
// content, without moving it, and collapses again when the pointer leaves. It
// also opens while the keyboard is in it, and Escape closes it. There is no top
// bar: the sidebar's bottom row, below the user menu, starts with a button that
// pins the sidebar open beside the content (HideCollapser removes it), then
// holds the top bar's controls: header actions and the theme and sidebar
// position switchers. The notifications bell, and header actions marked
// Priority, sit above the user menu instead, as entries like the sidebar's
// links. The row shows one line and opens
// upward to show the rest when hovered or focused. The content sits inset in a
// thin frame of the sidebar's colour, which curves into the open sidebar's
// edge.
//
// SidebarTraditional keeps the sidebar beside the content, full or collapsed
// to its icons, with the top bar above the content; HideTopBar and RevealTopBar
// apply to it. Phones keep a top bar and a drawer in either style. Any other
// value means SidebarModern.
func (a *Panel) SidebarStyle(style SidebarStyle) *Panel {
	a.sidebarStyle = normalSidebarStyle(style)
	return a
}

// SidebarStyleFn picks the sidebar style for each request, for example from
// the signed-in user's settings. It takes precedence over SidebarStyle; a value
// other than SidebarTraditional means SidebarModern. SidebarStyleFn(nil) goes
// back to SidebarStyle.
func (a *Panel) SidebarStyleFn(fn func(ctx *ctxbase.Context) (SidebarStyle, error)) *Panel {
	a.sidebarStyleFn = fn
	return a
}

func (a *Panel) resolveSidebarStyle(w http.ResponseWriter, r *http.Request) SidebarStyle {
	if a.sidebarStyleFn == nil {
		return normalSidebarStyle(a.sidebarStyle)
	}
	ctx := ctxbase.NewContext(r, w)
	return normalSidebarStyle(tools.Call(&ctx, "SidebarStyleFn", a.sidebarStyleFn))
}

func normalSidebarStyle(style SidebarStyle) SidebarStyle {
	if style == SidebarTraditional {
		return SidebarTraditional
	}
	return SidebarModern
}

// Middleware adds HTTP middleware that wraps *every* route under this panel,
// public pages included. It runs first, before PanelMiddleware and
// AuthMiddleware. Use it for cross-cutting concerns like request logging,
// security headers or CSRF. Each call adds to the list: a second call runs
// after the first, never instead of it, so it can't drop a security
// middleware an earlier call listed.
func (a *Panel) Middleware(middleware ...func(next http.Handler) http.Handler) *Panel {
	a.middleware = append(a.middleware, middleware...)
	return a
}

// PanelMiddleware registers middleware for the panel's routes, except pages
// that call both SkipPanel and SkipAuth (such as a bare login page). It runs
// after Middleware and before AuthMiddleware, so the request is not
// authenticated yet: use it for handling that must also wrap what the auth
// middleware answers (ErrorPages, Spa, Compression). Permission checks that
// need the user belong in AuthMiddleware or a page's Authorize. Order matters:
// list Lang before Spa, which renders the page shell with the request it
// receives. Each call adds to the list, as Middleware does.
func (a *Panel) PanelMiddleware(middleware ...func(next http.Handler) http.Handler) *Panel {
	a.panelMiddleware = append(a.panelMiddleware, middleware...)
	return a
}

// AuthMiddleware registers middleware responsible for authenticating the
// request and populating the auth context. It runs last, after Middleware and
// PanelMiddleware, on every panel route except pages marked SkipAuth.
// Typically a single session-validation middleware, followed by any
// panel-wide check that needs the user. Each call adds to the list, as
// Middleware does.
func (a *Panel) AuthMiddleware(middleware ...func(next http.Handler) http.Handler) *Panel {
	a.authMiddleware = append(a.authMiddleware, middleware...)
	return a
}

// ownMiddleware copies a middleware list, so appending to the copy never
// writes into the original's array: a list shared between tiers or panels
// would otherwise have each addition overwrite the last.
func ownMiddleware(middleware []func(next http.Handler) http.Handler) []func(next http.Handler) http.Handler {
	return append([]func(next http.Handler) http.Handler(nil), middleware...)
}

func (a *Panel) ThemePath(path string) *Panel {
	a.themePath = path
	return a
}

// The routes the user menu and the header actions add, so that replacing
// either drops the routes of what it replaced.
const (
	userMenuRoutes      = "panel/user-menu"
	headerActionsRoutes = "panel/header-actions"
)

func (a *Panel) UserMenu(menu *menu.MenuResolvable[*ctxpanel.PanelMenu, any]) *Panel {
	a.UserMenuObj = menu
	a.Actionable.RemoveSource(userMenuRoutes)
	a.Actionable.PrefixedSubActionableFrom(userMenuRoutes, "", menu.Actionable)
	return a
}

// HeaderActions replaces the panel's header actions with the provided set.
func (a *Panel) HeaderActions(actions ...*actions.ActionResolvable[*ctxaction.Action, *ctxaction.Action, any]) *Panel {
	a.Actionable.RemoveSource(headerActionsRoutes)
	for _, act := range actions {
		a.Actionable.PrefixedSubActionableFrom(headerActionsRoutes, "", act.Actionable)
	}
	a.HeaderActionsArr = actions
	return a
}

// PersistedNotifications enables the inbox for this panel. Application boot
// normally supplies it through IridiumApp.PersistedNotifications.
func (a *Panel) PersistedNotifications(centre notification.PersistedCentre) *Panel {
	a.persistedNotifications = centre
	return a
}

// Getters
func (a *Panel) GetID() string {
	return a.id
}

func (a *Panel) GetPath() string {
	return a.path
}

func (a *Panel) GetResources() []resource.INavigableResource {
	var resourceCallBack []resource.INavigableResource
	for _, r := range a.resources {
		resourceCallBack = append(resourceCallBack, r)
	}
	return resourceCallBack
}

// GetPanelPages returns the pages registered through PanelItems that make up
// the panel's sidebar/navigation. For the standalone pages set via
// StandalonePages, see GetStandalonePages.
func (a *Panel) GetPanelPages() []pages.IPanelPage {
	var pages []pages.IPanelPage
	for _, p := range a.panelPages {
		pages = append(pages, p)
	}
	return pages
}

// GetStandalonePages returns the chrome-less pages registered via
// StandalonePages.
func (a *Panel) GetStandalonePages() []page.IPage {
	return a.pages
}

func (a *Panel) GetNavStyle() NavigationStyle {
	return a.navStyle
}

func (a *Panel) GetMiddleware() []func(next http.Handler) http.Handler {
	return a.middleware
}

func (a *Panel) GetAuthMiddleware() []func(next http.Handler) http.Handler {
	return a.authMiddleware
}

func (a *Panel) GetPanelMiddleware() []func(next http.Handler) http.Handler {
	return a.panelMiddleware
}

func (a *Panel) generateStack() *wrapper.PanelMuxStack {
	if a.muxStack != nil {
		return a.muxStack
	}

	subMux := http.NewServeMux()
	a.subMux = subMux

	// Mux-generated 404 and 405 responses have no registered route to supply
	// middleware. Give them the panel's response handling without authentication.
	unmatched := tools.ChainHandlers(subMux, append(ownMiddleware(a.middleware), a.panelMiddleware...)...)
	panelHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, pattern := subMux.Handler(r); pattern == "" {
			unmatched.ServeHTTP(w, r)
			return
		}
		subMux.ServeHTTP(w, r)
	})

	// Inject panel into context before stripping the prefix
	mountHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if a.appContext != nil {
			r = r.WithContext(a.appContext(r.Context()))
		}
		if loadNewBuild(w, r) || redirectCrossPanelNavigation(w, r, a) {
			return
		}
		ctx := sse.WithRequested(r.Context(), time.Now())
		if a.SSEBroker != nil {
			// The broker the panel's streams are on: the app's, or its own.
			ctx = sse.NewContext(ctx, a.SSEBroker)
		}
		if a.persistedNotifications != nil {
			// The centre Persist and the notification actions use: the
			// app's, or the panel's own.
			ctx = notification.NewCentreContext(ctx, a.persistedNotifications)
		}
		ctx = context.WithValue(ctx, ctxkeys.Panel, a)
		ctx = context.WithValue(ctx, ctxkeys.PanelPath, a.path)
		// A record page and the form on it look the same record up; the
		// request asks the driver once.
		ctx = driver.WithRecordMemo(ctx)
		if r.URL.Path == a.path {
			r = r.Clone(ctx)
			r.URL.Path += "/"
		} else {
			r = r.WithContext(ctx)
		}
		// Everything that asks who the user is, from the middleware before
		// the auth middleware to the page shell's templates, asks the app's
		// guard once.
		r = guard.WithMemo(config.From(ctx).Guard, r)
		http.StripPrefix(a.path, panelHandler).ServeHTTP(w, r)
	})

	base := wrapper.NewGeneralMux(a.baseMux).ObserveRoutes("", a.routeObserver)
	base.Handle(a.path+"/{path...}", mountHandler)
	base.Handle(a.path, mountHandler)

	routeMux := wrapper.NewGeneralMux(subMux).ObserveRoutes(a.path, a.routeObserver)
	if a.appContext != nil {
		routeMux.InContext(a.appContext(context.Background()))
	}
	a.routeMux = routeMux
	a.muxStack = a.muxTiers()
	return a.muxStack
}

// muxTiers returns the panel's tiers of middleware on its routes, with first
// ahead of the panel's and the auth middleware. Its login page's are the same,
// on routes that mark each request ahead of any middleware that may ask for a
// sign-in: whichever does, it lets a guest through to that page.
func (a *Panel) muxTiers(first ...func(http.Handler) http.Handler) *wrapper.PanelMuxStack {
	stack := a.tiers(a.routeMux, first...)
	asked := slices.Concat(a.middleware, a.panelMiddleware, a.authMiddleware)
	stack.Login = a.tiers(a.routeMux.WithMiddleware(markLoginPage, page.MarkOpen(letsThrough(asked))), first...)
	return stack
}

// markLoginPage marks each request as one of the panel's login page.
func markLoginPage(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxkeys.LoginPage, true)))
	})
}

// tiers returns the panel's tiers on mux. One that skips middleware marks each
// request with it, ahead of any that may show the panel around a page. Each
// ends in the middleware that writes a response's toasts, which goes beneath
// Compression.
func (a *Panel) tiers(mux wrapper.IMux, first ...func(http.Handler) http.Handler) *wrapper.PanelMuxStack {
	signIn := slices.Concat(a.panelMiddleware, a.authMiddleware)
	tier := func(mux wrapper.IMux, middleware ...func(http.Handler) http.Handler) wrapper.IMux {
		return mux.WithMiddleware(a.middleware...).WithMiddleware(first...).WithMiddleware(middleware...).
			WithMiddleware(notification.InResponse)
	}
	return &wrapper.PanelMuxStack{
		Root:  tier(mux.WithMiddleware(page.MarkOpen(letsThrough(signIn)))),
		Panel: tier(mux.WithMiddleware(page.MarkOpen(letsThrough(a.authMiddleware))), a.panelMiddleware...),
		Auth:  tier(mux, signIn...),
	}
}

func (a *Panel) registerPages() {
	a.generateStack()
	for _, p := range a.pages {
		// The routes of the pages beneath it start with its own.
		if panelPage, ok := p.(pages.IPanelPage); ok {
			panelPage.CompileRoute("")
		}
	}
	// The same tiers, with every request marked as a standalone page first,
	// so panel middleware (Spa) can tell it renders a document of its own.
	standalone := a.muxTiers(page.MarkStandalone)
	for _, p := range a.pages {
		p.RegisterRoutes(standalone.MuxFor(p))
	}
}

func (a *Panel) registerPanelItems() {
	stack := a.generateStack()
	for _, item := range a.panelItems {
		if panelPage, ok := item.(pages.IPanelPage); ok {
			panelPage.CompileRoute("")
			panelPage.RegisterRoutes(stack.MuxFor(panelPage))
			continue
		}
		if group, ok := item.(pages.IPanelNavGroup); ok {
			group.NestUnder("")
		}
		if tiered, ok := item.(wrapper.TieredRegisterer); ok {
			tiered.RegisterTieredRoutes(stack)
			continue
		}
		item.RegisterRoutes(stack.Auth)
	}
}

// logHiddenTopBar warns at startup about a panel whose hidden top bar takes
// controls with it that the app asked for.
func (a *Panel) logHiddenTopBar() {
	traditional := a.sidebarStyle == SidebarTraditional || a.sidebarStyleFn != nil
	if a.topBarVisibility != TopBarHidden || a.topBarRevealableFn != nil || a.navStyle != NavLeft || !traditional {
		return
	}
	var gone []string
	if len(a.HeaderActionsArr)+len(a.HeaderTemplComponents) > 0 {
		gone = append(gone, "header actions")
	}
	if a.persistedNotifications != nil {
		gone = append(gone, "notification bell")
	}
	if len(gone) == 0 {
		return
	}
	logger.Warn("The panel at %s hides its top bar (HideTopBar), so with the traditional sidebar a desktop shows no %s. RevealTopBar keeps the bar within reach, and SidebarModern shows its controls in the sidebar.", a.path, strings.Join(gone, " or "))
}

func (a *Panel) RegisterRoutes() {
	a.logHiddenTopBar()
	a.generateStack()
	a.registerPages()
	a.registerPanelItems()
	a.registerSSE()
	a.registerPersistedNotificationRoutes()
	a.registerNotificationActionRoutes()
	a.registerNavRoutes()

	// Register all nested actions
	a.Execute(a.generateStack().Auth)
	a.registerHome()
}

func (a *Panel) registerSSE() {
	if a.SSEBroker != nil {
		logger.Warn("SSE already registered. Please register it only once per panel :)")
		return
	}

	// The app's panels share its broker; a panel served without an app has
	// its own.
	if a.appContext != nil {
		a.SSEBroker = sse.From(a.appContext(context.Background()))
	}
	if a.SSEBroker == nil {
		a.SSEBroker = sse.NewBroker().Start()
	}

	stream := tools.ChainHandlers(a.SSEBroker, a.sseMiddleware...)
	// Mount on the root tier so panel-wide middleware (recovery, CSRF, ...)
	// applies while anonymous clients such as the login page can still
	// connect. The auth tier then decides whether a connection may receive
	// broadcasts.
	a.generateStack().Root.Handle("GET "+routes.SSERoute, a.authorizeSSE(stream))
}

// authorizeSSE runs the panel and auth middleware against a discarded
// response. Requests that make it through are streamed as authorized, with the
// request context those middleware produced; everyone else is streamed as an
// anonymous connection that only receives events targeted at their session or
// user. The check runs again on the stream's request every Streams.Recheck of
// the app's config, and a stream it no longer gives the same answer (the
// session expired, the user lost access) asks the page to reconnect. While the
// middleware fails, as it does when the guard can't reach its database, nobody
// can say whose stream it is: the page is told to try again later.
func (a *Panel) authorizeSSE(stream http.Handler) http.Handler {
	chain := make([]func(http.Handler) http.Handler, 0, len(a.panelMiddleware)+len(a.authMiddleware))
	chain = append(chain, a.panelMiddleware...)
	chain = append(chain, a.authMiddleware...)

	identify := func(r *http.Request) (*http.Request, sseIdentity) {
		// The page opens its stream by itself, and the stream checks itself:
		// neither keeps the session of someone who has left.
		r = r.Clone(r.Context())
		r.Header.Set(routes.BackgroundHeader, "true")
		var authorized *http.Request
		broker := sse.From(r.Context())
		probe := tools.ChainHandlers(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			authorized = r.WithContext(sse.NewContext(r.Context(), broker))
		}), chain...)
		// Without a broker: the cookies the middleware sets here never reach
		// the browser, so CSRF would find the browser's new user at every
		// check, and end its other streams each time.
		answer := &discardResponseWriter{header: http.Header{}}
		probe.ServeHTTP(answer, r.WithContext(sse.NewContext(r.Context(), nil)))

		identity := sseIdentity{authorized: authorized != nil, unknown: authorized == nil && answer.status >= http.StatusInternalServerError}
		subject := r
		if authorized != nil {
			subject = authorized
		}
		// The user the broker registers the stream for (ctx.User reads the
		// session when no middleware has set one).
		ctx := ctxbase.NewContext(subject, &discardResponseWriter{header: http.Header{}})
		if account, ok := ctx.User(); ok {
			identity.userID = account.GetID()
		}
		return authorized, identity
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The middleware may keep state on the request they are given; each
		// check starts from a copy of the request as it arrived.
		original := r.Clone(r.Context())
		authorized, identity := identify(r)
		if identity.unknown {
			w.Header().Set("Retry-After", "5")
			i18n.Error(r.Context(), w, "errors.sse_unavailable", http.StatusServiceUnavailable)
			return
		}

		request := r
		if authorized != nil {
			request = sse.WithAuthorized(authorized)
			// The stream goes by the cookies the browser still has, so that
			// CSRF ends it with the browser's others.
			request.Header["Cookie"] = original.Header["Cookie"]
		}
		if identity != (sseIdentity{}) {
			request = sse.WithRecheck(request, func() bool {
				// The guard is asked again: its answer for the request
				// that opened the stream is kept with it.
				_, now := identify(original.Clone(guard.Forget(original.Context())))
				return now == identity
			})
		}
		stream.ServeHTTP(w, request)
	})
}

// sseIdentity is what a stream is registered with: whether it receives the
// panel's broadcasts, and whose messages it receives. unknown says that the
// middleware failed, so nobody can say.
type sseIdentity struct {
	authorized bool
	userID     string
	unknown    bool
}

// discardResponseWriter swallows whatever the auth probe writes (redirects,
// error pages, cookies) so only the SSE stream reaches the client. It keeps the
// status.
type discardResponseWriter struct {
	header http.Header
	status int
}

func (d *discardResponseWriter) Header() http.Header         { return d.header }
func (d *discardResponseWriter) Write(b []byte) (int, error) { return len(b), nil }
func (d *discardResponseWriter) WriteHeader(status int)      { d.status = status }

// SSE sets the middleware of the panel's server-sent events stream (at
// <path> + routes.SSERoute), which carries live table refreshes and
// notifications. The stream is registered for every panel whether or not
// SSE is called; it only adds middleware.
func (a *Panel) SSE(middleware ...func(next http.Handler) http.Handler) *Panel {
	a.sseMiddleware = ownMiddleware(middleware)
	return a
}

// Top Menu

// NavTopTitle sets the title in the panel's top menu. Without one (or with
// ""), the app's AppName is shown, read when the panel renders.
func (a *Panel) NavTopTitle(title string) *Panel {
	a.NavTopMenu.TitleStr = title
	return a
}

// NavTopDescription sets the description under the title. Without one (or
// with ""), the app's AppDescription is shown.
func (a *Panel) NavTopDescription(description string) *Panel {
	a.NavTopMenu.DescriptionStr = description
	return a
}

// NavTopIcon sets the icon in the panel's top menu. Without one, the app's
// AppIcon is shown.
func (a *Panel) NavTopIcon(icon *icon.Icon) *Panel {
	a.NavTopMenu.IconObj = icon
	return a
}

// NavTopLink sets where the top menu links. The URL is used as written, not
// relative to the panel's path as PanelNavLink and Redirect are: give the
// full path ("/admin") or another site's URL.
func (a *Panel) NavTopLink(link string) *Panel {
	a.NavTopMenu.LinkStr = link
	return a
}

// NavTopCallback runs a standard panel action when the application icon is clicked.
func (a *Panel) NavTopCallback(fn func(ctx *ctxaction.Action) error) *Panel {
	action := NewHeaderAction("nav-top").Callback(fn)
	a.navTopAction = action
	a.Actionable.SubActionable(action.Actionable)
	return a
}

func (a *Panel) NavTopAttributes(attributes templ.Attributes) *Panel {
	a.NavTopMenu.Attributes = attributes
	return a
}
func (a *Panel) NavTopHidden(on ...bool) *Panel {
	a.NavTopMenu.HiddenBool = len(on) == 0 || on[0]
	return a
}

// AppContext gives the panel's requests the app the panel belongs to:
// attach is the app's Context. The app's RegisterPanels sets it, so an app
// doesn't call it.
func (a *Panel) AppContext(attach func(context.Context) context.Context) *Panel {
	a.appContext = attach
	return a
}

// ObserveRoutes reports the panel mount and the full patterns registered on its submux.
func (a *Panel) ObserveRoutes(observer func(string)) *Panel {
	if a.muxStack != nil {
		panic("panel: route observation must be configured before registration")
	}
	a.routeObserver = observer
	return a
}
