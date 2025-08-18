package form

import (
	"github.com/a-h/templ"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/form"
	"github.com/asosick/iridium/network/wrapper"
	"github.com/asosick/iridium/presenter"
	"github.com/asosick/iridium/presenter/defaults"
	formView "github.com/asosick/iridium/view/layout/form"
	"net/http"
)

func RunRoute[T any](cf *form.ConcreteForm[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		comp, err := presenter.PresentHTTPNamed(w, r, defaults.FormResolver, defaults.FormViewBase, *cf)
		err = comp.Render(r.Context(), w)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}
}

func RunLiveCallback[T any](cf *form.ConcreteForm[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		comp, err := presenter.PresentHTTPNamed(w, r, defaults.FormResolverLive, defaults.FormViewBase, *cf)
		err = comp.Render(r.Context(), w)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}
}

func RunActionCallback[T any](cf *form.ConcreteForm[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		comp, err := presenter.PresentHTTPNamed(w, r, defaults.FormResolverAction, defaults.FormViewBase, *cf)
		if comp != nil {
			comp.Render(r.Context(), w)
			if err != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}
		}
	}
}

func Component[T any](fp *form.ConcreteForm[T], writer http.ResponseWriter, req *http.Request) templ.Component {
	ctx := context.FormSubmitContext[T]{
		Context: context.NewContext(req, writer),
	}
	data := fp.DataCallback(ctx)
	fields := fp.Form.ResolveWithoutValidation(ctx.Model, ctx.Writer, ctx.Request, data)
	concreteForm := formView.NewConcreteForm[T](fields, fp.ActionRoute)
	return concreteForm.Component()
}

func RegisterRoutes[T any](fp *form.ConcreteForm[T], mux wrapper.Mux) {
	mux.Handle(fp.Route, RunRoute(fp))
	mux.Handle(fp.LiveRoute, RunLiveCallback(fp))
	mux.Handle(fp.ActionRoute, RunActionCallback(fp))
}
