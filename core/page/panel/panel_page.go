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

func (ppr *PanelPageResolvable[PageContext, T]) GetCarrier() *traits.Actionable {
	return ppr.Carrier
}

func (ppr *PanelPageResolvable[PageContext, T]) RegisterRoutes(mux wrapper.IMux) {
	// Register any nested actions apart of this page that were carried up via the Actionable trait
	ppr.Carrier.Execute(mux)
	for _, w := range ppr.HeaderWidgetsArr {
		w.RegisterRoutes(mux)
	}
	ppr.Carrier.Execute(mux)
}

func (cpp *PanelPageResolvable[PageContext, T]) GetSubPages() []IPanel.IPanelPage {
	return cpp.SubPages
}

func (cpp *PanelPageResolvable[PageContext, T]) GetNavSubPages() []IPanel.IPanelNavElement {
	var navSubPages = make([]IPanel.IPanelNavElement, len(cpp.SubPages))
	for i, sp := range cpp.SubPages {
		navSubPages[i] = sp
	}
	return navSubPages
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
	ContentSizeEnum    enum.PageSize
}
