package action

import (
	"net/http"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	"github.com/asosick/iridium/bootstrap/views"
	"github.com/asosick/iridium/core/action"
	"github.com/asosick/iridium/network/wrapper"
)

func RunAction[T any](a *action.ActionResolvable[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		component, err := bootstrap.ResolveToComponent(w, r, resolvers.ActionResolver, views.ActionView, a)
		if err != nil {
			return
		}
		err = component.Render(r.Context(), w)
		if err != nil {
			return
		}
	}
}

func RegisterRoutes[T any](a *action.ActionResolvable[T], mux wrapper.IMux) {
	mux.Handle(a.GetSlug(), RunAction(a))
}
