package wrapper

import "net/http"

// Registrar is the registration boundary shared by ServeMux and the wrappers.
type Registrar interface {
	HandleFunc(pattern string, handler func(w http.ResponseWriter, r *http.Request))
	Handle(pattern string, handler http.Handler)
}

type IMux interface {
	Registrar
	WithMiddleware(middleware ...func(http.Handler) http.Handler) IMux
}
