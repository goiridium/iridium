package iridium

import (
	"context"
	"net"
	"net/http"
	"strings"

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/network/wrapper"
	"github.com/gorilla/sessions"
)

var App *IridiumApp

type IridiumApp struct {
	Panels                 []*panel.Panel
	ExternalPages          []page.IPage
	Config                 *config.IridiumConfig
	persistedNotifications notification.PersistedCentre
	initialized            bool
	routeObserver          func(string)
}

func NewIridiumApp(cfgs ...*config.IridiumConfig) *IridiumApp {
	var cfg *config.IridiumConfig
	if len(cfgs) > 0 {
		cfg = cfgs[0]
	} else {
		cfg = config.NewIridiumConfig()
	}
	App = &IridiumApp{
		Panels:        make([]*panel.Panel, 0),
		ExternalPages: make([]page.IPage, 0),
	}
	form.SetDefaultFormSuccessNotification(nil)
	notification.SetPersistedCentre(nil)
	App.setConfig(cfg)
	logger.SetEnabled(cfg.EnableInternalLogging)
	level, known := logger.ParseLevel(cfg.InternalLogLevel)
	logger.SetLevel(level)
	if !known && cfg.InternalLogLevel != "" {
		logger.Warn("InternalLogLevel %q is not debug, info, warn or error: logging every level", cfg.InternalLogLevel)
	}
	logEnvironment(cfg)
	logNotificationPosition(cfg)

	return App
}

// logNotificationPosition warns at startup about a NotificationPosition that
// isn't one, which leaves toasts at the default.
func logNotificationPosition(cfg *config.IridiumConfig) {
	if cfg.NotificationPosition == "" || cfg.NotificationPosition.IsValid() {
		return
	}
	logger.Warn("NotificationPosition %q is not a notification position (top-left, top-right, bottom-left, bottom-right, top or bottom), so toasts appear at %s.", cfg.NotificationPosition, cfg.GetNotificationPosition())
}

// logEnvironment says at startup when the app runs with development settings,
// which a deployment must not, and which settings an AppEnv that is neither
// development nor production gets.
func logEnvironment(cfg *config.IridiumConfig) {
	if cfg.IsDevelopment() {
		asserts := ""
		if cfg.EnableInternalAsserts {
			asserts = " internal asserts panic,"
		}
		logger.Warn("Iridium is running with development settings (AppEnv %q): session cookies are not Secure over plain HTTP,%s and assets are not cached. Leave AppEnv unset or set it to \"production\" for a deployment.", cfg.AppEnv, asserts)
		return
	}
	if cfg.AppEnv != "" && !strings.EqualFold(cfg.AppEnv, "production") && !strings.EqualFold(cfg.AppEnv, "prod") {
		logger.Info("AppEnv %q is not a development value (development, dev, local, test), so Iridium runs with production settings.", cfg.AppEnv)
	}
}

// PersistedNotifications enables the authenticated notification inbox using
// the typed store wrapped by centre. All registered panels share the service.
func (app *IridiumApp) PersistedNotifications(centre notification.PersistedCentre) *IridiumApp {
	app.persistedNotifications = centre
	notification.SetPersistedCentre(centre)
	for _, p := range app.Panels {
		p.PersistedNotifications(centre)
	}
	return app
}

// DefaultFormSuccessNotification sets the notification sent after successful
// form actions that do not override or disable it on the form.
func (app *IridiumApp) DefaultFormSuccessNotification(value *notification.Notification) *IridiumApp {
	form.SetDefaultFormSuccessNotification(value)
	return app
}

func (app *IridiumApp) RegisterPanels(panels ...*panel.Panel) *IridiumApp {
	if app.persistedNotifications != nil {
		for _, p := range panels {
			p.PersistedNotifications(app.persistedNotifications)
		}
	}
	// Without an observer there is nothing to pass on, and a panel whose
	// routes are already registered is fine to list.
	if app.routeObserver != nil {
		for _, p := range panels {
			p.ObserveRoutes(app.routeObserver)
		}
	}
	app.Panels = append(app.Panels, panels...)
	return app
}

func (app *IridiumApp) RegisterExternalPages(pages ...page.IPage) *IridiumApp {
	app.ExternalPages = append(app.ExternalPages, pages...)
	return app
}

func (app *IridiumApp) Initialize(mux *http.ServeMux) *IridiumApp {
	config.Config = app.Config

	appKey, encryptKey := app.Config.GetBase64Keys()
	auth.Store = sessions.NewCookieStore(appKey, encryptKey)
	i18n.SetDefaultLocale(app.Config.AppLocale)
	InitRoutes(wrapper.NewGeneralMux(mux).ObserveRoutes("", app.routeObserver), app)
	app.initialized = true
	return app
}

// Serve initializes the app if needed and blocks serving mux. See the
// package-level Serve for its return value.
func (app *IridiumApp) Serve(mux *http.ServeMux) error {
	if app.initialized == false {
		app.Initialize(mux)
	}
	return Serve(mux, app)
}

// Initialized reports whether Initialize has run, so code that wraps the mux
// in a handler of its own can initialize the app exactly once.
func (app *IridiumApp) Initialized() bool {
	return app.initialized
}

// ServeListener initializes the app if needed and serves mux on ln until ctx
// is done. See the package-level ServeListener.
func (app *IridiumApp) ServeListener(ctx context.Context, mux *http.ServeMux, ln net.Listener) error {
	if app.initialized == false {
		app.Initialize(mux)
	}
	return ServeListener(ctx, mux, app, ln)
}

func (app *IridiumApp) setConfig(cfg *config.IridiumConfig) *IridiumApp {
	config.SetIridiumConfig(cfg)
	app.Config = cfg
	return app
}

// Getters

func (app *IridiumApp) GetPanels() []*panel.Panel {
	return app.Panels
}

func (app *IridiumApp) GetPanel(id string) (*panel.Panel, bool) {
	for _, p := range app.Panels {
		if id == p.GetID() {
			return p, true
		}
	}
	return nil, false
}

func (app *IridiumApp) GetExternalPages() []page.IPage {
	return app.ExternalPages
}

func (app *IridiumApp) GetConfig() *config.IridiumConfig {
	return app.Config
}

func init() {
	InitDefaultBootstraps()
}

// ObserveRoutes captures general, asset and nested panel patterns during initialization.
func (app *IridiumApp) ObserveRoutes(observer func(string)) *IridiumApp {
	if app.initialized {
		panic("iridium: route observation must be configured before initialization")
	}
	app.routeObserver = observer
	for _, p := range app.Panels {
		p.ObserveRoutes(observer)
	}
	return app
}
