package form

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/page"
	new2 "github.com/iridiumgo/iridium/core/page/new"
	networkForm "github.com/iridiumgo/iridium/network/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type FormPage[T any] struct {
	page.BasePage
	Form *form.FormResolvable[T]
}

func NewFormPage[T any](name string, slug string, f *form.FormDefinition[T]) *FormPage[T] {
	resolvableForm := form.NewConcreteForm[T](name).
		SetFormDefinition(*f)

	fp := &FormPage[T]{
		BasePage: page.NewBasePage(name, slug),
		Form:     resolvableForm,
	}
	return fp
}

func (fp *FormPage[T]) ComponentRaw(w http.ResponseWriter, r *http.Request) (templ.Component, error) {
	return fp.Form.ResolveComponentRaw(w, r)
}

func (fp *FormPage[T]) Resolve(ctx *context.PanelPageContext) *new2.BasePageInstance {
	return bootstrap.MustResolveConcreteWithContext[*FormPage[T], *new2.BasePageInstance, *context.PanelPageContext](
		ctx, resolvers.FormPageResolverNew, fp,
	)
}

func (fp *FormPage[T]) RegisterRoutes(mux wrapper.IMux) {
	networkForm.RegisterRoutes[T](fp.Form, mux)
	mux.HandleFunc(
		fp.Slug, func(w http.ResponseWriter, r *http.Request) {
			comp, err := fp.ComponentRaw(w, r)
			if err != nil {
				logger.Assert(err.Error())
				http.Error(w, "Could not view page", 500)
				return
			}
			err = comp.Render(r.Context(), w)
			if err != nil {
				logger.Assert(err.Error())
				http.Error(w, "Could not view page", 500)
				return
			}
		},
	)
}
