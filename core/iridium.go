package core

import (
	"errors"
	"fmt"
	"net/http"
	"os"

	"github.com/iridiumgo/iridium/bootstrap"
	_ "github.com/iridiumgo/iridium/bootstrap/defaults"
	_ "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/panel_registry"
	"github.com/iridiumgo/iridium/network"
)

func InitAndServe(mux *http.ServeMux, registry *panel_registry.BaseRegistry) {
	Init(mux, registry)
	Serve(mux)
}

func Init(mux *http.ServeMux, registry *panel_registry.BaseRegistry) {
	network.GeneralRoutes(mux)
	for _, p := range registry.GetPanels() {
		p.RegisterRoutes()
	}
	for _, p := range registry.GetExternalPages() {
		p.RegisterRoutes(mux)
	}
	for path, callback := range bootstrap.GetActionMap() {
		logger.Debug("Registering action: %s\n", path)
		mux.HandleFunc(path, callback)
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
