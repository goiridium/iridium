package form

import (
	"net/http"
	"reflect"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/files/util"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/form/options"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/network/helpers"
	"github.com/iridiumgo/iridium/network/wrapper"
)

func RegisterRoutes[T core.Model](fp *form.FormResolvable[T], mux wrapper.IMux) {
	mux.Handle(fp.FormRoute, RunRoute(fp))
	mux.Handle(fp.LiveRoute, RunLiveCallback(fp))
	mux.Handle(fp.ActionRoute, RunActionCallback(fp))
	mux.Handle(fp.FileUploadRoute, RunFileUploadCallback(fp))

}

func RegisterRoutesWithView[T core.Model](fp *form.FormResolvable[T], mux wrapper.IMux, viewName string) {
	mux.Handle(fp.FormRoute, RunRoute(fp, viewName))
	mux.Handle(fp.LiveRoute, RunLiveCallback(fp, viewName))
	mux.Handle(fp.ActionRoute, RunActionCallback(fp, viewName))
	mux.Handle(fp.FileUploadRoute, RunFileUploadCallback(fp))

}

func RunRoute[T core.Model](cf *form.FormResolvable[T], view ...string) http.HandlerFunc {
	var viewName = views.FormViewBase
	if len(view) > 0 {
		viewName = view[0]
	}
	return func(w http.ResponseWriter, r *http.Request) {
		comp, err := bootstrap.ResolveComponentFromResolvableWithRequest[*form.FormResolvable[T], *form.FormConcrete, *ctxPage.FormSubmit[T]](
			w, r, resolvers.FormResolverFill, viewName, cf,
		)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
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

func RunLiveCallback[T core.Model](cf *form.FormResolvable[T], view ...string) http.HandlerFunc {
	var viewName = views.FormViewBase
	if len(view) > 0 {
		viewName = view[0]
	}
	return func(w http.ResponseWriter, r *http.Request) {
		comp, err := bootstrap.ResolveComponentFromResolvableWithRequest[*form.FormResolvable[T], *form.FormConcrete, *ctxPage.FormSubmit[T]](
			w, r, resolvers.FormResolverLive, viewName, cf,
		)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if comp == nil {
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

func RunActionCallback[T core.Model](cf *form.FormResolvable[T], view ...string) http.HandlerFunc {
	var viewName = views.FormViewBase
	if len(view) > 0 {
		viewName = view[0]
	}
	return func(w http.ResponseWriter, r *http.Request) {
		comp, err := bootstrap.ResolveComponentFromResolvableWithRequest[*form.FormResolvable[T], *form.FormConcrete, *ctxPage.FormSubmit[T]](
			w, r, resolvers.FormResolverAction, viewName, cf,
		)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err != nil {
			logger.Assert(err.Error())
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		if comp != nil {
			err = comp.Render(r.Context(), w)
			if err != nil {
				logger.Assert(err.Error())
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}
		}
	}
}
