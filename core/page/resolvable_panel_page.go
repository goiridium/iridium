package page

import (
	"github.com/asosick/iridium/core/action"
	iridiumContext "github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/widget"
	"github.com/asosick/iridium/network/wrapper"
	"net/http"
)

type IResolvablePanelPage interface {
	Page
	GetIcon() string
	GetHeaderActions() []action.IResolvableAction
	GetHeaderWidgets() []widget.IResolvableWidget
	RegisterRoutes(mux wrapper.Mux)
}

type ResolvablePanelPage struct {
	BasePage
	Description    string
	HasBreadCrumbs bool
	HeaderActions  []action.IResolvableAction
	Icon           string
	HeaderWidgets  []widget.IResolvableWidget
}

func (p *ResolvablePanelPage) Resolve(w http.ResponseWriter, r *http.Request) ConcretePanelPage {
	var actions []action.IConcreteAction
	for _, a := range p.HeaderActions {
		actions = append(actions, a.Resolve(w, r))
	}
	var widgets []widget.IConcreteWidget
	ctx := iridiumContext.NewWidgetContext(r, w)
	for _, wid := range p.HeaderWidgets {
		widgets = append(widgets, wid.Resolve(ctx))
	}

	return ConcretePanelPage{
		BasePage:       p.BasePage,
		Description:    p.Description,
		HasBreadCrumbs: p.HasBreadCrumbs,
		HeaderActions:  actions,
		Icon:           "",
		HeaderWidgets:  widgets,
	}
}

func NewBasePanelPage(name string, slug string, icon string) *ResolvablePanelPage {
	return &ResolvablePanelPage{
		BasePage: BasePage{
			Name: name,
			Slug: slug,
		},
		Icon: icon,
	}
}

func (p *ResolvablePanelPage) GetWidgets() []widget.IResolvableWidget {
	return p.HeaderWidgets
}

func (p *ResolvablePanelPage) GetHeaderWidgets() []widget.IResolvableWidget {
	return p.HeaderWidgets
}

func (p *ResolvablePanelPage) GetIcon() string { return p.Icon }

func (p *ResolvablePanelPage) GetHeaderActions() []action.IResolvableAction {
	return p.HeaderActions
}
