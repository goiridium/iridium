package form

import (
	"fmt"
	"github.com/a-h/templ"
	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/core/enum"
	"github.com/asosick/iridium/core/form"
	"github.com/asosick/iridium/network/wrapper"
	"net/http"
)

func RunRoute[T any](cf *form.ConcreteForm[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		comp, err := bootstrap.ResolveToComponent(w, r, bootstrap.FormResolver, bootstrap.FormViewBase, *cf)
		err = comp.Render(r.Context(), w)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}
}

func RunLiveCallback[T any](cf *form.ConcreteForm[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		comp, err := bootstrap.ResolveToComponent(w, r, bootstrap.FormResolverLive, bootstrap.FormViewBase, *cf)
		if comp == nil {
			fmt.Println("NULL!!!")
		}
		err = comp.Render(r.Context(), w)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}
}

func RunActionCallback[T any](cf *form.ConcreteForm[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		comp, err := bootstrap.ResolveToComponent(w, r, bootstrap.FormResolverAction, bootstrap.FormViewBase, *cf)
		if comp != nil {
			err = comp.Render(r.Context(), w)
			if err != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}
		}
	}
}

func Component[T any](cf *form.ConcreteForm[T], w http.ResponseWriter, r *http.Request) templ.Component {
	comp, err := bootstrap.ResolveToComponent(w, r, bootstrap.FormResolver, bootstrap.FormViewBase, *cf)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return templ.NopComponent
	}
	return comp
}

func RegisterRoutes[T any](fp *form.ConcreteForm[T], mux wrapper.Mux) {
	if fp.Operation != enum.FormOperationView {
		mux.Handle(fp.Route, RunRoute(fp))
		mux.Handle(fp.LiveRoute, RunLiveCallback(fp))
		mux.Handle(fp.ActionRoute, RunActionCallback(fp))
	}
}
