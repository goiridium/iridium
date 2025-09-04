package page

import (
	"github.com/asosick/iridium-icons/icon"
	"github.com/asosick/iridium-icons/icon/icons"

	"github.com/asosick/iridium/core/action"
	iridiumContext "github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/layout/navigation"
	"github.com/asosick/iridium/core/util"
	"github.com/asosick/iridium/core/widget"
	"github.com/asosick/iridium/network/wrapper"
)

type IResolvablePanelPage interface {
	navigation.NavigationGroup
	GetHeaderActions() []action.IResolvableAction
	GetHeaderWidgets() []widget.IResolvableWidget
	RegisterRoutes(mux wrapper.Mux)
}

type ResolvablePanelPage struct {
	BasePage
	Navigable
	TitleStr           util.Resolvable[iridiumContext.PanelPageContext, string]
	NavigationIcon     *icon.Icon
	SubPagesArr        []ResolvablePanelPage
	DescriptionStr     util.Resolvable[iridiumContext.PanelPageContext, string]
	HasBreadCrumbsBool util.Resolvable[iridiumContext.PanelPageContext, bool]
	HeaderActionsArr   []action.IResolvableAction
	IconObj            util.Resolvable[iridiumContext.PanelPageContext, *icon.Icon]
	HeaderWidgetsArr   []widget.IResolvableWidget
}

func (p *ResolvablePanelPage) Resolve(ctx *iridiumContext.PanelPageContext) ConcretePanelPage {
	var actions []action.IConcreteAction
	for _, a := range p.HeaderActionsArr {
		actions = append(actions, a.Resolve(ctx.Writer, ctx.Request))
	}
	var widgets []widget.IConcreteWidget
	widgetCtx := iridiumContext.NewWidgetContext(ctx.Request, ctx.Writer)
	for _, wid := range p.HeaderWidgetsArr {
		widgets = append(widgets, wid.Resolve(widgetCtx))
	}

	var subPages []ConcretePanelPage
	for _, p := range p.SubPagesArr {
		subPages = append(subPages, p.Resolve(ctx))
	}

	return ConcretePanelPage{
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

func NewBasePanelPage(name string, slug string, i *icon.Icon) *ResolvablePanelPage {
	return &ResolvablePanelPage{
		BasePage: BasePage{
			Name: name,
			Slug: slug,
		},
		Navigable: Navigable{
			NavName:         name,
			NavSlug:         slug,
			NavGroupVisible: true,
			NavIcon:         i,
		},
		IconObj: util.Resolvable[iridiumContext.PanelPageContext, *icon.Icon]{IsStatic: true, StaticValue: i},
	}
}

func (p *ResolvablePanelPage) GetWidgets() []widget.IResolvableWidget {
	return p.HeaderWidgetsArr
}

func (p *ResolvablePanelPage) GetHeaderWidgets() []widget.IResolvableWidget {
	return p.HeaderWidgetsArr
}

// Todo - remove when sidebar is updated
func (p *ResolvablePanelPage) GetIcon() *icon.Icon {
	return icons.Angry
}

func (p *ResolvablePanelPage) GetHeaderActions() []action.IResolvableAction {
	return p.HeaderActionsArr
}
