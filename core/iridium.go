package core

import (
	"errors"
	"fmt"
	"github.com/asosick/iridium/core/registry"
	"github.com/asosick/iridium/network"
	"net/http"
	"os"
)

func Run(mux *http.ServeMux, registry *registry.BaseRegistry) {
	network.GeneralRoutes(mux)
	for _, p := range registry.GetPanels() {
		p.RegisterRoutes()
		// Todo - change general route when can customize the dashboard page.
		network.DashboardRoute(p, p.PanelMux)
	}
	fmt.Println("Listening on :3333")
	err := http.ListenAndServe(":3333", mux)
	if errors.Is(err, http.ErrServerClosed) {
		fmt.Printf("server closed\n")
	} else if err != nil {
		fmt.Printf("error starting server: %s\n", err)
		os.Exit(1)
	}
}
