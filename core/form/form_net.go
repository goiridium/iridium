package form

import (
	"errors"
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/formstate"
	"github.com/iridiumgo/iridium/core/logger"
	coreNet "github.com/iridiumgo/iridium/core/net"
	"github.com/iridiumgo/iridium/i18n"
	"github.com/iridiumgo/iridium/network/wrapper"
)

func RegisterRoutes[T core.Model](fp *FormResolvable[T], mux wrapper.IMux) {
	if fp.FillViewOverride != "" {
		// Generally used for say a form inside a modal, where the override is the
		// modal content wrapping the normal fill content of a form
		mux.Handle(http.MethodGet+" "+fp.FormRoute, RunRoute(fp, fp.FillViewOverride))
	} else {
		mux.Handle(http.MethodGet+" "+fp.FormRoute, RunRoute(fp))
	}
	// Self-sync replaces the existing <form>, so modal chrome must remain
	// outside the response even when the initial GET uses FormViewModal.
	mux.Handle(http.MethodPost+" "+fp.FormRoute, RunRoute(fp))
	mux.Handle(http.MethodPost+" "+fp.LiveRoute, RunLiveCallback(fp))
	mux.Handle(http.MethodPost+" "+fp.ActionRoute, RunActionCallback(fp))
	fileHandler := RunFileUploadCallback(fp)
	mux.Handle(http.MethodGet+" "+fp.FileUploadRoute, fileHandler)
	mux.Handle(http.MethodPost+" "+fp.FileUploadRoute, fileHandler)
}

func RegisterRoutesWithView[T core.Model](fp *FormResolvable[T], mux wrapper.IMux, viewName string) {
	mux.Handle(http.MethodGet+" "+fp.FormRoute, RunRoute(fp, viewName))
	mux.Handle(http.MethodPost+" "+fp.FormRoute, RunRoute(fp))
	mux.Handle(http.MethodPost+" "+fp.LiveRoute, RunLiveCallback(fp, viewName))
	mux.Handle(http.MethodPost+" "+fp.ActionRoute, RunActionCallback(fp, viewName))
	fileHandler := RunFileUploadCallback(fp)
	mux.Handle(http.MethodGet+" "+fp.FileUploadRoute, fileHandler)
	mux.Handle(http.MethodPost+" "+fp.FileUploadRoute, fileHandler)

}

func RunRoute[T core.Model](cf *FormResolvable[T], view ...string) http.HandlerFunc {
	var viewName = views.FormViewBase
	if len(view) > 0 {
		viewName = view[0]
	}
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		resolver := resolvers.FormResolverFill
		if r.Method == http.MethodPost {
			resolver = resolvers.FormResolverRefresh
		}
		comp, err := bootstrap.ResolveComponentFromResolvableWithRequest[*FormResolvable[T], *FormConcrete, *ctxForm.FormSubmit[T]](
			w, r, resolver, viewName, cf,
		)
		// Treat any error as a failure even when a partial component is returned -
		// rendering a partially-constructed form is worse than a 500.
		if err != nil {
			logger.Error("form fill resolve failed: " + err.Error())
			writeFormError(r, w, err)
			return
		}
		if comp == nil {
			logger.Error("form fill resolve returned nil component")
			i18n.Error(r.Context(), w, coreNet.ErrorTranslationKey(err), coreNet.ErrorStatus(err))
			return
		}
		err = comp.Render(r.Context(), w)
		if err != nil {
			logger.Error("form fill render failed: " + err.Error())
			i18n.Error(r.Context(), w, coreNet.ErrorTranslationKey(err), coreNet.ErrorStatus(err))
			return
		}
	}
}

func RunLiveCallback[T core.Model](cf *FormResolvable[T], view ...string) http.HandlerFunc {
	var viewName = views.FormViewBase
	if len(view) > 0 {
		viewName = view[0]
	}
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		comp, err := bootstrap.ResolveComponentFromResolvableWithRequest[*FormResolvable[T], *FormConcrete, *ctxForm.FormSubmit[T]](
			w, r, resolvers.FormResolverLive, viewName, cf,
		)
		if err != nil {
			logger.Error("form live resolve failed: " + err.Error())
			writeFormError(r, w, err)
			return
		}
		if comp == nil {
			logger.Error("form live resolve returned nil component")
			i18n.Error(r.Context(), w, "errors.internal", http.StatusInternalServerError)
			return
		}
		err = comp.Render(r.Context(), w)
		if err != nil {
			logger.Error("form live render failed: " + err.Error())
			i18n.Error(r.Context(), w, "errors.internal", http.StatusInternalServerError)
			return
		}
	}
}

func RunActionCallback[T core.Model](cf *FormResolvable[T], view ...string) http.HandlerFunc {
	var viewName = views.FormViewBase
	if len(view) > 0 {
		viewName = view[0]
	}
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		comp, err := bootstrap.ResolveComponentFromResolvableWithRequest[*FormResolvable[T], *FormConcrete, *ctxForm.FormSubmit[T]](
			w, r, resolvers.FormResolverAction, viewName, cf,
		)
		if err != nil {
			logger.Error("form action resolve failed: " + err.Error())
			writeFormError(r, w, err)
			return
		}
		if comp != nil {
			err = comp.Render(r.Context(), w)
			if err != nil {
				logger.Error("form action render failed: " + err.Error())
				i18n.Error(r.Context(), w, "errors.internal", http.StatusInternalServerError)
				return
			}
		}
	}
}

func writeFormError(r *http.Request, w http.ResponseWriter, err error) {
	var failure *formstate.Failure
	if errors.As(err, &failure) {
		i18n.Error(r.Context(), w, failure.TranslationKey(), failure.HTTPStatus())
		return
	}
	i18n.Error(r.Context(), w, coreNet.ErrorTranslationKey(err), coreNet.ErrorStatus(err))
}
