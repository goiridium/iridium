package page

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/layout/navigation"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/widget"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type IPage interface {
	GetName() string
	GetSlug() string
	GetComponent(w http.ResponseWriter, r *http.Request) (templ.Component, error)
	RegisterRoutes(mux wrapper.IMux)
}

type IPanelPage interface {
	IPage
	navigation.INavigationGroup
	GetHeaderWidgets() []widget.IWidgetResolvable
	GetCarrier() *traits.Actionable
}

type BasePage struct {
	Name      string
	Slug      string
	Component templ.Component
}

func NewBasePage(name string, slug string) BasePage {
	return BasePage{
		Name:      name,
		Slug:      slug,
		Component: templ.NopComponent,
	}
}

func (p *BasePage) RegisterRoutes(mux wrapper.IMux) {
	mux.HandleFunc(p.Slug, func(w http.ResponseWriter, r *http.Request) {
		comp, err := p.GetComponent(w, r)
		if err != nil {
			http.Error(w, "Could not view page", 500)
			return
		}
		err = comp.Render(r.Context(), w)
		if err != nil {
			http.Error(w, "Could not view page", 500)
			return
		}
		w.Header().Set("Content-Type", "text/html")
	})
}

func (p *BasePage) GetComponent(_ http.ResponseWriter, _ *http.Request) (templ.Component, error) {
	return p.Component, nil
}

func (p *BasePage) GetName() string {
	return p.Name
}

func (p *BasePage) GetSlug() string {
	return p.Slug
}
