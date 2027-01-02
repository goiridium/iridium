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

	defaults2 "github.com/goiridium/iridium/bootstrap/defaults"
	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/asset"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/version"
	"github.com/goiridium/iridium/network"
	"github.com/goiridium/iridium/network/wrapper"
)

const maxPortAttempts = 10

// listen binds host and port. In development a port already in use moves it
// to the next one, up to maxPortAttempts ports, so a second local copy of the
// app still starts. Elsewhere a port in use is an error: a firewall, proxy or
// load balancer sends traffic to the configured port only, so moving would
// leave the app unreachable with no sign of why. Any other failure (an
// address not on this machine, a port that needs privileges) is returned at
// once.
func listen(host string, startPort int, development bool) (net.Listener, error) {
	attempts := 1
	if development {
		attempts = maxPortAttempts
	}
	var inUse error
	for port := startPort; port < startPort+attempts; port++ {
		addr := net.JoinHostPort(host, strconv.Itoa(port))
		ln, err := net.Listen("tcp", addr)
		if err == nil {
			return ln, nil
		}
		if !errors.Is(err, syscall.EADDRINUSE) {
			return nil, fmt.Errorf("iridium: cannot listen on %s: %w", addr, err)
		}
		inUse = err
	}
	if attempts == 1 {
		return nil, fmt.Errorf("iridium: %s is already in use (AppHost/AppPort): %w", net.JoinHostPort(host, strconv.Itoa(startPort)), inUse)
	}
	return nil, fmt.Errorf("iridium: ports %d to %d on %s are all in use: %w", startPort, startPort+attempts-1, host, inUse)
}

func InitDefaultBootstraps() {
	defaults.RegisterDefaultViews()
	defaults2.RegisterDefaultOthers()
}

func InitRoutes(mux wrapper.Registrar, registry *IridiumApp) {
	network.GeneralRoutes(mux)
	// Serve consumer-registered assets (asset.Register / asset.Favicon).
	asset.RegisterRoutes(mux)
	for _, p := range registry.GetPanels() {
		p.RegisterRoutes()
	}
	// Pages outside every panel (RegisterStandalonePages) add their own
	// middleware, so they register through an IMux. Initialize passes one.
	if len(registry.GetStandalonePages()) == 0 {
		return
	}
	pageMux, ok := mux.(wrapper.IMux)
	if !ok {
		logger.Assert("InitRoutes: standalone pages need a wrapper.IMux; pass wrapper.NewGeneralMux(mux)")
		return
	}
	// They render documents of their own, as a panel's StandalonePages do.
	standalone := pageMux.WithMiddleware(page.MarkStandalone, notification.InResponse)
	for _, p := range registry.GetStandalonePages() {
		// The routes of the pages beneath it start with its own.
		if panelPage, ok := p.(pages.IPanelPage); ok {
			panelPage.CompileRoute("")
		}
		p.RegisterRoutes(standalone)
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
func newServer(handler http.Handler, app *IridiumApp) *http.Server {
	server := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       app.Config.GetReadTimeout(),
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 16, // 64 KiB
	}
	// An open SSE stream never finishes by itself, so Shutdown would wait out
	// the whole drain for any open tab; closing the app's broker ends the
	// streams. The hook runs on a goroutine Shutdown doesn't wait for.
	server.RegisterOnShutdown(app.broker.Close)
	return server
}

// Serve listens on the configured host and port and blocks until the server
// stops. It returns nil after a graceful shutdown on SIGINT/SIGTERM, and an
// error when the server cannot start (invalid port, the port is in use, the
// address can't be bound) or stops unexpectedly. Only in development does a
// port in use move it to the next free one (see listen). Serve never exits
// the process; the caller decides what a failure means, e.g.
// log.Fatal(app.Serve(mux)).
func Serve(mux *http.ServeMux, app *IridiumApp) error {
	startPort, err := strconv.Atoi(app.Config.AppPort)
	if err != nil {
		logger.Error("invalid port: %s", app.Config.AppPort)
		return fmt.Errorf("iridium: invalid port %q: %w", app.Config.AppPort, err)
	}
	// Graceful shutdown: on SIGINT/SIGTERM, stop accepting new connections
	// and give in-flight requests up to 30s to complete. The handler is in
	// place before the port opens: a signal sent as soon as the server
	// answers would otherwise take the default action and kill the process.
	shutdownCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	ln, err := listen(app.Config.AppHost, startPort, app.Config.IsDevelopment())
	if err != nil {
		logger.Error("%v", err)
		return err
	}
	// The port bound, which differs from AppPort after a development
	// fallback or for port 0 (any free port).
	port := startPort
	if addr, ok := ln.Addr().(*net.TCPAddr); ok {
		port = addr.Port
	}
	frontEndURL := frontendURL(app.Config.AppHost, strconv.Itoa(port)) + startPath(app)

	if app.Config.ShowStartupBanner {
		if port != startPort && startPort != 0 {
			printStartupBanner(frontEndURL, fmt.Sprintf(" due to port %d not being available", startPort))
		} else {
			printStartupBanner(frontEndURL, "")
		}
	} else if app.Config.EnableInternalLogging {
		logger.Info("Front-end: %s", hyperlink(frontEndURL, frontEndURL))
	}

	return ServeListener(shutdownCtx, mux, app, ln)
}

// ServeListener serves handler on ln, a listener the caller has already bound,
// and blocks until ctx is done or the server stops. It is Serve for a program
// that owns the process: it installs no signal handler and prints no banner,
// and a cancelled ctx is the only way to stop it. Binding first lets the
// caller know the address before anything is served (a desktop window opening
// on a loopback port, a socket handed over by systemd, a test on port 0).
//
// handler is the app's initialized mux, or a handler wrapping it (a desktop
// shell's access check, say); app.Initialize(mux) must have run, which the
// ServeListener method does for you.
//
// When ln is a TCP listener, AppPort is set to its port. When ctx is done, new
// connections are refused and in-flight requests get up to 30 seconds to
// finish; open SSE streams are closed so they don't hold the drain. It returns
// nil after that shutdown, and an error when the server stops for any other
// reason. ln is closed when ServeListener returns.
func ServeListener(ctx context.Context, handler http.Handler, app *IridiumApp, ln net.Listener) error {
	if addr, ok := ln.Addr().(*net.TCPAddr); ok {
		app.Config.AppPort = strconv.Itoa(addr.Port)
	}
	// Every request carries the app, the app's own routes on the mux included.
	server := newServer(app.Middleware(handler), app)

	serveErr := make(chan error, 1)
	go func() { serveErr <- server.Serve(ln) }()

	select {
	case err := <-serveErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("error starting server: %s", err)
			return fmt.Errorf("iridium: server stopped: %w", err)
		}
		return nil
	case <-ctx.Done():
		logger.Info("shutdown requested; draining connections")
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

// startPath is the path the startup link opens: the first panel's (such as
// "/admin"), since the site root usually serves nothing, or "" for an app
// without panels.
func startPath(app *IridiumApp) string {
	if len(app.Panels) == 0 {
		return ""
	}
	return app.Panels[0].GetPath()
}

func printStartupBanner(frontEndURL string, additionalMsg string) {
	fmt.Println(startupBanner(frontEndURL, additionalMsg, version.String()))
}

// startupBanner is the banner printed when the server starts, with the
// Iridium release right-aligned under the logo.
func startupBanner(frontEndURL string, additionalMsg string, release string) string {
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
` + Reset + Gray + fmt.Sprintf("%42s", release) + Reset + `
` + Blue + `Front-end: ` + hyperlink(frontEndURL, frontEndURL) + additionalMsg + Reset

	return banner
}
func hyperlink(url, text string) string {
	return fmt.Sprintf("\033]8;;%s\033\\%s\033]8;;\033\\", url, text)
}
