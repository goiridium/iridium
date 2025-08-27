package page

import (
	"github.com/asosick/iridium-icons/icon"

	"github.com/asosick/iridium/core/action"
	iridiumContext "github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/widget"
	"github.com/asosick/iridium/network/wrapper"

	"net/http"
)

type IResolvablePanelPage interface {
	Page
	GetIcon() *icon.Icon
	GetHeaderActions() []action.IResolvableAction
	GetHeaderWidgets() []widget.IResolvableWidget
	RegisterRoutes(mux wrapper.Mux)
}

type ResolvablePanelPage struct {
	BasePage
	DescriptionStr     string
	HasBreadCrumbsBool bool
	HeaderActionsArr   []action.IResolvableAction
	IconObj            *icon.Icon
	HeaderWidgetsArr   []widget.IResolvableWidget
}

func (p *ResolvablePanelPage) Resolve(w http.ResponseWriter, r *http.Request) ConcretePanelPage {
	var actions []action.IConcreteAction
	for _, a := range p.HeaderActionsArr {
		actions = append(actions, a.Resolve(w, r))
	}
	var widgets []widget.IConcreteWidget
	ctx := iridiumContext.NewWidgetContext(r, w)
	for _, wid := range p.HeaderWidgetsArr {
		widgets = append(widgets, wid.Resolve(ctx))
	}

	return ConcretePanelPage{
		BasePage:           p.BasePage,
		DescriptionStr:     p.DescriptionStr,
		HasBreadCrumbsBool: p.HasBreadCrumbsBool,
		HeaderActionsArr:   actions,
		IconStr:            "",
		HeaderWidgetsArr:   widgets,
	}
}

func NewBasePanelPage(name string, slug string, icon *icon.Icon) *ResolvablePanelPage {
	return &ResolvablePanelPage{
		BasePage: BasePage{
			Name: name,
			Slug: slug,
		},
		IconObj: icon,
	}
}

func (p *ResolvablePanelPage) GetWidgets() []widget.IResolvableWidget {
	return p.HeaderWidgetsArr
}

func (p *ResolvablePanelPage) GetHeaderWidgets() []widget.IResolvableWidget {
	return p.HeaderWidgetsArr
}

func (p *ResolvablePanelPage) GetIcon() *icon.Icon { return p.IconObj }

func (p *ResolvablePanelPage) GetHeaderActions() []action.IResolvableAction {
	return p.HeaderActionsArr
}
