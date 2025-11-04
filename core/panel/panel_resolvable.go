package panel

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/layout/menu"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/resource"
	"github.com/iridiumgo/iridium/core/widget"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type Componentable interface {
	ResolveToComponent(w http.ResponseWriter, r *http.Request) templ.Component
}

type NavigationStyle string

const (
	NavTop                  NavigationStyle = "top"
	NavLeft                 NavigationStyle = "left"
	NavRight                NavigationStyle = "right"
	NavSideFullyCollapsable NavigationStyle = "side-full-collapsable"
)

type Panel struct {
	*traits.Actionable
	id                    string
	path                  string
	resources             map[string]resource.INavigableResource
	pages                 map[string]page.IPanelPage
	loginPage             page.IPage
	widgets               []widget.IWidgetResolvable
	themePath             string
	navStyle              NavigationStyle
	middleWare            []func(next http.Handler) http.Handler
	authMiddleware        []func(next http.Handler) http.Handler
	baseMux               *http.ServeMux
	PanelMux              wrapper.IMux
	LoginMux              wrapper.IMux
	UserMenuObj           *menu.MenuResolvable[*context.PanelMenuContext]
	HeaderActionsArr      []*actions.ActionResolvable[*context.ActionContext, *context.ActionContext]
	HeaderTemplComponents []templ.Component
	// HeaderActionsArr []action.IResolvableAction
	// UserMenuActions  []action.ActionResolvable[*context.ActionContext]
}

func NewPanel(mux *http.ServeMux) *Panel {
	return &Panel{
		resources:             make(map[string]resource.INavigableResource),
		pages:                 make(map[string]page.IPanelPage),
		path:                  "/admin",
		id:                    "admin",
		baseMux:               mux,
		Actionable:            traits.NewActionable(),
		HeaderTemplComponents: GetDefaultHeaderTemplComponents(),
	}
}

func (a *Panel) Resolve(w http.ResponseWriter, r *http.Request) *PanelConcrete {
	actions.RegisterActionResolver[*context.ActionContext]()

	// for _, a := range a.HeaderActionsArr {
	// 	headerTemplComponents = append(
	// 		headerTemplComponents, a.Resolve(w, r).Component(),
	// 	)
	// }
	var concreteActions []*actions.ActionConcrete
	for _, act := range a.HeaderActionsArr {
		concreteActions = append(concreteActions, act.Resolve(&context.ActionContext{
			Context: context.NewContext(r, w),
		}))
	}

	return &PanelConcrete{
		id:                    a.id,
		path:                  a.path,
		resources:             a.resources,
		pages:                 a.pages,
		widgets:               a.widgets,
		themePath:             a.themePath,
		navStyle:              a.navStyle,
		middleWare:            a.middleWare,
		authMiddleware:        a.authMiddleware,
		baseMux:               a.baseMux,
		PanelMux:              a.PanelMux,
		HeaderActionsArr:      concreteActions,
		HeaderTemplComponents: a.HeaderTemplComponents,
		UserMenuObj: a.UserMenuObj.ResolveToConcrete(&context.PanelMenuContext{
			Context: context.NewContext(r, w),
		}),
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

func (a *Panel) Resources(resource ...resource.INavigableResource) *Panel {
	for _, r := range resource {
		a.resources[r.GetNavSlug()] = r

	}
	return a
}

func (a *Panel) Pages(page ...page.IPanelPage) *Panel {
	for _, p := range page {
		a.pages[p.GetNavSlug()] = p
	}
	return a
}

func (a *Panel) NavStyle(style NavigationStyle) *Panel {
	a.navStyle = style
	return a
}

func (a *Panel) LoginPage(page page.IPage) *Panel {
	a.loginPage = page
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

func (a *Panel) Widgets(widget ...widget.IWidgetResolvable) *Panel {
	a.widgets = append(a.widgets, widget...)
	return a
}

func (a *Panel) UserMenu(menu *menu.MenuResolvable[*context.PanelMenuContext]) *Panel {
	a.UserMenuObj = menu
	a.Actionable.SubActionable(menu.Actionable)
	return a
}

func (a *Panel) HeaderActions(actions ...*actions.ActionResolvable[*context.ActionContext, *context.ActionContext]) *Panel {
	for _, act := range actions {
		a.Actionable.SubActionable(act.Actionable)
	}
	a.HeaderActionsArr = actions
	return a
}

// Getters
func (a *Panel) GetID() string {
	return a.id
}

func (a *Panel) GetPath() string {
	return a.path
}

func (a *Panel) GetResources() []resource.INavigableResource {
	var resourceCallBack []resource.INavigableResource
	for _, r := range a.resources {
		resourceCallBack = append(resourceCallBack, r)
	}
	return resourceCallBack
}

func (a *Panel) GetPages() []page.IPanelPage {
	var pages []page.IPanelPage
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

// func (a *Panel) RegisterNavRoutes() {
// 	action2.RegisterActionRoutes(a.generatePanelMux(), a.HeaderActionsArr)
// }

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

func (a *Panel) generatePanelMux() wrapper.IMux {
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
	// Register login page with only base middleware (more specific route)
	if a.loginPage != nil {
		a.loginPage.RegisterRoutes(a.generateLoginMux())
	}

	// Register authenticated routes with auth middleware (less specific route)
	a.generatePanelMux()
	a.RegisterPages()
	a.RegisterResources()
	a.RegisterWidgets()

	// Register all nested actions
	a.Execute(a.generatePanelMux())
}

func (a *Panel) generateLoginMux() wrapper.IMux {
	if a.LoginMux != nil {
		return a.LoginMux
	}
	// Login at /admin/login with no auth
	a.LoginMux = wrapper.NewPanelMuxSingleRoute(a.path, a.baseMux, a.middleWare...)
	return a.LoginMux
}

func (a *Panel) RegisterLoginPage() {
	if a.loginPage != nil {
		a.loginPage.RegisterRoutes(a.generateLoginMux())
	}
}

func (a *Panel) GetPanelMux() wrapper.IMux {
	return a.generatePanelMux()
}
