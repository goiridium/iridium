package panel

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/util"
	"github.com/iridiumgo/iridium/core/widget"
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
	cpp.Component = bootstrap.MustResolveTypedView(views.PanelPage, &PanelPageInstance{
		PanelPageConcrete: *cpp.PanelPageResolvable.Resolve(context.NewPanelPageContext(r, w)),
		BasePageInstance: page.BasePageInstance{
			Name:    cpp.Name,
			Slug:    cpp.Slug,
			Content: cpp.Component,
		},
	})
	return cpp.Component, nil
}

func (cpp *CustomPanelPage) RegisterRoutes(mux wrapper.IMux) {
	cpp.BasePage.RegisterRoutes(mux)
	cpp.PanelPageResolvable.RegisterRoutes(mux)
}

// Setters

func (cpp *CustomPanelPage) Icon(i *icon.Icon) *CustomPanelPage {
	util.SetFieldValue(&cpp.PanelPageResolvable.IconObj, i)
	return cpp
}

func (cpp *CustomPanelPage) NavIcon(i *icon.Icon) *CustomPanelPage {
	cpp.NavigationIcon = i
	return cpp
}

func (cpp *CustomPanelPage) Widgets(widgets ...widget.IWidgetResolvable) *CustomPanelPage {
	cpp.HeaderWidgetsArr = widgets
	return cpp
}
