package page

import (
	"github.com/asosick/iridium/core/action"
	"github.com/asosick/iridium/core/widget"
	"github.com/asosick/iridium/network/wrapper"
)

type PanelPage interface {
	Page
	GetIcon() string
	GetHeaderActions() []action.IResolvableAction
	GetHeaderWidgets() []widget.Widget
	RegisterRoutes(mux wrapper.Mux)
}

type BasePanelPage struct {
	BasePage
	Description    string
	HasBreadCrumbs bool
	HeaderActions  []action.IResolvableAction
	Icon           string
	HeaderWidgets  []widget.Widget
}

func NewBasePanelPage(name string, slug string, icon string) *BasePanelPage {
	return &BasePanelPage{
		BasePage: BasePage{
			Name: name,
			Slug: slug,
		},
		Icon: icon,
	}
}

func (p *BasePanelPage) GetWidgets() []widget.Widget {
	return p.HeaderWidgets
}

func (p *BasePanelPage) GetHeaderWidgets() []widget.Widget {
	return p.HeaderWidgets
}

func (p *BasePanelPage) GetIcon() string { return p.Icon }

func (p *BasePanelPage) GetHeaderActions() []action.IResolvableAction {
	return p.HeaderActions
}
