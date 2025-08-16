package page

import (
	"github.com/asosick/iridium/core/widget"
	"github.com/asosick/iridium/network/wrapper"
)

type Page interface {
	GetName() string
	GetSlug() string
}

type PanelPage interface {
	Page
	GetIcon() string
	GetWidgets() []*widget.BaseWidget
	RegisterRoutes(mux wrapper.Mux)
}

type ExternalPage interface {
	Page
	RegisterRoutes(mux wrapper.Mux)
}

type BasePage struct {
	Name string
	Slug string
}

func NewBasePage(name string, slug string) BasePage {
	return BasePage{
		Name: name,
		Slug: slug,
	}
}

type BasePanelPage struct {
	BasePage
	Icon    string
	Widgets []*widget.BaseWidget
}

func NewBasePanelPage(name string, slug string, icon string) BasePanelPage {
	return BasePanelPage{
		BasePage: BasePage{
			Name: name,
			Slug: slug,
		},
		Icon: icon,
	}
}

func (p *BasePanelPage) GetWidgets() []*widget.BaseWidget {
	return p.Widgets
}

func (p *BasePanelPage) SetWidgets(widgets ...*widget.BaseWidget) *BasePanelPage {
	p.Widgets = widgets
	return p
}

type BaseExternalPage struct {
	BasePage
}

func NewBaseExternalPage(name string, slug string) BaseExternalPage {
	return BaseExternalPage{
		BasePage: BasePage{
			Name: name,
			Slug: slug,
		},
	}
}

func (p *BasePage) GetName() string {
	return p.Name
}

func (p *BasePage) GetSlug() string {
	return p.Slug
}

func (p *BasePanelPage) GetIcon() string { return p.Icon }
