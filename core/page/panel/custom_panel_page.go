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
	Content templ.Component
}

func (cpp *CustomPanelPage) SetContent(c templ.Component) *CustomPanelPage {
	cpp.Content = c
	return cpp
}

func NewCustomPanelPage(name string, slug string) *CustomPanelPage {
	return &CustomPanelPage{
		BasePage:            page.NewBasePage(name, slug),
		PanelPageResolvable: *NewPanelPage(name, slug),
		Content:             templ.NopComponent,
	}
}

func (cpp *CustomPanelPage) GetComponent(w http.ResponseWriter, r *http.Request) (templ.Component, error) {
	return bootstrap.MustResolveTypedView(views.PanelPage, &PanelPageInstance{
		PanelPageConcrete: *cpp.PanelPageResolvable.Resolve(context.NewPanelPageContext(r, w)),
		BasePageInstance: page.BasePageInstance{
			Name:    cpp.Name,
			Slug:    cpp.Slug,
			Content: cpp.Content,
		},
	}), nil
}

func (cpp *CustomPanelPage) RegisterRoutes(mux wrapper.IMux) {
	cpp.BasePage.RegisterRoutes(mux, func(w http.ResponseWriter, r *http.Request) (templ.Component, error) {
		return cpp.GetComponent(w, r)
	})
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
