package helpers

import (
	"fmt"
	"net/http"
)

func RegisterRoute(mux *http.ServeMux, route string, fn func(w http.ResponseWriter, r *http.Request)) {
	fmt.Println("Registering route: " + route)
	mux.HandleFunc(route, fn)
}
