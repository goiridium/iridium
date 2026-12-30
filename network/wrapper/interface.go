package wrapper

import (
	"context"
	"net/http"
)

// Registrar is the registration boundary shared by ServeMux and the wrappers.
type Registrar interface {
	HandleFunc(pattern string, handler func(w http.ResponseWriter, r *http.Request))
	Handle(pattern string, handler http.Handler)
}

type IMux interface {
	Registrar
	WithMiddleware(middleware ...func(http.Handler) http.Handler) IMux
}

// ContextOf returns the context of the app that serves mux's routes
// (GeneralMux.InContext), for what a page or a form checks as it registers its
// own, such as the app's config (config.From). It is an empty context for a
// mux outside an app.
func ContextOf(mux Registrar) context.Context {
	if m, ok := mux.(interface{ appContext() context.Context }); ok {
		return m.appContext()
	}
	return context.Background()
}
