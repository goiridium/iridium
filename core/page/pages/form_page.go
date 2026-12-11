package pages

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page"
	"github.com/goiridium/iridium/core/routes"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/network/wrapper"
)

type FormPage[T core.Model] struct {
	page.BasePage
	Form           *form.FormResolvable[T]
	viewResolverFn func(w http.ResponseWriter, r *http.Request, form *form.FormConcrete) (templ.Component, error)
}

// NewStandaloneFormPage builds a form page served without a panel's chrome:
// register it with a panel's StandalonePages or the app's
// RegisterStandalonePages. NewPanelFormPage builds one inside the panel.
func NewStandaloneFormPage[T core.Model](name string, slug string, f *form.FormDefinitionResolvable[T]) *FormPage[T] {
	slug = routes.Slugify(slug)
	resolvableForm := form.NewFormResolvable[T](slug, f)

	return &FormPage[T]{
		BasePage: page.NewBasePage(name, slug),
		Form:     resolvableForm,
		viewResolverFn: func(w http.ResponseWriter, r *http.Request, f *form.FormConcrete) (templ.Component, error) {
			PageInstance := &page.BasePageInstance{
				Name:       name,
				Slug:       slug,
				ContentObj: f.Component(),
			}
			return registry.ResolveTypedView(views.BasePage, PageInstance)
		},
	}
}

func (fp *FormPage[T]) CustomRoutes(fn func(mux wrapper.IMux)) *FormPage[T] {
	fp.CustomRoutesFn = fn
	return fp
}

func (fp *FormPage[T]) ViewFn(fn func(w http.ResponseWriter, r *http.Request, f *form.FormConcrete) (templ.Component, error)) *FormPage[T] {
	fp.viewResolverFn = fn
	return fp
}

func (fp *FormPage[T]) GetComponent(w http.ResponseWriter, r *http.Request) (templ.Component, error) {
	f, err := fp.Form.ResolveConcreteRaw(w, r)
	if err != nil {
		return nil, err
	}
	return fp.viewResolverFn(w, r, f)
}

func (fp *FormPage[T]) RegisterRoutes(mux wrapper.IMux) {
	scopedMux := fp.GetPageMux(mux)

	fp.Form.RegisterRoutes(scopedMux)
	fp.BasePage.RegisterRoutes(mux, fp.GetComponent)
}

// Authorize guards the page and its routes: a request fn denies is answered
// with the denial, 403 unless it says otherwise (auth.DenyAsNotFound,
// auth.DenyWithStatus), and with its message. Each call adds a check.
func (fp *FormPage[T]) Authorize(fn func(ctx *ctxpanel.PanelPage) auth.Response) *FormPage[T] {
	fp.AuthMiddleware(pageAccess(panelPageContext, authorizeCheck(fn)))
	return fp
}

// CanAccess is Authorize for a check that allows or denies with 403.
func (fp *FormPage[T]) CanAccess(fn func(ctx *ctxpanel.PanelPage) bool) *FormPage[T] {
	return fp.Authorize(AllowIf(fn))
}

func (fp *FormPage[T]) StateCallback(fn func(ctx *ctxform.FormSubmit[T]) error) *FormPage[T] {
	fp.Form.FillState(fn)
	return fp
}

func (fp *FormPage[T]) ActionCallback(fn func(ctx *ctxform.FormSubmit[T]) error) *FormPage[T] {
	fp.Form.Action(fn)
	return fp
}

func (ptp *FormPage[T]) Slug(slug string) {
	ptp.BasePage.SetSlug(slug)
	ptp.Form.SetSlug(ptp.SlugStr)
}

// Middleware adds custom middleware applied to the page. Each call adds to the
// list: a second call runs after the first.
func (ptp *FormPage[T]) Middleware(middleware ...func(http.Handler) http.Handler) *FormPage[T] {
	ptp.MiddlewareArr = append(ptp.MiddlewareArr, middleware...)
	return ptp
}
func (p *FormPage[T]) SkipPanel(on ...bool) *FormPage[T] {
	p.SkipPanelBool = len(on) == 0 || on[0]
	return p
}
func (p *FormPage[T]) SkipAuth(on ...bool) *FormPage[T] {
	p.SkipAuthBool = len(on) == 0 || on[0]
	return p
}

// Operation tags the form with one of the FormOperation values
// (Create / Edit / View). See more in the form.Operation function.
func (ptp *FormPage[T]) Operation(operation string) *FormPage[T] {
	ptp.Form.FormDefinition.Operation(operation)
	return ptp
}
