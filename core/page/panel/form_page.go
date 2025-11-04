package panel

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/page"
	networkForm "github.com/iridiumgo/iridium/network/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type FormPage[T any] struct {
	page.BasePage
	Form *form.FormResolvable[T]
}

func NewFormPage[T any](name string, slug string, f *form.FormDefinition[T]) *FormPage[T] {
	resolvableForm := form.NewResolvableForm[T](slug, f)

	return &FormPage[T]{
		BasePage: page.NewBasePage(name, slug),
		Form:     resolvableForm,
	}
}

func (fp *FormPage[T]) GetComponent(w http.ResponseWriter, r *http.Request) (templ.Component, error) {
	comp, _ := fp.Form.ResolveComponentRaw(w, r)
	PageInstance := &page.BasePageInstance{
		Name:    fp.Name,
		Slug:    fp.Slug,
		Content: comp,
	}
	return bootstrap.ResolveTypedView(views.BasePage, PageInstance)
}

func (fp *FormPage[T]) RegisterRoutes(mux wrapper.IMux) {
	networkForm.RegisterRoutes[T](fp.Form, mux)
	fp.BasePage.RegisterRoutes(mux, fp.GetComponent)
}
