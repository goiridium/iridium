package form

import (
	"errors"
	"github.com/a-h/templ"
	"net/http"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/formstate"
	"github.com/goiridium/iridium/core/logger"
	coreNet "github.com/goiridium/iridium/core/net"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/network/wrapper"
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
	mux.Handle(http.MethodPost+" "+fp.FormRoute+"/search", RunSelectSearchCallback(fp))
}

func RegisterRoutesWithView[T core.Model](fp *FormResolvable[T], mux wrapper.IMux, viewName string) {
	mux.Handle(http.MethodGet+" "+fp.FormRoute, RunRoute(fp, viewName))
	mux.Handle(http.MethodPost+" "+fp.FormRoute, RunRoute(fp))
	mux.Handle(http.MethodPost+" "+fp.LiveRoute, RunLiveCallback(fp, viewName))
	mux.Handle(http.MethodPost+" "+fp.ActionRoute, RunActionCallback(fp, viewName))
	fileHandler := RunFileUploadCallback(fp)
	mux.Handle(http.MethodGet+" "+fp.FileUploadRoute, fileHandler)
	mux.Handle(http.MethodPost+" "+fp.FileUploadRoute, fileHandler)
	mux.Handle(http.MethodPost+" "+fp.FormRoute+"/search", RunSelectSearchCallback(fp))
}

func RunRoute[T core.Model](cf *FormResolvable[T], view ...string) http.HandlerFunc {
	viewName := formViewName(view)
	return func(w http.ResponseWriter, r *http.Request) {
		resolver := resolvers.FormResolverFill
		if r.Method == http.MethodPost {
			resolver = resolvers.FormResolverRefresh
		}
		serveFormFill(w, r, func() (templ.Component, error) {
			return registry.ResolveComponentFromResolvableWithRequest[*FormResolvable[T], *FormConcrete, *ctxForm.FormSubmit[T]](
				w, r, resolver, viewName, cf,
			)
		})
	}
}

func RunLiveCallback[T core.Model](cf *FormResolvable[T], view ...string) http.HandlerFunc {
	viewName := formViewName(view)
	return func(w http.ResponseWriter, r *http.Request) {
		serveFormLive(w, r, func() (templ.Component, error) {
			return registry.ResolveComponentFromResolvableWithRequest[*FormResolvable[T], *FormConcrete, *ctxForm.FormSubmit[T]](
				w, r, resolvers.FormResolverLive, viewName, cf,
			)
		})
	}
}

func RunActionCallback[T core.Model](cf *FormResolvable[T], view ...string) http.HandlerFunc {
	viewName := formViewName(view)
	return func(w http.ResponseWriter, r *http.Request) {
		serveFormAction(w, r, func() (templ.Component, error) {
			return registry.ResolveComponentFromResolvableWithRequest[*FormResolvable[T], *FormConcrete, *ctxForm.FormSubmit[T]](
				w, r, resolvers.FormResolverAction, viewName, cf,
			)
		})
	}
}

// formViewName is the form's view: the one given, or the base form view.
func formViewName(view []string) string {
	if len(view) > 0 {
		return view[0]
	}
	return views.FormViewBase
}

// serveFormFill renders a form for its fill and refresh routes. The routes'
// handlers are typed by the model; what they do with the resolved form is
// the same for every model, so it is compiled once.
func serveFormFill(w http.ResponseWriter, r *http.Request, resolve func() (templ.Component, error)) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	comp, err := resolve()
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

// serveFormLive renders a form for its live route.
func serveFormLive(w http.ResponseWriter, r *http.Request, resolve func() (templ.Component, error)) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	comp, err := resolve()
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

// serveFormAction renders a form for its action route. An action may answer
// with nothing.
func serveFormAction(w http.ResponseWriter, r *http.Request, resolve func() (templ.Component, error)) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	comp, err := resolve()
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

func writeFormError(r *http.Request, w http.ResponseWriter, err error) {
	var failure *formstate.Failure
	if errors.As(err, &failure) {
		i18n.Error(r.Context(), w, failure.TranslationKey(), failure.HTTPStatus())
		return
	}
	i18n.Error(r.Context(), w, coreNet.ErrorTranslationKey(err), coreNet.ErrorStatus(err))
}
