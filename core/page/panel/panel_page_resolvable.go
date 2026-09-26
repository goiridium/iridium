package panel

import (
	"net/http"
	"strings"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/action/traits"
	iridiumContext "github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/page/panel/IPanel"
	"github.com/iridiumgo/iridium/core/routes"
	"github.com/iridiumgo/iridium/core/tools"
	"github.com/iridiumgo/iridium/core/widget"
	"github.com/iridiumgo/iridium/i18n"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type PanelPageResolvable[PageContext iridiumContext.CustomContext, T core.Model] struct {
	*IPanel.PanelNavElement
	*IPanel.PanelPageTab
	Carrier             *traits.Actionable
	TitleStr            tools.Resolvable[PageContext, string]
	DescriptionStr      tools.Resolvable[PageContext, string]
	HasBreadcrumbsBool  tools.Resolvable[PageContext, bool]
	HeaderActionsArr    []actions.IActionResolvable[T]
	HeaderWidgetsArr    []widget.IWidgetResolvable
	FooterWidgetsArr    []widget.IWidgetResolvable
	HeaderColumnsMap    tools.Resolvable[PageContext, map[string]int]
	FooterColumnsMap    tools.Resolvable[PageContext, map[string]int]
	ContentSizeEnum     tools.Resolvable[PageContext, enum.PageSize]
	VerticalPaddingStr  tools.Resolvable[PageContext, enum.PageVerticalPadding]
	AttributesObj       templ.Attributes
	HeaderAttributesObj templ.Attributes
	HeaderComponentsArr []templ.Component
	SubPages            []IPanel.IPanelPage
	NestedPageGroups    []IPanel.NestedPageGroup
}

func (ppr *PanelPageResolvable[PageContext, T]) GetSlug() string {
	return ppr.PanelNavElement.GetSlug()
}

// URL resolves this page's compiled route for a request. Explicit values
// override inherited path parameters, which is useful for previous/next links.
func (ppr *PanelPageResolvable[PageContext, T]) URL(r *http.Request, values ...routes.Value) (string, error) {
	return routes.Resolve(ppr.GetSlug(), r, values...)
}

func (ppr *PanelPageResolvable[PageContext, T]) IsPanelGroupChild() {}

// addNavigationAccessCheck adds a CanAccess predicate to the sidebar lock.
// Every check must pass, as on the page's routes.
func addNavigationAccessCheck(nav *IPanel.PanelNavElement, fn func(ctx *ctxPanel.PanelPage) bool) {
	previous := nav.NavigationAccessBool
	tools.SetFieldValue(&nav.NavigationAccessBool, func(ctx *ctxPanel.PanelPage) bool {
		return previous.Get(ctx) && fn(ctx)
	})
}

// denyPageAccess answers a request that a page's CanAccess check refused,
// with the same access-denied error as actions and other denials.
func denyPageAccess(w http.ResponseWriter, r *http.Request) {
	i18n.Error(r.Context(), w, "errors.forbidden", http.StatusForbidden)
}

func NewPanelPage[PageContext iridiumContext.CustomContext, T core.Model](name string, slug string, actionable *traits.Actionable) *PanelPageResolvable[PageContext, T] {
	RegisterPageResolvers[T]()
	slug = routes.Slugify(slug)
	a := traits.NewActionable()
	a.PrefixedSubActionable(slug, actionable)
	return &PanelPageResolvable[PageContext, T]{
		PanelNavElement:     IPanel.NewPanelNavElement(name, slug),
		PanelPageTab:        IPanel.NewPanelPageTab(name),
		Carrier:             a,
		ContentSizeEnum:     tools.Resolvable[PageContext, enum.PageSize]{IsStatic: true, StaticValue: config.Config.DefaultScreenSize},
		VerticalPaddingStr:  tools.Resolvable[PageContext, enum.PageVerticalPadding]{IsStatic: true, StaticValue: enum.PageVerticalPaddingDefault},
		AttributesObj:       templ.Attributes{},
		HeaderAttributesObj: templ.Attributes{},
		HeaderComponentsArr: []templ.Component{},
	}
}

func (ppr *PanelPageResolvable[PageContext, T]) GetHeaderWidgets() []widget.IWidgetResolvable {
	return ppr.HeaderWidgetsArr
}
func (ppr *PanelPageResolvable[PageContext, T]) GetFooterWidgets() []widget.IWidgetResolvable {
	return ppr.FooterWidgetsArr
}

func (ppr *PanelPageResolvable[PageContext, T]) GetCarrier() *traits.Actionable {
	return ppr.Carrier
}

func (ppr *PanelPageResolvable[PageContext, T]) setSubPages(pages []IPanel.IPanelPage) {
	ppr.SubPages = pages
	ppr.NavigationChildren = make([]IPanel.IPanelNavElement, 0, len(pages))
	for _, child := range pages {
		ppr.NavigationChildren = append(ppr.NavigationChildren, child)
	}
	ppr.shareTabsWithSubPages(pages)
}

func (ppr *PanelPageResolvable[PageContext, T]) addNestedPages(segment string, pages []IPanel.IPanelPage) {
	segment = strings.Trim(routes.Slugify(segment), "/")
	if segment == "" || strings.ContainsAny(segment, "{}") {
		panic("nested page segment must be a non-empty static path segment")
	}
	ppr.NestedPageGroups = append(ppr.NestedPageGroups, IPanel.NestedPageGroup{
		Segment: segment,
		Pages:   pages,
	})
}

// shareTabsWithSubPages publishes the tab list (parent + each sub-page) onto
// the parent and every sub-page so they all render the same tab strip. Called
// by the SubPages(...) setters on each panel page variant.
func (ppr *PanelPageResolvable[PageContext, T]) shareTabsWithSubPages(pages []IPanel.IPanelPage) {
	if len(pages) == 0 {
		ppr.PanelPageTab.SetPageTabs(nil)
		return
	}
	tabs := make([]IPanel.IPanelPageTab, 0, len(pages)+1)
	tabs = append(tabs, ppr)
	for _, p := range pages {
		tabs = append(tabs, p)
	}
	ppr.PanelPageTab.SetPageTabs(tabs)
	for _, p := range pages {
		p.SetPageTabs(tabs)
	}
}

// RegisterCarrier registers the nested actions that were carried up via the
// Actionable trait (e.g. header actions). The carrier's route segments already
// include this page's slug, so it must be executed on the page's parent-scoped
// mux — NOT a mux already prefixed with this page's own slug, or the slug would
// appear twice in the route.
func (ppr *PanelPageResolvable[PageContext, T]) RegisterCarrier(mux wrapper.IMux) {
	ppr.Carrier.Execute(mux)
}

// RegisterWidgets registers this page's header/footer widgets, nesting each
// widget's routes under the page's own (fully composed) slug. Because a widget
// renders its client URL from the same slug it registers under, baking the page
// slug into the widget slug keeps server route and client URL in sync and
// prevents slug collisions between sibling sub-pages (e.g. two sub-pages each
// with a widget "events" become /a/events and /b/events).
func (ppr *PanelPageResolvable[PageContext, T]) RegisterWidgets(mux wrapper.IMux, pageSlug string) {
	// A page mounted at the panel root has slug "/", which would otherwise
	// compose "//widget" — an unclean pattern net/http refuses to register.
	pageSlug = strings.TrimSuffix(pageSlug, "/")
	register := func(w widget.IWidgetResolvable) {
		w.SetSlug(pageSlug + w.GetSlug())
		// A hidden widget is left off the page, and its routes (data, rows,
		// forms, actions) refuse the request too. Hidden may depend on the
		// user, so it is checked on every request.
		routes := mux
		if hideable, ok := w.(hiddenForRequest); ok {
			routes = mux.WithMiddleware(refuseHiddenWidget(hideable))
		}
		if aw, ok := w.(interface{ GetActionable() *traits.Actionable }); ok {
			traits.NewActionable().PrefixedSubActionable(w.GetSlug(), aw.GetActionable()).Execute(routes)
		}
		w.RegisterRoutes(routes)
	}

	for _, w := range ppr.HeaderWidgetsArr {
		register(w)
	}
	for _, w := range ppr.FooterWidgetsArr {
		register(w)
	}
}

// hiddenForRequest is a widget that can tell whether it is hidden for a
// request. Every built-in widget can, through widget.WidgetResolvable.
type hiddenForRequest interface {
	HiddenFor(w http.ResponseWriter, r *http.Request) bool
}

// refuseHiddenWidget answers a request to a widget that is hidden for it the
// way a failed action Can check does.
func refuseHiddenWidget(w hiddenForRequest) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			if w.HiddenFor(rw, r) {
				i18n.Error(r.Context(), rw, "errors.forbidden", http.StatusForbidden)
				return
			}
			next.ServeHTTP(rw, r)
		})
	}
}

func (cpp *PanelPageResolvable[PageContext, T]) GetSubPages() []IPanel.IPanelPage {
	return cpp.SubPages
}

func (cpp *PanelPageResolvable[PageContext, T]) GetNestedPageGroups() []IPanel.NestedPageGroup {
	return cpp.NestedPageGroups
}

func (cpp *PanelPageResolvable[PageContext, T]) compileChildren(parent string) {
	for _, child := range cpp.SubPages {
		child.CompileRoute(parent)
	}
	for _, group := range cpp.NestedPageGroups {
		groupParent := routes.Join(parent, group.Segment)
		for _, child := range group.Pages {
			child.CompileRoute(groupParent)
		}
	}
}

func (cpp *PanelPageResolvable[PageContext, T]) registerChildren(mux wrapper.IMux) {
	for _, child := range cpp.SubPages {
		child.RegisterRoutes(mux)
	}
	for _, group := range cpp.NestedPageGroups {
		for _, child := range group.Pages {
			child.RegisterRoutes(mux)
		}
	}
}

// Resolve will resolve the panelpageresolvable to its concrete form including all resolvable components like widgets and actions.
func (ppr *PanelPageResolvable[PageContext, T]) Resolve(ctx PageContext) *PanelPageConcrete {
	return bootstrap.MustResolveConcreteWithContext[*PanelPageResolvable[PageContext, T], *PanelPageConcrete, PageContext](
		ctx, resolvers.BasePanelPageResolver, ppr,
	)
}

type PanelPageConcrete struct {
	TitleStr            string
	DescriptionStr      string
	HasBreadcrumbsBool  bool
	HeaderActionsArr    []actions.IActionConcrete
	HeaderWidgetsArr    []widget.IWidgetConcrete
	FooterWidgetsArr    []widget.IWidgetConcrete
	HeaderColumnsMap    map[string]int
	FooterColumnsMap    map[string]int
	ContentSizeEnum     enum.PageSize
	VerticalPaddingStr  enum.PageVerticalPadding
	AttributesObj       templ.Attributes
	HeaderAttributesObj templ.Attributes
	HeaderComponentsArr []templ.Component
	PageTabsArr         []PageTabConcrete
}

// PageTabConcrete is a single tab rendered above a panel page. It links to
// either the parent page or one of its sub-pages, with IsActive set when the
// current request is for that tab's URL.
type PageTabConcrete = IPanel.PageTabConcrete
