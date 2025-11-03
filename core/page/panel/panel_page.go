package panel

import (
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/action/traits"
	iridiumContext "github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/layout/navigation"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/util"
	"github.com/iridiumgo/iridium/core/widget"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type PanelPageResolvable[PageContext iridiumContext.CustomContext] struct {
	*page.Navigable
	Carrier            *traits.Actionable
	TitleStr           util.Resolvable[PageContext, string]
	SubPagesArr        []page.IPanelPage
	DescriptionStr     util.Resolvable[PageContext, string]
	HasBreadCrumbsBool util.Resolvable[PageContext, bool]
	HeaderActionsArr   []*actions.ActionResolvable[PageContext, PageContext]
	HeaderWidgetsArr   []widget.IWidgetResolvable
}

func NewPanelPage[PageContext iridiumContext.CustomContext](name string, slug string) *PanelPageResolvable[PageContext] {
	return &PanelPageResolvable[PageContext]{
		Navigable: &page.Navigable{
			NavSlug: slug,
			NavName: name,
		},
		Carrier: traits.NewActionable(),
	}
}

func (ppr *PanelPageResolvable[PageContext]) GetHeaderWidgets() []widget.IWidgetResolvable {
	return ppr.HeaderWidgetsArr
}

func (ppr *PanelPageResolvable[PageContext]) GetCarrier() *traits.Actionable {
	return ppr.Carrier
}

func (ppr *PanelPageResolvable[PageContext]) RegisterRoutes(mux wrapper.IMux) {
	// Register any nested actions apart of this page that were carried up via the Actionable trait
	ppr.Carrier.Execute(mux)
}

func (cpp *PanelPageResolvable[PageContext]) GetSubPages() []page.IPanelPage {
	return cpp.SubPagesArr
}

func (cpp *PanelPageResolvable[PageContext]) GetNavSubPages() []navigation.INavigationElement {
	var navSubPages = make([]navigation.INavigationElement, len(cpp.SubPagesArr))
	for i, sp := range cpp.SubPagesArr {
		navSubPages[i] = sp
	}
	return navSubPages
}

// Resolve will resolve the panelpageresolvable to its concrete form including all resolvable components like widgets and actions.
func (ppr *PanelPageResolvable[PageContext]) Resolve(ctx PageContext) *PanelPageConcrete {
	var headerActions = make([]*actions.ActionConcrete, 0, len(ppr.HeaderActionsArr))
	for _, a := range ppr.HeaderActionsArr {
		headerActions = append(headerActions, a.ResolveRaw(ctx.GetWriter(), ctx.GetRequest()))
	}

	var widgets = make([]widget.IWidgetConcrete, 0, len(ppr.HeaderWidgetsArr))
	for _, wid := range ppr.HeaderWidgetsArr {
		widgets = append(widgets, wid.ResolveViaRequest(ctx.GetRequest(), ctx.GetWriter()))
	}

	//var subPages = make([]PanelPageConcrete, 0, len(ppr.SubPagesArr))
	//for _, sp := range ppr.SubPagesArr {
	//	subPages = append(subPages, *sp.Resolve(ctx))
	//}

	return &PanelPageConcrete{
		Navigable: ppr.Navigable,
		//Carrier: ppr.Carrier,
		TitleStr: ppr.TitleStr.Get(ctx),
		//SubPagesArr:        subPages,
		DescriptionStr:     ppr.DescriptionStr.Get(ctx),
		HasBreadCrumbsBool: ppr.HasBreadCrumbsBool.Get(ctx),
		HeaderActionsArr:   headerActions,
		HeaderWidgetsArr:   widgets,
	}
}

type PanelPageConcrete struct {
	*page.Navigable
	TitleStr           string
	NavigationIcon     *icon.Icon
	SubPagesArr        []PanelPageConcrete
	DescriptionStr     string
	HasBreadCrumbsBool bool
	HeaderActionsArr   []*actions.ActionConcrete
	IconObj            *icon.Icon
	HeaderWidgetsArr   []widget.IWidgetConcrete
}
