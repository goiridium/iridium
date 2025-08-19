package action

import (
	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/core/action"
	"github.com/asosick/iridium/network/wrapper"
	"net/http"
)

func RunAction[T any](a *action.ResolvableAction[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		component, err := bootstrap.ResolveToComponent(w, r, bootstrap.ActionResolver, bootstrap.ActionView, a)
		if err != nil {
			return
		}
		err = component.Render(r.Context(), w)
		if err != nil {
			return
		}
	}
}

func RegisterRoutes[T any](a *action.ResolvableAction[T], mux wrapper.Mux) {
	mux.Handle(a.GetSlug(), RunAction(a))
}
