package page

import (
	"github.com/asosick/iridium/network/wrapper"
	"net/http"
)

type Page interface {
	GetName() string
	GetSlug() string
}

type PanelPage interface {
	Page
	GetIcon() string
	RegisterRoutes(mux *wrapper.PanelMux)
}

type ExternalPage interface {
	Page
	RegisterRoutes(mux *http.ServeMux)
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
	Icon string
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
