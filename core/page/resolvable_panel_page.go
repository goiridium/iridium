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
	navigation.NavigationElement
	GetHeaderActions() []action.IResolvableAction
	GetHeaderWidgets() []widget.IResolvableWidget
	RegisterRoutes(mux wrapper.Mux)
}

type ResolvablePanelPage struct {
	BasePage
	TitleStr           util.Resolvable[iridiumContext.PanelPageContext, string]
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

	return ConcretePanelPage{
		BasePage:           p.BasePage,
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

func (p *ResolvablePanelPage) GetSubPages() []IResolvablePanelPage {
	return nil
}
