package panel

import (
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium-icons/icon/icons"

	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/action/traits"
	iridiumContext "github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/layout/navigation"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/util"
	"github.com/iridiumgo/iridium/core/widget"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type IPanelPageResolvable interface {
	navigation.INavigationGroup
	// GetHeaderActions() []action.IResolvableAction
	GetHeaderWidgets() []widget.IWidgetResolvable
	RegisterRoutes(mux wrapper.IMux)
	GetCarrier() *traits.Actionable
}

type PanelPageResolvable struct {
	Carrier *traits.Actionable
	page.BasePage
	page.Navigable
	TitleStr           util.Resolvable[*iridiumContext.PanelPageContext, string]
	NavigationIcon     *icon.Icon
	SubPagesArr        []PanelPageResolvable
	DescriptionStr     util.Resolvable[*iridiumContext.PanelPageContext, string]
	HasBreadCrumbsBool util.Resolvable[*iridiumContext.PanelPageContext, bool]
	HeaderActionsArr   []actions.IActionResolvable[*iridiumContext.PanelPageContext]
	IconObj            util.Resolvable[*iridiumContext.PanelPageContext, *icon.Icon]
	HeaderWidgetsArr   []widget.IWidgetResolvable
}

func NewPanelPageResolvable(name string, slug string) *PanelPageResolvable {
	return &PanelPageResolvable{
		Carrier: traits.NewCarrier(slug),
		BasePage: page.BasePage{
			Name: name,
			Slug: slug,
		},
		Navigable: page.Navigable{
			NavName:         name,
			NavSlug:         slug,
			NavGroupVisible: true,
		},
	}
}

func (p *PanelPageResolvable) GetCarrier() *traits.Actionable {
	return p.Carrier
}

func (p *PanelPageResolvable) Resolve(ctx *iridiumContext.PanelPageContext) PanelPageConcrete {
	var actions []actions.IActionConcrete
	for _, a := range p.HeaderActionsArr {
		actions = append(actions, a.ResolveRaw(ctx.Writer, ctx.Request))
	}
	var widgets []widget.IWidgetConcrete
	widgetCtx := iridiumContext.NewWidgetContext(ctx.Request, ctx.Writer)
	for _, wid := range p.HeaderWidgetsArr {
		widgets = append(widgets, wid.Resolve(widgetCtx))
	}

	var subPages []PanelPageConcrete
	for _, p := range p.SubPagesArr {
		subPages = append(subPages, p.Resolve(ctx))
	}

	return PanelPageConcrete{
		BasePage:           p.BasePage,
		Navigable:          p.Navigable,
		TitleStr:           p.TitleStr.Get(ctx),
		DescriptionStr:     p.DescriptionStr.Get(ctx),
		HasBreadCrumbsBool: p.HasBreadCrumbsBool.Get(ctx),
		HeaderActionsArr:   actions,
		IconObj:            p.IconObj.Get(ctx),
		HeaderWidgetsArr:   widgets,
	}
}

func NewBasePanelPage(name string, slug string, i *icon.Icon) *PanelPageResolvable {
	return &PanelPageResolvable{
		BasePage: page.BasePage{
			Name: name,
			Slug: slug,
		},
		Navigable: page.Navigable{
			NavName:         name,
			NavSlug:         slug,
			NavGroupVisible: true,
			NavIcon:         i,
		},
		IconObj: util.Resolvable[*iridiumContext.PanelPageContext, *icon.Icon]{IsStatic: true, StaticValue: i},
	}
}

func (p *PanelPageResolvable) GetWidgets() []widget.IWidgetResolvable {
	return p.HeaderWidgetsArr
}

func (p *PanelPageResolvable) GetHeaderWidgets() []widget.IWidgetResolvable {
	return p.HeaderWidgetsArr
}

// Todo - remove when sidebar is updated
func (p *PanelPageResolvable) GetIcon() *icon.Icon {
	return icons.Angry
}

// func (p *PanelPageResolvable) GetHeaderActions() []action.IResolvableAction {
// 	return p.HeaderActionsArr
// }
