package network

import "net/http"

type Mux interface {
	Handle(pattern string, handler func(w http.ResponseWriter, r *http.Request))
	HandleFunc(pattern string, handler http.HandlerFunc)
}
