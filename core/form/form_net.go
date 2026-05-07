package form

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/network/wrapper"
)

func RegisterRoutes[T core.Model](fp *FormResolvable[T], mux wrapper.IMux) {
	// Fill (initial GET render) honors FillViewOverride if a feature
	// like the action-modal flow has set it. Live and action routes
	// always use the default form view so morph-target swaps only
	// replace the inner <form> on subsequent requests — chrome rendered
	// once during fill stays put across re-renders.
	if fp.FillViewOverride != "" {
		mux.Handle(fp.FormRoute, RunRoute(fp, fp.FillViewOverride))
	} else {
		mux.Handle(fp.FormRoute, RunRoute(fp))
	}
	mux.Handle(fp.LiveRoute, RunLiveCallback(fp))
	mux.Handle(fp.ActionRoute, RunActionCallback(fp))
	mux.Handle(fp.FileUploadRoute, RunFileUploadCallback(fp))
}

func RegisterRoutesWithView[T core.Model](fp *FormResolvable[T], mux wrapper.IMux, viewName string) {
	mux.Handle(fp.FormRoute, RunRoute(fp, viewName))
	mux.Handle(fp.LiveRoute, RunLiveCallback(fp, viewName))
	mux.Handle(fp.ActionRoute, RunActionCallback(fp, viewName))
	mux.Handle(fp.FileUploadRoute, RunFileUploadCallback(fp))

}

func RunRoute[T core.Model](cf *FormResolvable[T], view ...string) http.HandlerFunc {
	var viewName = views.FormViewBase
	if len(view) > 0 {
		viewName = view[0]
	}
	return func(w http.ResponseWriter, r *http.Request) {
		comp, err := bootstrap.ResolveComponentFromResolvableWithRequest[*FormResolvable[T], *FormConcrete, *ctxForm.FormSubmit[T]](
			w, r, resolvers.FormResolverFill, viewName, cf,
		)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		// Treat any error as a failure even when a partial component is returned —
		// rendering a partially-constructed form is worse than a 500.
		if err != nil {
			logger.Error("form fill resolve failed: " + err.Error())
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		if comp == nil {
			logger.Error("form fill resolve returned nil component")
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		err = comp.Render(r.Context(), w)
		if err != nil {
			logger.Error("form fill render failed: " + err.Error())
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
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
		comp, err := bootstrap.ResolveComponentFromResolvableWithRequest[*FormResolvable[T], *FormConcrete, *ctxForm.FormSubmit[T]](
			w, r, resolvers.FormResolverLive, viewName, cf,
		)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err != nil {
			logger.Error("form live resolve failed: " + err.Error())
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		if comp == nil {
			logger.Error("form live resolve returned nil component")
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		err = comp.Render(r.Context(), w)
		if err != nil {
			logger.Error("form live render failed: " + err.Error())
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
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
		comp, err := bootstrap.ResolveComponentFromResolvableWithRequest[*FormResolvable[T], *FormConcrete, *ctxForm.FormSubmit[T]](
			w, r, resolvers.FormResolverAction, viewName, cf,
		)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err != nil {
			logger.Error("form action resolve failed: " + err.Error())
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		if comp != nil {
			err = comp.Render(r.Context(), w)
			if err != nil {
				logger.Error("form action render failed: " + err.Error())
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}
		}
	}
}
