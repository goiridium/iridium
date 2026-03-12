package iridium

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"strconv"

	defaults2 "github.com/iridiumgo/iridium/bootstrap/defaults"
	"github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/network"
	"github.com/iridiumgo/iridium/network/wrapper"
)

const maxPortAttempts = 10

func InitDefaultBootstraps() {
	defaults.RegisterDefaultViews()
	defaults2.RegisterDefaultOthers()
}

func InitRoutes(mux *http.ServeMux, registry *IridiumApp) {
	network.GeneralRoutes(mux)
	for _, p := range registry.GetPanels() {
		p.RegisterRoutes()
	}
	internalMux := wrapper.NewGeneralMux(mux)
	for _, p := range registry.GetExternalPages() {
		p.RegisterRoutes(internalMux)
	}
}

func Serve(mux *http.ServeMux, app *IridiumApp) {
	host := app.Config.AppHost
	startPort, err := strconv.Atoi(app.Config.AppPort)
	if err != nil {
		logger.Error("invalid port: %s\n", app.Config.AppPort)
		os.Exit(1)
	}

	var (
		ln   net.Listener
		port = startPort
	)

	for range maxPortAttempts {
		addr := fmt.Sprintf("%s:%d", host, port)
		ln, err = net.Listen("tcp", addr)
		if err == nil {
			break
		}
		port++
	}

	if ln == nil {
		logger.Error(
			"no available ports in range %d–%d\n",
			startPort,
			startPort+maxPortAttempts-1,
		)
		os.Exit(1)
	}

	server := &http.Server{Handler: mux}
	app.Config.AppPort = strconv.Itoa(port)

	if app.Config.ShowStartupBanner {
		if port != startPort {
			printStartupBanner(fmt.Sprintf(" due to port %d not being available", startPort))
		} else {
			printStartupBanner("")
		}
	}
	if err := server.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error("error starting server: %s\n", err)
		os.Exit(1)
	}
}

func printStartupBanner(additionalMsg string) {
	const (
		Reset  = "\033[0m"
		Bold   = "\033[1m"
		Cyan   = "\033[36m"
		Orange = "\033[38;5;130m"
		Blue   = "\033[34m"
		Purple = "\033[35m"
		Gray   = "\033[90m"
	)

	addr := config.Config.AppHost + ":" + config.Config.AppPort
	url := "http://" + addr

	banner := `
` + Gray + Bold + `
██╗██████╗ ██╗██████╗ ██╗██╗   ██╗███╗   ███╗
██║██╔══██╗██║██╔══██╗██║██║   ██║████╗ ████║
██║██████╔╝██║██║  ██║██║██║   ██║██╔████╔██║
██║██╔══██╗██║██║  ██║██║██║   ██║██║╚██╔╝██║
██║██║  ██║██║██████╔╝██║╚██████╔╝██║ ╚═╝ ██║
╚═╝╚═╝  ╚═╝╚═╝╚═════╝ ╚═╝ ╚═════╝ ╚═╝     ╚═╝
` + Reset + Gray + `                                    v0.0.1` + Reset + `
` + Blue + `📍 Starting server on ` + hyperlink(url, addr) + additionalMsg + `...` + Reset

	fmt.Println(banner)
}
func hyperlink(url, text string) string {
	return fmt.Sprintf("\033]8;;%s\033\\%s\033]8;;\033\\", url, text)
}
