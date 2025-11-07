package form

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/network/wrapper"
)

func RunRoute[T any](cf *form.FormResolvable[T], view ...string) http.HandlerFunc {
	var viewName = views.FormViewBase
	if len(view) > 0 {
		viewName = view[0]
	}
	return func(w http.ResponseWriter, r *http.Request) {
		comp, err := bootstrap.ResolveComponentFromResolvableWithRequest[*form.FormResolvable[T], *form.FormConcrete, *context.FormSubmitContext[T]](
			w, r, resolvers.FormResolverFill, viewName, cf,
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

func RunLiveCallback[T any](cf *form.FormResolvable[T], view ...string) http.HandlerFunc {
	var viewName = views.FormViewBase
	if len(view) > 0 {
		viewName = view[0]
	}
	return func(w http.ResponseWriter, r *http.Request) {
		comp, err := bootstrap.ResolveComponentFromResolvableWithRequest[*form.FormResolvable[T], *form.FormConcrete, *context.FormSubmitContext[T]](
			w, r, resolvers.FormResolverLive, viewName, cf,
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

func RunActionCallback[T any](cf *form.FormResolvable[T], view ...string) http.HandlerFunc {
	var viewName = views.FormViewBase
	if len(view) > 0 {
		viewName = view[0]
	}
	return func(w http.ResponseWriter, r *http.Request) {
		// We resolve the resolvable here directly to a templ.Component to handle our action context.
		comp, err := bootstrap.ResolveComponentFromResolvableWithRequest[*form.FormResolvable[T], *form.FormConcrete, *context.FormSubmitContext[T]](
			w, r, resolvers.FormResolverAction, viewName, cf,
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
	if fp.OperationConst != enum.FormOperationView {
		mux.Handle(fp.FormRoute, RunRoute(fp))
		mux.Handle(fp.LiveRoute, RunLiveCallback(fp))
		mux.Handle(fp.ActionRoute, RunActionCallback(fp))
	}
}

func RegisterRoutesWithView[T any](fp *form.FormResolvable[T], mux wrapper.IMux, viewName string) {
	if fp.OperationConst != enum.FormOperationView {
		mux.Handle(fp.FormRoute, RunRoute(fp, viewName))
		mux.Handle(fp.LiveRoute, RunLiveCallback(fp, viewName))
		mux.Handle(fp.ActionRoute, RunActionCallback(fp, viewName))
	}
}
