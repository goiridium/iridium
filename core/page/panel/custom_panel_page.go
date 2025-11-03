package panel

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/page"
	util2 "github.com/iridiumgo/iridium/core/page/util"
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
	for _, a := range cpp.SubPagesArr {
		a.RegisterRoutes(mux)
	}
	cpp.BasePage.RegisterRoutes(mux, cpp.GetComponent)
	cpp.PanelPageResolvable.RegisterRoutes(mux)
}

// Setters

func (cpp *CustomPanelPage) Title(value string) *CustomPanelPage {
	util.SetFieldValue(&cpp.PanelPageResolvable.TitleStr, value)
	return cpp
}

func (cpp *CustomPanelPage) TitleFn(value string) *CustomPanelPage {
	util.SetFieldValue(&cpp.PanelPageResolvable.TitleStr, value)
	return cpp
}

func (cpp *CustomPanelPage) Description(value string) *CustomPanelPage {
	util.SetFieldValue(&cpp.PanelPageResolvable.DescriptionStr, value)
	return cpp
}

func (cpp *CustomPanelPage) DescriptionFn(value string) *CustomPanelPage {
	util.SetFieldValue(&cpp.PanelPageResolvable.DescriptionStr, value)
	return cpp
}

func (cpp *CustomPanelPage) HasBreadCrumbs() *CustomPanelPage {
	util.SetFieldValue(&cpp.PanelPageResolvable.HasBreadCrumbsBool, true)
	return cpp
}

func (cpp *CustomPanelPage) HasBreadCrumbsFn(value func(ctx context.Context) bool) *CustomPanelPage {
	util.SetFieldValue(&cpp.PanelPageResolvable.HasBreadCrumbsBool, value)
	return cpp
}

func (cpp *CustomPanelPage) HeaderWidgets(widgets ...widget.IWidgetResolvable) *CustomPanelPage {
	cpp.PanelPageResolvable.HeaderWidgetsArr = widgets
	return cpp
}

func (cpp *CustomPanelPage) HeaderActions(actions ...*actions.ActionResolvable[*context.PanelPageContext, *context.PanelPageContext]) *CustomPanelPage {
	for _, a := range actions {
		cpp.PanelPageResolvable.Carrier.PrefixedSubActionable(util2.CleanSlug(cpp.Slug), a.Actionable)
	}

	cpp.PanelPageResolvable.HeaderActionsArr = actions
	return cpp
}

func (cpp *CustomPanelPage) NavigationName(value string) *CustomPanelPage {
	cpp.PanelPageResolvable.Navigable.NavName = value
	return cpp
}

func (cpp *CustomPanelPage) NavigationGroup(value string) *CustomPanelPage {
	cpp.PanelPageResolvable.Navigable.NavGroupStr = value
	return cpp
}

func (cpp *CustomPanelPage) NavigationIcon(value *icon.Icon) *CustomPanelPage {
	cpp.PanelPageResolvable.Navigable.NavIcon = value
	return cpp
}

func (cpp *CustomPanelPage) NavigationOrder(value int) *CustomPanelPage {
	cpp.PanelPageResolvable.Navigable.NavOrderInt = value
	return cpp
}

func (cpp *CustomPanelPage) SubPages(pages ...page.IPanelPage) *CustomPanelPage {
	for _, p := range pages {
		cpp.PanelPageResolvable.Carrier.PrefixedSubActionable(util2.CleanSlug(cpp.Slug), p.GetCarrier())
	}
	cpp.PanelPageResolvable.SubPagesArr = pages
	return cpp
}
