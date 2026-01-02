package panel

import (
	"net/http"
	"net/url"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/util"
	networkForm "github.com/iridiumgo/iridium/network/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type FormPage[T core.Model] struct {
	page.BasePage
	Form *form.FormResolvable[T]
}

func NewFormPage[T core.Model](name string, slug string, f *form.FormDefinitionResolvable[T]) *FormPage[T] {
	slug = util.CleanSlug(slug)
	resolvableForm := form.NewResolvableForm[T](slug, f)

	return &FormPage[T]{
		BasePage: page.NewBasePage(name, slug),
		Form:     resolvableForm,
	}
}

func (fp *FormPage[T]) GetComponent(w http.ResponseWriter, r *http.Request) (templ.Component, error) {
	comp, _ := fp.Form.ResolveComponentRaw(w, r)
	PageInstance := &page.BasePageInstance{
		Name:    fp.NameStr,
		Slug:    fp.SlugStr,
		Content: comp,
	}
	return bootstrap.ResolveTypedView(views.BasePage, PageInstance)
}

func (fp *FormPage[T]) RegisterRoutes(mux wrapper.IMux) {
	networkForm.RegisterRoutes[T](fp.Form, mux)
	fp.BasePage.RegisterRoutes(mux, fp.GetComponent)
}

func (fp *FormPage[T]) CanAccess(fn func(ctx *context.PanelPageContext) bool) *FormPage[T] {
	fp.AuthMiddleware(func(next http.Handler) http.Handler {
		return http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				if fn(&context.PanelPageContext{
					Context: context.NewContext(r, w),
				}) {
					next.ServeHTTP(w, r)
				}
				http.Redirect(w, r, "/", http.StatusForbidden)
				return
			},
		)
	})
	return fp
}

func (fp *FormPage[T]) DataCallback(fn func(ctx *ctxPage.FormSubmitContext[T]) (url.Values, error)) *FormPage[T] {
	fp.Form.DataCallback(fn)
	return fp
}

func (fp *FormPage[T]) ActionCallback(fn func(model *T, ctx *ctxPage.FormSubmitContext[T]) error) *FormPage[T] {
	fp.Form.ActionCallback(fn)
	return fp
}

func (ptp *FormPage[T]) Slug(slug string) {
	ptp.SlugStr = slug
	ptp.Form.SetSlug(slug)
}
