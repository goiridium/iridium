package core

import (
	"errors"
	"fmt"
	"github.com/asosick/iridium/core/panel"
	"github.com/asosick/iridium/core/registry"
	"github.com/asosick/iridium/network"
	"github.com/asosick/iridium/network/middleware"
	"net/http"
	"os"
)

func Run(mux *http.ServeMux, registry *registry.BaseRegistry) {
	network.GeneralRoutes(mux)
	for _, p := range registry.GetPanels() {
		network.PanelRoutes(&p, mux)
	}
	fmt.Println("Listening on :3333")
	err := http.ListenAndServe(":3333", middleware.Spa(mux))
	if errors.Is(err, http.ErrServerClosed) {
		fmt.Printf("server closed\n")
	} else if err != nil {
		fmt.Printf("error starting server: %s\n", err)
		os.Exit(1)
	}
}

func applyMiddleware(mux *http.ServeMux, p panel.Panel) {
	for _, middleware := range p.GetAuthMiddleware() {

	}
}
