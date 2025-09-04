package panel

import (
	"net/http"

	"github.com/asosick/iridium/core/page"
	"github.com/asosick/iridium/core/resource"
	"github.com/asosick/iridium/core/widget"
	"github.com/asosick/iridium/network/wrapper"
)

type NavigationStyle string

const (
	NavTop                  NavigationStyle = "top"
	NavLeft                 NavigationStyle = "left"
	NavRight                NavigationStyle = "right"
	NavSideFullyCollapsable NavigationStyle = "side-full-collapsable"
)

type Panel struct {
	id             string
	path           string
	resources      map[string]resource.ResourceInterface
	pages          map[string]page.IResolvablePanelPage
	widgets        []widget.IResolvableWidget
	themePath      string
	navStyle       NavigationStyle
	middleWare     []func(next http.Handler) http.Handler
	authMiddleware []func(next http.Handler) http.Handler
	baseMux        *http.ServeMux
	PanelMux       wrapper.Mux
}

func NewPanel(mux *http.ServeMux) *Panel {
	return &Panel{
		resources: make(map[string]resource.ResourceInterface),
		pages:     make(map[string]page.IResolvablePanelPage),
		path:      "/admin",
		baseMux:   mux,
	}
}

func (a *Panel) ID(id string) *Panel {
	a.id = id
	return a
}

func (a *Panel) Path(path string) *Panel {
	if path[0] != '/' {
		path = "/" + path
	}
	a.path = path
	return a
}

func (a *Panel) Resource(resource ...resource.ResourceInterface) *Panel {
	for _, r := range resource {
		a.resources[r.GetNavSlug()] = r
	}
	return a
}

func (a *Panel) Pages(page ...page.IResolvablePanelPage) *Panel {
	for _, p := range page {
		a.pages[p.GetNavSlug()] = p
	}
	return a
}

func (a *Panel) NavStyle(style NavigationStyle) *Panel {
	a.navStyle = style
	return a
}

func (a *Panel) Middleware(middleware ...func(next http.Handler) http.Handler) *Panel {
	a.middleWare = middleware
	return a
}

func (a *Panel) AuthMiddleware(middleware ...func(next http.Handler) http.Handler) *Panel {
	a.authMiddleware = middleware
	return a
}

func (a *Panel) SetThemePath(path string) *Panel {
	a.themePath = path
	return a
}

func (a *Panel) Widgets(widget ...widget.IResolvableWidget) *Panel {
	a.widgets = append(a.widgets, widget...)
	return a
}

// Getters
func (a *Panel) GetID() string {
	return a.id
}

func (a *Panel) GetPath() string {
	return a.path
}

func (a *Panel) GetResources() []resource.ResourceInterface {
	var resourceCallBack []resource.ResourceInterface
	for _, r := range a.resources {
		resourceCallBack = append(resourceCallBack, r)
	}
	return resourceCallBack
}

func (a *Panel) GetPages() []page.IResolvablePanelPage {
	var pages []page.IResolvablePanelPage
	for _, p := range a.pages {
		pages = append(pages, p)
	}
	return pages
}

func (a *Panel) RegisterPages() {
	for _, p := range a.pages {
		p.RegisterRoutes(a.generatePanelMux())
	}
}

func (a *Panel) RegisterResources() {
	for _, r := range a.resources {
		r.RegisterRoutes(a.generatePanelMux())
	}
}

func (a *Panel) RegisterWidgets() {
	// for _, w := range a.widgets {
	//	w.RegisterRoutes(a.generatePanelMux())
	// }
}

func (a *Panel) GetNavStyle() NavigationStyle {
	return a.navStyle
}

func (a *Panel) GetMiddleWare() []func(next http.Handler) http.Handler {
	return a.middleWare
}

func (a *Panel) GetAuthMiddleware() []func(next http.Handler) http.Handler {
	return a.authMiddleware
}

func (a *Panel) generatePanelMux() wrapper.Mux {
	if a.PanelMux != nil {
		return a.PanelMux
	}
	var chain []func(http.Handler) http.Handler
	chain = append(chain, a.middleWare...)
	chain = append(chain, a.authMiddleware...)
	a.PanelMux = wrapper.NewPanelMux(a.path, a.baseMux, chain...)
	return a.PanelMux
}

func (a *Panel) RegisterRoutes() {
	a.generatePanelMux()
	a.RegisterPages()
	a.RegisterResources()
	a.RegisterWidgets()
}

func (a *Panel) GetPanelMux() wrapper.Mux {
	return a.generatePanelMux()
}
