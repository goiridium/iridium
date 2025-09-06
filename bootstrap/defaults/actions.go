package defaults

import (
	"github.com/a-h/templ"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/views"
	"github.com/asosick/iridium/core/action"
	actionView "github.com/asosick/iridium/view/components/action"
)

func actions() {
	// bootstrap.RegisterNamedResolver[action.ActionResolvable[context.ActionContext]](
	// 	resolvers.ActionResolver, func(w http.ResponseWriter, r *http.Request, v action.ActionResolvable[context.ActionContext]) (bootstrap.Resolvable, error) {
	// 		func(w http.ResponseWriter, r *http.Request, v action.ActionResolvable[context.ActionContext]) (bootstrap.Resolvable, error) {
	// 			return bootstrap.ResolvableFunc(
	// 				func(w http.ResponseWriter, r *http.Request) (any, error) {
	// 					ctx := context.NewActionContext(r,w)
	// 					v.Resolve()
	//
	// 				}
	// 	}
	// )

	bootstrap.RegisterNamedView[*action.ActionConcrete](
		views.ActionView, func(v *action.ActionConcrete) (templ.Component, error) {
			return actionView.NewAction(*v).Component(), nil
		},
	)
}
