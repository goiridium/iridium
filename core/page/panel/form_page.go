package panel

import (
	"net/http"
	"net/url"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/routes"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type FormPage[T core.Model] struct {
	page.BasePage
	Form           *form.FormResolvable[T]
	viewResolverFn func(w http.ResponseWriter, r *http.Request, form *form.FormConcrete) (templ.Component, error)
}

func NewFormPage[T core.Model](name string, slug string, f *form.FormDefinitionResolvable[T]) *FormPage[T] {
	slug = routes.Slugify(slug)
	resolvableForm := form.NewResolvableForm[T](slug, f)

	return &FormPage[T]{
		BasePage: page.NewBasePage(name, slug),
		Form:     resolvableForm,
		viewResolverFn: func(w http.ResponseWriter, r *http.Request, f *form.FormConcrete) (templ.Component, error) {
			PageInstance := &page.BasePageInstance{
				Name:       name,
				Slug:       slug,
				ContentObj: f.Component(),
			}
			return bootstrap.ResolveTypedView(views.BasePage, PageInstance)
		},
	}
}

func (fp *FormPage[T]) CustomRoutes(fn func(mux wrapper.IMux)) *FormPage[T] {
	fp.CustomRoutesFn = fn
	return fp
}

func (fp *FormPage[T]) View(fn func(w http.ResponseWriter, r *http.Request, f *form.FormConcrete) (templ.Component, error)) *FormPage[T] {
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
	fp.BasePage.RegisterRoutes(scopedMux, fp.GetComponent)
}

func (fp *FormPage[T]) CanAccess(fn func(ctx *ctxPanel.PanelPage) bool) *FormPage[T] {
	fp.AuthMiddleware(func(next http.Handler) http.Handler {
		return http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				if fn(&ctxPanel.PanelPage{
					Context: context.NewContext(r, w),
				}) {
					next.ServeHTTP(w, r)
					return
				}
				http.Redirect(w, r, "/", http.StatusForbidden)
				return
			},
		)
	})
	return fp
}

func (fp *FormPage[T]) DataCallback(fn func(ctx *ctxForm.FormSubmit[T]) (url.Values, error)) *FormPage[T] {
	fp.Form.Fill(fn)
	return fp
}

func (fp *FormPage[T]) ActionCallback(fn func(ctx *ctxForm.FormSubmit[T]) error) *FormPage[T] {
	fp.Form.Action(fn)
	return fp
}

func (ptp *FormPage[T]) Slug(slug string) {
	ptp.BasePage.ISetSlug(slug)
	ptp.Form.SetSlug(ptp.SlugStr)
}

func (ptp *FormPage[T]) CustomMiddleware(middleware ...func(http.Handler) http.Handler) *FormPage[T] {
	ptp.CustomMiddlewareArr = middleware
	return ptp
}
func (p *FormPage[T]) SkipPanel() *FormPage[T] {
	p.SkipPanelBool = true
	return p
}
func (p *FormPage[T]) SkipAuth() *FormPage[T] { p.SkipAuthBool = true; return p }

// Operation tags the form with one of the FormOperation values
// (Create / Edit / View). See more in the form.Operation function.
func (ptp *FormPage[T]) Operation(operation string) *FormPage[T] {
	ptp.Form.FormDefinition.Operation(operation)
	return ptp
}
