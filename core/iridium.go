package core

import (
	"errors"
	"fmt"
	"net/http"
	"os"

	"github.com/iridiumgo/iridium/bootstrap/contexts/factories"
	defaults2 "github.com/iridiumgo/iridium/bootstrap/defaults"
	defaults3 "github.com/iridiumgo/iridium/bootstrap/resolvers/defaults"
	"github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/panel_registry"
	"github.com/iridiumgo/iridium/network"
)

func InitAndServe(mux *http.ServeMux, registry *panel_registry.BaseRegistry) {
	//InitDefaultBootstraps()
	InitRoutes(mux, registry)
	Serve(mux)
}

func InitDefaultBootstraps() {
	factories.RegisterDefaultContexts()
	defaults.RegisterDefaultViews()
	defaults2.RegisterDefaultOthers()
	defaults3.RegisterDefaultResolvers()
}

func InitRoutes(mux *http.ServeMux, registry *panel_registry.BaseRegistry) {
	network.GeneralRoutes(mux)
	for _, p := range registry.GetPanels() {
		p.RegisterRoutes()
	}
	for _, p := range registry.GetExternalPages() {
		p.RegisterRoutes(mux)
	}
}

func Serve(mux *http.ServeMux) {
	printStartupBanner()
	err := http.ListenAndServe(config.Config.AppHost+":"+config.Config.AppPort, mux)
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
` + Blue + `📍 Starting server on ` + config.Config.AppHost + `:` + config.Config.AppPort + `...` + Reset

	fmt.Println(banner)
}
