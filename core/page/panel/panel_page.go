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

type PanelPageResolvable struct {
	*page.Navigable
	Carrier            *traits.Actionable
	TitleStr           util.Resolvable[*iridiumContext.PanelPageContext, string]
	SubPagesArr        []page.IPanelPage
	DescriptionStr     util.Resolvable[*iridiumContext.PanelPageContext, string]
	HasBreadCrumbsBool util.Resolvable[*iridiumContext.PanelPageContext, bool]
	HeaderActionsArr   []*actions.ActionResolvable[*iridiumContext.PanelPageContext, *iridiumContext.PanelPageContext]
	HeaderWidgetsArr   []widget.IWidgetResolvable
}

func NewPanelPage(name string, slug string) *PanelPageResolvable {
	return &PanelPageResolvable{
		Navigable: &page.Navigable{
			NavSlug: slug,
			NavName: name,
		},
		Carrier: traits.NewActionable(),
	}
}

func (ppr *PanelPageResolvable) GetHeaderWidgets() []widget.IWidgetResolvable {
	return ppr.HeaderWidgetsArr
}

func (ppr *PanelPageResolvable) GetCarrier() *traits.Actionable {
	return ppr.Carrier
}

func (ppr *PanelPageResolvable) RegisterRoutes(mux wrapper.IMux) {
	// Register any nested actions apart of this page that were carried up via the Actionable trait
	ppr.Carrier.Execute(mux)
}

func (cpp *PanelPageResolvable) GetSubPages() []page.IPanelPage {
	return cpp.SubPagesArr
}

func (cpp *PanelPageResolvable) GetNavSubPages() []navigation.INavigationElement {
	var navSubPages = make([]navigation.INavigationElement, len(cpp.SubPagesArr))
	for i, sp := range cpp.SubPagesArr {
		navSubPages[i] = sp
	}
	return navSubPages
}

// Resolve will resolve the panelpageresolvable to its concrete form including all resolvable components like widgets and actions.
func (ppr *PanelPageResolvable) Resolve(ctx *iridiumContext.PanelPageContext) *PanelPageConcrete {
	var headerActions = make([]*actions.ActionConcrete, 0, len(ppr.HeaderActionsArr))
	for _, a := range ppr.HeaderActionsArr {
		headerActions = append(headerActions, a.ResolveRaw(ctx.Writer, ctx.Request))
	}

	var widgets = make([]widget.IWidgetConcrete, 0, len(ppr.HeaderWidgetsArr))
	for _, wid := range ppr.HeaderWidgetsArr {
		widgets = append(widgets, wid.ResolveViaRequest(ctx.Request, ctx.Writer))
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
