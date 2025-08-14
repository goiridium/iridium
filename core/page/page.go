package page

import (
	"github.com/asosick/iridium/network/wrapper"
	"net/http"
)

type Page interface {
	GetName() string
	GetSlug() string
	GetIcon() string
}

type PanelPage interface {
	Page
	RegisterRoutes(mux *wrapper.PanelMux)
}

type ExternalPage interface {
	Page
	RegisterRoutes(mux *http.ServeMux)
}

type BasePage struct {
	Name string
	Slug string
	Icon string
}

func (p *BasePage) GetName() string {
	return p.Name
}

func (p *BasePage) GetSlug() string {
	return p.Slug
}

func (p *BasePage) GetIcon() string { return p.Icon }
