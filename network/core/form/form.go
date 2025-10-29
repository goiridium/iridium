package form

import (
	"net/http"

	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/network/wrapper"
)

func RunRoute[T any](cf *form.FormResolvable[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		comp, err := bootstrap.ResolveComponentFromResolvableWithRequest[*form.FormResolvable[T], *form.FormConcrete, *context.FormSubmitContext[T]](
			w, r, resolvers.FormResolverFill, views.FormViewBase, cf,
		)
		if comp == nil {
			logger.Assert(err.Error())
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		err = comp.Render(r.Context(), w)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}
}

func RunLiveCallback[T any](cf *form.FormResolvable[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		comp, err := bootstrap.ResolveComponentFromResolvableWithRequest[*form.FormResolvable[T], *form.FormConcrete, *context.FormSubmitContext[T]](
			w, r, resolvers.FormResolverLive, views.FormViewBase, cf,
		)
		if comp == nil {
			logger.Assert(err.Error())
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		err = comp.Render(r.Context(), w)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}
}

func RunActionCallback[T any](cf *form.FormResolvable[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// We resolve the resolvable here directly to a templ.Component to handle our action context.
		comp, err := bootstrap.ResolveConcreteWithRequest[*form.FormResolvable[T], templ.Component, *context.FormSubmitContext[T]](
			w, r, resolvers.FormResolverAction, cf,
		)
		if err != nil {
			logger.Assert(err.Error())
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		err = comp.Render(r.Context(), w)
		if err != nil {
			logger.Assert(err.Error())
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}
}

func RegisterRoutes[T any](fp *form.FormResolvable[T], mux wrapper.IMux) {
	if fp.Operation != enum.FormOperationView {
		mux.Handle(fp.Route, RunRoute(fp))
		mux.Handle(fp.LiveRoute, RunLiveCallback(fp))
		mux.Handle(fp.ActionRoute, RunActionCallback(fp))
	}
	// Register any form field actions
	fp.FormDefinition.Actionable.Execute(mux)

	//for _, f := range fp.FormDefinition.FieldsArr {
	//	for _, action := range f.GetActions() {
	//		mux.Handle(fp.Route+"/"+f.GetKey()+"/action/"+action.RouteName, action.Callback)
	//	}
	//}
}
