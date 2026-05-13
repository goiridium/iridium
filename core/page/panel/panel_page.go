package panel

import (
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/action/traits"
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
	Carrier            *traits.Actionable
	TitleStr           tools.Resolvable[PageContext, string]
	DescriptionStr     tools.Resolvable[PageContext, string]
	HasBreadCrumbsBool tools.Resolvable[PageContext, bool]
	HeaderActionsArr   []actions.IActionResolvable[T]
	HeaderWidgetsArr   []widget.IWidgetResolvable
	FooterWidgetsArr   []widget.IWidgetResolvable
	ContentSizeEnum    tools.Resolvable[PageContext, enum.PageSize]
}

func (ppr *PanelPageResolvable[PageContext, T]) GetName() string {
	return ppr.NavName
}

func (ppr *PanelPageResolvable[PageContext, T]) GetSlug() string {
	return ppr.NavSlug
}

func NewPanelPage[PageContext iridiumContext.CustomContext, T core.Model](name string, slug string, actionable *traits.Actionable) *PanelPageResolvable[PageContext, T] {
	RegisterPageResolvers[T]()
	slug = routes.Slugify(slug)
	a := traits.NewActionable()
	a.PrefixedSubActionable(slug, actionable)
	return &PanelPageResolvable[PageContext, T]{
		PanelNavElement: IPanel.NewPanelNavElement(name, slug),
		Carrier:         a,
		ContentSizeEnum: tools.Resolvable[PageContext, enum.PageSize]{IsStatic: true, StaticValue: config.Config.DefaultScreenSize},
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
		ppr.PanelNavElement.SetPageTabs(nil)
		return
	}
	tabs := make([]IPanel.IPanelNavElement, 0, len(pages)+1)
	tabs = append(tabs, ppr.PanelNavElement)
	for _, p := range pages {
		tabs = append(tabs, p)
	}
	ppr.PanelNavElement.SetPageTabs(tabs)
	for _, p := range pages {
		p.SetPageTabs(tabs)
	}
}

func (ppr *PanelPageResolvable[PageContext, T]) RegisterRoutes(mux wrapper.IMux) {
	// Register any nested actions apart of this page that were carried up via the Actionable trait
	ppr.Carrier.Execute(mux)
	for _, w := range ppr.HeaderWidgetsArr {
		w.RegisterRoutes(mux)
	}
	for _, w := range ppr.FooterWidgetsArr {
		w.RegisterRoutes(mux)
	}
	ppr.Carrier.Execute(mux)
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
	*IPanel.PanelNavElement
	TitleStr           string
	NavigationIcon     *icon.Icon
	SubPagesArr        []PanelPageConcrete
	DescriptionStr     string
	HasBreadCrumbsBool bool
	HeaderActionsArr   []actions.IActionConcrete
	IconObj            *icon.Icon
	HeaderWidgetsArr   []widget.IWidgetConcrete
	FooterWidgetsArr   []widget.IWidgetConcrete
	ContentSizeEnum    enum.PageSize
	PageTabsArr        []PageTabConcrete
}

// PageTabConcrete is a single tab rendered above a panel page. It links to
// either the parent page or one of its sub-pages, with IsActive set when the
// current request is for that tab's URL.
type PageTabConcrete struct {
	Name     string
	URL      string
	IconObj  *icon.Icon
	IsActive bool
}
