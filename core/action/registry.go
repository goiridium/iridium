package action

//
//import (
//	"github.com/a-h/templ"
//	"github.com/asosick/iridium/bootstrap"
//	iridiumContext "github.com/asosick/iridium/core/context"
//	actionView "github.com/asosick/iridium/view/components/action"
//	"net/http"
//)
//
//func RegisterActionResolvers() {
//	bootstrap.RegisterNamedResolver[ResolvableAction[iridiumContext.ActionContext]](bootstrap.ActionResolver, func(w http.ResponseWriter, r *http.Request, v ResolvableAction[iridiumContext.ActionContext]) (bootstrap.Resolvable, error) {
//		return bootstrap.ResolvableFunc(func(w http.ResponseWriter, r *http.Request) (any, error) {
//			ctx := iridiumContext.NewActionContext(r, w)
//			return v.Resolve(ctx), nil
//		}), nil
//	})
//}
//
//func RegisterActionRecordResolvers[T any]() {
//	bootstrap.RegisterNamedResolver[ResolvableAction[iridiumContext.RecordActionContext[T]]](bootstrap.ActionResolverRecordAction, func(w http.ResponseWriter, r *http.Request, v ResolvableAction[iridiumContext.RecordActionContext[T]]) (bootstrap.Resolvable, error) {
//		return bootstrap.ResolvableFunc(func(w http.ResponseWriter, r *http.Request) (any, error) {
//			ctx := iridiumContext.NewRecordActionContext[T](r, w)
//			v.action(ctx)
//			return templ.NopComponent, nil
//		}), nil
//	})
//
//}
//
//func RegisterActionViews[T any]() {
//	bootstrap.RegisterNamedView[ConcreteAction](bootstrap.ActionView, func(v ConcreteAction) (templ.Component, error) {
//		return actionView.NewAction(v).Component(), nil
//	})
//}
