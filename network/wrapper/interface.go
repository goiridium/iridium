package wrapper

import "net/http"

type IMux interface {
	HandleFunc(pattern string, handler func(w http.ResponseWriter, r *http.Request))
	Handle(pattern string, handler http.Handler)
	WithMiddleware(middleware ...func(http.Handler) http.Handler) IMux
}
