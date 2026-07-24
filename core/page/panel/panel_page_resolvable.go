package panel

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/attributes/shortcuts"
	iridiumContext "github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/page/panel/IPanel"
	"github.com/iridiumgo/iridium/core/routes"
	"github.com/iridiumgo/iridium/core/tools"
	"github.com/iridiumgo/iridium/core/widget"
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
}

func (ppr *PanelPageResolvable[PageContext, T]) GetSlug() string {
	return ppr.PanelNavElement.GetSlug()
}

func (ppr *PanelPageResolvable[PageContext, T]) IsPanelGroupChild() {}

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
	register := func(w widget.IWidgetResolvable) {
		w.SetSlug(pageSlug + w.GetSlug())
		if aw, ok := w.(interface{ GetActionable() *traits.Actionable }); ok {
			ppr.Carrier.PrefixedSubActionable(w.GetSlug(), aw.GetActionable())
		}
		w.RegisterRoutes(mux)
	}

	for _, w := range ppr.HeaderWidgetsArr {
		register(w)
	}
	for _, w := range ppr.FooterWidgetsArr {
		register(w)
	}
}

// nestUnder rewrites a sub-page (and all of its descendants) to live under the
// given parent slug, mirroring how resources nest their pages (see
// resource.Pages). Nesting is done by baking the parent slug into each page's
// slug and header-action route segments — the same data the server registers
// and the client renders from — so both stay in sync at any depth. Widgets are
// handled separately at registration time (RegisterWidgets) once the page slug
// is fully composed.
func nestUnder(parentSlug string, p IPanel.IPanelPage) {
	p.Slug(parentSlug + p.GetSlug())
	p.GetCarrier().Prefix(parentSlug)
	// Use p's now-updated slug (not the original parentSlug) so that
	// grandchildren accumulate the full ancestry:
	// A → nestUnder("/a", B) → B.slug="/a/b" → nestUnder("/a/b", C) → C.slug="/a/b/c"
	// Previously passing parentSlug gave C "/a/c" instead of "/a/b/c".
	for _, child := range p.GetSubPages() {
		nestUnder(p.GetSlug(), child)
	}
}

func (cpp *PanelPageResolvable[PageContext, T]) GetSubPages() []IPanel.IPanelPage {
	return cpp.SubPages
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
type PageTabConcrete struct {
	Name         string
	URL          string
	IconObj      *icon.Icon
	Shortcut     *shortcuts.Shortcut
	HideShortcut bool
	IsActive     bool
}
