package form

import (
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/page"
)

type FormPage[T any] struct {
	page.BasePage
	Form *form.FormResolvable[T]
}

func NewFormPage[T any](name string, slug string, form *form.FormResolvable[T]) *FormPage[T] {
	fp := &FormPage[T]{
		BasePage: page.NewBasePage(name, slug),
		Form:     form,
	}
	return fp
}

//
//func (fp *FormPage[T]) Component(w http.ResponseWriter, r *http.Request) templ.Component {
//	comp, err := bootstrap.ResolveComponentFromResolvableWithRequest[*form.FormResolvable[T], *form.FormConcrete, *context.FormSubmitContext[T]](
//		w, r, resolvers.FormResolverFill, views.FormViewBase, fp.Form,
//	)
//	return comp
//}
//
//func (fp *FormPage[T]) RegisterRoutes(mux wrapper.IMux) {
//	networkForm.RegisterRoutes[T](&fp.Form, mux)
//	mux.HandleFunc(
//		fp.Slug, func(w http.ResponseWriter, r *http.Request) {
//			comp := fp.Component(w, r)
//			if err != nil {
//				logger.Assert(err.Error())
//				http.Error(w, "Could not view page", 500)
//				return
//			}
//			err = comp.Render(r.Context(), w)
//			if err != nil {
//				logger.Assert(err.Error())
//				http.Error(w, "Could not view page", 500)
//				return
//			}
//		},
//	)
//}
