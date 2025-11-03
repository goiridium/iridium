package panel

import (
	"net/http"

	"github.com/a-h/templ"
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
	f.NameStr = slug
	resolvableForm := form.NewConcreteForm[T](slug).
		//SetResolveSlug(func(rq *http.Request) (string, error) {
		//	id := rq.PathValue("id")
		//	if id == "" {
		//		return "", errors.New("id not found in query params")
		//	}
		//	return slug + "/" + id + "/view", nil
		//}).SetOperation(enum.FormOperationEdit).
		SetFormDefinition(*f)

	fp := &FormPage[T]{
		BasePage: page.NewBasePage(name, slug),
		Form:     resolvableForm,
	}
	return fp
}

func (fp *FormPage[T]) GetComponent(w http.ResponseWriter, r *http.Request) (templ.Component, error) {
	return fp.Form.ResolveComponentRaw(w, r)
}

func (fp *FormPage[T]) RegisterRoutes(mux wrapper.IMux) {
	networkForm.RegisterRoutes[T](fp.Form, mux)
	fp.BasePage.RegisterRoutes(mux, fp.GetComponent)
}
