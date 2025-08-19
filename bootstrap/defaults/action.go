package defaults

import (
	"github.com/a-h/templ"
	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/core/action"
	iridiumContext "github.com/asosick/iridium/core/context"
	actionView "github.com/asosick/iridium/view/components/action"
	"net/http"
)

func RegisterActionResolvers() {
	bootstrap.RegisterNamedResolver[action.ResolvableAction[iridiumContext.ActionContext]](bootstrap.ActionResolver, func(w http.ResponseWriter, r *http.Request, v action.ResolvableAction[iridiumContext.ActionContext]) (bootstrap.Resolvable, error) {
		return bootstrap.ResolvableFunc(func(w http.ResponseWriter, r *http.Request) (any, error) {
			ctx := iridiumContext.NewActionContext(r, w)
			return v.Resolve(ctx), nil
		}), nil
	})
}

func RegisterActionRecordResolvers[T any]() {
	bootstrap.RegisterNamedResolver[action.ResolvableAction[iridiumContext.RecordActionContext[T]]](bootstrap.ActionResolverRecordAction, func(w http.ResponseWriter, r *http.Request, v action.ResolvableAction[iridiumContext.RecordActionContext[T]]) (bootstrap.Resolvable, error) {
		return bootstrap.ResolvableFunc(func(w http.ResponseWriter, r *http.Request) (any, error) {
			ctx := iridiumContext.NewRecordActionContext[T](r, w)
			return v.Resolve(ctx), nil
		}), nil
	})
}

func RegisterActionViews[T any]() {
	bootstrap.RegisterNamedView[action.ConcreteAction](bootstrap.ActionView, func(v action.ConcreteAction) (templ.Component, error) {
		return actionView.NewAction(v).Component(), nil
	})
}
