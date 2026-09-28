package iridium

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	defaults2 "github.com/iridiumgo/iridium/bootstrap/defaults"
	"github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/asset"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/network"
	"github.com/iridiumgo/iridium/network/sse"
)

const maxPortAttempts = 10

func InitDefaultBootstraps() {
	defaults.RegisterDefaultViews()
	defaults2.RegisterDefaultOthers()
}

func InitRoutes(mux *http.ServeMux, registry *IridiumApp) {
	network.GeneralRoutes(mux)
	// Serve consumer-registered assets (asset.Register / asset.Favicon).
	asset.RegisterRoutes(mux)
	for _, p := range registry.GetPanels() {
		p.RegisterRoutes()
	}
}

// newServer builds the HTTP server Serve runs.
//
// Conservative defaults protect against Slowloris and runaway requests.
// WriteTimeout is deliberately unset so SSE long-lived streams aren't
// killed mid-connection; tune here if you introduce non-SSE long polls.
// ReadTimeout covers a whole request body, uploads included, so it comes
// from the config (30 seconds unless set).
//
// MaxHeaderBytes caps per-connection header size - this applies to the
// SSE handshake (and any future WebSocket upgrade), not the streamed
// body that follows. Go's default is 1 MiB, which is a Slowloris-style
// DoS footgun; 64 KiB is generous for legitimate traffic (cookies +
// CSRF + Referer + HTMX headers all fit comfortably under 8 KiB).
func newServer(mux *http.ServeMux, cfg *config.IridiumConfig) *http.Server {
	server := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       cfg.GetReadTimeout(),
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 16, // 64 KiB
	}
	// An open SSE stream never finishes by itself, so Shutdown would wait out
	// the whole drain for any open tab; closing the broker ends the streams.
	server.RegisterOnShutdown(func() {
		if sse.GlobalBroker != nil {
			sse.GlobalBroker.Close()
		}
	})
	return server
}

// Serve listens on the configured host and port and blocks until the server
// stops. It returns nil after a graceful shutdown on SIGINT/SIGTERM, and an
// error when the server cannot start (invalid port, no port could be bound) or
// stops unexpectedly. Serve never exits the process; the caller decides what a
// failure means, e.g. log.Fatal(app.Serve(mux)).
func Serve(mux *http.ServeMux, app *IridiumApp) error {
	host := app.Config.AppHost
	startPort, err := strconv.Atoi(app.Config.AppPort)
	if err != nil {
		logger.Error("invalid port: %s", app.Config.AppPort)
		return fmt.Errorf("iridium: invalid port %q: %w", app.Config.AppPort, err)
	}

	var (
		ln        net.Listener
		port      = startPort
		listenErr error
	)

	for range maxPortAttempts {
		addr := net.JoinHostPort(host, strconv.Itoa(port))
		ln, listenErr = net.Listen("tcp", addr)
		if listenErr == nil {
			break
		}
		port++
	}

	if ln == nil {
		logger.Error(
			"no available ports in range %d–%d: %v",
			startPort,
			startPort+maxPortAttempts-1,
			listenErr,
		)
		return fmt.Errorf("iridium: no available ports in range %d–%d: %w", startPort, startPort+maxPortAttempts-1, listenErr)
	}

	server := newServer(mux, app.Config)
	app.Config.AppPort = strconv.Itoa(port)
	frontEndURL := frontendURL(app.Config.AppHost, app.Config.AppPort)

	if app.Config.ShowStartupBanner {
		if port != startPort {
			printStartupBanner(frontEndURL, fmt.Sprintf(" due to port %d not being available", startPort))
		} else {
			printStartupBanner(frontEndURL, "")
		}
	} else if app.Config.EnableInternalLogging {
		logger.Info("Front-end: %s", hyperlink(frontEndURL, frontEndURL))
	}

	// Graceful shutdown: on SIGINT/SIGTERM, stop accepting new connections
	// and give in-flight requests up to 30s to complete before forcing exit.
	shutdownCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serveErr := make(chan error, 1)
	go func() { serveErr <- server.Serve(ln) }()

	select {
	case err := <-serveErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("error starting server: %s", err)
			return fmt.Errorf("iridium: server stopped: %w", err)
		}
		return nil
	case <-shutdownCtx.Done():
		logger.Info("shutdown signal received; draining connections")
		drainCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		// The shutdown was requested, so an incomplete drain (for example an
		// open SSE stream) is logged rather than reported as a failure.
		if err := server.Shutdown(drainCtx); err != nil {
			logger.Error("graceful shutdown failed: %s", err)
		}
		return nil
	}
}

func frontendURL(host string, port string) string {
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "localhost"
	}
	scheme := "http"
	if port == "443" {
		scheme = "https"
		port = ""
	}
	if port == "" {
		return scheme + "://" + host
	}
	return scheme + "://" + net.JoinHostPort(host, port)
}

func printStartupBanner(frontEndURL string, additionalMsg string) {
	const (
		Reset  = "\033[0m"
		Bold   = "\033[1m"
		Cyan   = "\033[36m"
		Orange = "\033[38;5;130m"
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
` + Reset + Gray + `                                    v0.0.1` + Reset + `
` + Blue + `Front-end: ` + hyperlink(frontEndURL, frontEndURL) + additionalMsg + Reset

	fmt.Println(banner)
}
func hyperlink(url, text string) string {
	return fmt.Sprintf("\033]8;;%s\033\\%s\033]8;;\033\\", url, text)
}
