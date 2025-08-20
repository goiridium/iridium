package core

import (
	"errors"
	"fmt"
	"github.com/asosick/iridium/core/logger"
	"github.com/asosick/iridium/core/registry"
	"github.com/asosick/iridium/network"
	"net/http"
	"os"
)

func InitAndServe(mux *http.ServeMux, registry *registry.BaseRegistry) {
	Init(mux, registry)
	Serve(mux)
}

func Init(mux *http.ServeMux, registry *registry.BaseRegistry) {
	network.GeneralRoutes(mux)
	for _, p := range registry.GetPanels() {
		p.RegisterRoutes()
		// Todo - change general route when can customize the dashboard page.
		network.DashboardRoute(p, p.PanelMux)
	}

	for _, p := range registry.GetExternalPages() {
		p.RegisterRoutes(mux)
	}
}

func Serve(mux *http.ServeMux) {
	printStartupBanner()
	err := http.ListenAndServe(":3333", mux)
	if errors.Is(err, http.ErrServerClosed) {
		logger.Debug("server closed\n")
	} else if err != nil {
		logger.Error("error starting server: %s\n", err)
		os.Exit(1)
	}
}

func printStartupBanner() {
	const (
		Reset  = "\033[0m"
		Bold   = "\033[1m"
		Cyan   = "\033[36m"
		Blue   = "\033[34m"
		Purple = "\033[35m"
		Gray   = "\033[90m"
	)

	banner := `
` + Gray + Bold + `
██╗██████╗ ██╗██████╗ ██╗██╗   ██╗███╗   ███╗
██║██╔══██╗██║██╔══██╗██║██║   ██║████╗ ████║
██║██████╔╝██║██║  ██║██║██║   ██║██╔████╔██║
██║██╔══██╗██║██║  ██║██║██║   ██║██║╚██╔╝██║
██║██║  ██║██║██████╔╝██║╚██████╔╝██║ ╚═╝ ██║
╚═╝╚═╝  ╚═╝╚═╝╚═════╝ ╚═╝ ╚═════╝ ╚═╝     ╚═╝
` + Reset + Purple + `                                    v0.0.1` + Reset + `
` + Blue + `📍 Starting server on http://localhost:3333` + Reset + `
`

	fmt.Print(banner)
}
