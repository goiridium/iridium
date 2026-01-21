package page

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/layout/navigation"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/routes"
	"github.com/iridiumgo/iridium/core/widget"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type IPage interface {
	GetName() string
	GetSlug() string
	Slug(string)
	GetComponent(w http.ResponseWriter, r *http.Request) (templ.Component, error)
	RegisterRoutes(mux wrapper.IMux)
	GetCustomMiddleware() []func(http.Handler) http.Handler
}

type IPanelPage interface {
	IPage
	navigation.INavigationGroup
	GetHeaderWidgets() []widget.IWidgetResolvable
	GetCarrier() *traits.Actionable
	GetSubPages() []IPanelPage
}

type BasePage struct {
	NameStr             string
	SlugStr             string
	CustomMiddlewareArr []func(http.Handler) http.Handler
	AuthMiddlewareArr   []func(http.Handler) http.Handler
}

func NewBasePage(name string, slug string) BasePage {
	slug = routes.Slugify(slug)
	return BasePage{
		NameStr: name,
		SlugStr: slug,
	}
}

func (p *BasePage) RegisterRoutes(
	mux wrapper.IMux,
	getComponent func(w http.ResponseWriter, r *http.Request) (templ.Component, error),
) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		comp, err := getComponent(w, r)
		if err != nil {
			logger.Error(err.Error())
			http.Error(w, "Could not view page", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		err = comp.Render(r.Context(), w)
		if err != nil {
			logger.Error(err.Error())
			http.Error(w, "Could not view page", http.StatusInternalServerError)
			return
		}
	})
	var finalHandler http.Handler = handler

	for _, mw := range p.AuthMiddlewareArr {
		finalHandler = mw(finalHandler)
	}
	for _, mw := range p.CustomMiddlewareArr {
		finalHandler = mw(finalHandler)
	}

	mux.HandleFunc(p.SlugStr, finalHandler.ServeHTTP)
}

// CustomMiddleware allows you to attach specific middleware to this page.
// Special notes: Generally, you should attach middleware to your panels to apply across all pages
// however in certain cases some pages (like login) need their own middleware
// Additionally, be mindful that this applies directly to the page handler itself. Meaning applying
// this to a form page will not apply this custom middleware to your form's live, action, etc routes
// since those are handled separately. You need to override those routes separately if needed.
func (p *BasePage) CustomMiddleware(middleware ...func(next http.Handler) http.Handler) *BasePage {
	p.CustomMiddlewareArr = middleware
	return p
}

func (p *BasePage) AppendCustomMiddleware(middleware ...func(next http.Handler) http.Handler) *BasePage {
	p.CustomMiddlewareArr = append(p.CustomMiddlewareArr, middleware...)
	return p
}

// AuthMiddleware sets the authentication middleware for this page. Please note: this isn't mean to be used by users.
// Please use `CanAccess` for your page instead.
// This simply exists to allow users to use their `CanAccess` method and set general custom middleware
// without accidentally overriding their authentication middleware and exposing their pages unintentionally...
// Otherwise we'd have to place `CanAccess` middleware in the same array as their general middleware. They may overwrite this unintentionally
func (p *BasePage) AuthMiddleware(middleware ...func(next http.Handler) http.Handler) *BasePage {
	p.AuthMiddlewareArr = middleware
	return p
}

func (p *BasePage) GetName() string {
	return p.NameStr
}

func (p *BasePage) GetSlug() string {
	return p.SlugStr
}

func (p *BasePage) GetCustomMiddleware() []func(http.Handler) http.Handler {
	return p.CustomMiddlewareArr
}

func (p *BasePage) ISetSlug(value string) {
	p.SlugStr = value
}
