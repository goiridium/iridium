package form

import (
	"errors"
	"net/http"
	"reflect"

	"github.com/a-h/templ"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/callbackerr"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/formstate"
	coreNet "github.com/goiridium/iridium/core/net"
	"github.com/goiridium/iridium/core/report"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
	"github.com/goiridium/iridium/network/wrapper"
)

func RegisterRoutes[T core.Model](fp *FormResolvable[T], mux wrapper.IMux) {
	checkFields(fp, mux)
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
	checkFields(fp, mux)
	mux.Handle(http.MethodGet+" "+fp.FormRoute, RunRoute(fp, viewName))
	mux.Handle(http.MethodPost+" "+fp.FormRoute, RunRoute(fp))
	mux.Handle(http.MethodPost+" "+fp.LiveRoute, RunLiveCallback(fp, viewName))
	mux.Handle(http.MethodPost+" "+fp.ActionRoute, RunActionCallback(fp, viewName))
	fileHandler := RunFileUploadCallback(fp)
	mux.Handle(http.MethodGet+" "+fp.FileUploadRoute, fileHandler)
	mux.Handle(http.MethodPost+" "+fp.FileUploadRoute, fileHandler)
	mux.Handle(http.MethodPost+" "+fp.FormRoute+"/search", RunSelectSearchCallback(fp))
}

// checkFields checks what the form's fields ask for that can't work, as the app
// starts.
func checkFields[T core.Model](fp *FormResolvable[T], mux wrapper.IMux) {
	fd := fp.FormDefinition
	if fd == nil {
		return
	}
	nodes := make([]*field.FieldNode, len(fd.schemaFields))
	for i, f := range fd.schemaFields {
		nodes[i] = f.FieldNode()
	}
	columns, _ := fd.ModelDriver.StaticValue.(driver.IColumnChecker)
	refuseUncheckable(nodes, reflect.TypeFor[T](), fd.ModelDriver.IsSet(), columns, false)
	cfg := config.From(wrapper.ContextOf(mux))
	refuseLongerThan(cfg.FormStateLimits.StringBytes(), nodes)
	warnOfUploadLimits(nodes, cfg, fp.FormRoute)
}

func RunRoute[T core.Model](cf *FormResolvable[T], view ...string) http.HandlerFunc {
	viewName := formViewName(view)
	return func(w http.ResponseWriter, r *http.Request) {
		r = callbackerr.Request(r)
		resolver := resolvers.FormResolverFill
		if r.Method == http.MethodPost {
			resolver = resolvers.FormResolverRefresh
		}
		serveFormFill(w, r, func() (templ.Component, error) {
			return registry.ResolveComponentFromResolvableWithRequest[*FormResolvable[T], *FormConcrete, *ctxform.FormSubmit[T]](
				w, r, resolver, viewName, cf,
			)
		})
	}
}

func RunLiveCallback[T core.Model](cf *FormResolvable[T], view ...string) http.HandlerFunc {
	viewName := formViewName(view)
	return func(w http.ResponseWriter, r *http.Request) {
		r = callbackerr.Request(r)
		serveFormLive(w, r, func() (templ.Component, error) {
			return registry.ResolveComponentFromResolvableWithRequest[*FormResolvable[T], *FormConcrete, *ctxform.FormSubmit[T]](
				w, r, resolvers.FormResolverLive, viewName, cf,
			)
		})
	}
}

func RunActionCallback[T core.Model](cf *FormResolvable[T], view ...string) http.HandlerFunc {
	viewName := formViewName(view)
	return func(w http.ResponseWriter, r *http.Request) {
		r = callbackerr.Request(r)
		serveFormAction(w, r, func() (templ.Component, error) {
			return registry.ResolveComponentFromResolvableWithRequest[*FormResolvable[T], *FormConcrete, *ctxform.FormSubmit[T]](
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
	return viewname.FormViewBase
}

// serveFormFill renders a form for its fill and refresh routes. The routes'
// handlers are typed by the model; what they do with the resolved form is
// the same for every model, so it is compiled once.
func serveFormFill(w http.ResponseWriter, r *http.Request, resolve func() (templ.Component, error)) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	comp, err := resolve()
	if failed := callbackerr.Err(r.Context()); failed != nil {
		failFormCallback(r, w, "form fill", failed)
		return
	}
	// Treat any error as a failure even when a partial component is returned -
	// rendering a partially-constructed form is worse than a 500.
	if err != nil {
		report.Failed(r, "form fill resolve", err)
		writeFormError(r, w, err)
		return
	}
	if comp == nil {
		report.Error(r, errors.New("form fill resolve returned no component"))
		i18n.Error(r.Context(), w, "errors.internal", http.StatusInternalServerError)
		return
	}
	err = callbackerr.Render(r.Context(), w, comp)
	if failed := callbackerr.Err(r.Context()); failed != nil {
		failFormCallback(r, w, "form fill render", failed)
		return
	}
	if err != nil {
		report.Failed(r, "form fill render", err)
		i18n.Error(r.Context(), w, coreNet.ErrorTranslationKey(err), coreNet.ErrorStatus(err))
		return
	}
}

// serveFormLive renders a form for its live route.
func serveFormLive(w http.ResponseWriter, r *http.Request, resolve func() (templ.Component, error)) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	comp, err := resolve()
	if failed := callbackerr.Err(r.Context()); failed != nil {
		failFormCallback(r, w, "form live", failed)
		return
	}
	if err != nil {
		report.Failed(r, "form live resolve", err)
		writeFormError(r, w, err)
		return
	}
	if comp == nil {
		report.Error(r, errors.New("form live resolve returned no component"))
		i18n.Error(r.Context(), w, "errors.internal", http.StatusInternalServerError)
		return
	}
	err = callbackerr.Render(r.Context(), w, comp)
	if failed := callbackerr.Err(r.Context()); failed != nil {
		failFormCallback(r, w, "form live render", failed)
		return
	}
	if err != nil {
		report.Errorf(r, "form live render failed: %w", err)
		i18n.Error(r.Context(), w, "errors.internal", http.StatusInternalServerError)
		return
	}
}

// serveFormAction renders a form for its action route. An action may answer
// with nothing.
func serveFormAction(w http.ResponseWriter, r *http.Request, resolve func() (templ.Component, error)) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	comp, err := resolve()
	if failed := callbackerr.Err(r.Context()); failed != nil {
		failFormCallback(r, w, "form action", failed)
		return
	}
	if err != nil {
		report.Failed(r, "form action resolve", err)
		writeFormError(r, w, err)
		return
	}
	if comp != nil {
		err = callbackerr.Render(r.Context(), w, comp)
		if failed := callbackerr.Err(r.Context()); failed != nil {
			failFormCallback(r, w, "form action render", failed)
			return
		}
		if err != nil {
			report.Errorf(r, "form action render failed: %w", err)
			i18n.Error(r.Context(), w, "errors.internal", http.StatusInternalServerError)
			return
		}
	}
}

// failFormCallback answers a form request that a builder callback failed
// (callbackerr) with the error, as a 500 unless the error declares another
// status. The headers the request set for the answer it gives up go: htmx
// would still follow an HX-Redirect or fire HX-Trigger's events (a success
// toast) sent with the error.
func failFormCallback(r *http.Request, w http.ResponseWriter, what string, err error) {
	report.Failed(r, what, err)
	coreNet.DropHandlerHeaders(w.Header())
	writeFormError(r, w, err)
}

func writeFormError(r *http.Request, w http.ResponseWriter, err error) {
	var failure *formstate.Failure
	if errors.As(err, &failure) {
		i18n.Error(r.Context(), w, failure.TranslationKey(), failure.HTTPStatus())
		return
	}
	i18n.Error(r.Context(), w, coreNet.ErrorTranslationKey(err), coreNet.ErrorStatus(err))
}
