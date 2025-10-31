package panel

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type CustomPanelPage struct {
	page.BasePage
	PanelPageResolvable
}

func NewCustomPanelPage(name string, slug string) *CustomPanelPage {
	return &CustomPanelPage{
		BasePage:            page.NewBasePage(name, slug),
		PanelPageResolvable: *NewPanelPage(name, slug),
	}
}

func (cpp *CustomPanelPage) GetComponent(w http.ResponseWriter, r *http.Request) (templ.Component, error) {
	return bootstrap.MustResolveTypedView(views.PanelPage, &PanelPageInstance{
		PanelPageConcrete: *cpp.PanelPageResolvable.Resolve(context.NewPanelPageContext(r, w)),
		BasePageInstance: page.BasePageInstance{
			Name:    cpp.Name,
			Slug:    cpp.Slug,
			Content: cpp.Component,
		},
	}), nil
}

func (cpp *CustomPanelPage) RegisterRoutes(mux wrapper.IMux) {
	cpp.BasePage.RegisterRoutes(mux)
	cpp.PanelPageResolvable.RegisterRoutes(mux)
}
