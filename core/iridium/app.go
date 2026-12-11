package iridium

import (
	"context"
	"net"
	"net/http"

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
	StandalonePages        []page.IPage
	Config                 *config.IridiumConfig
	persistedNotifications notification.PersistedCentre
	initialized            bool
	routeObserver          func(string)
}

func NewApp(cfgs ...*config.IridiumConfig) *IridiumApp {
	var cfg *config.IridiumConfig
	if len(cfgs) > 0 {
		cfg = cfgs[0]
	} else {
		cfg = config.New()
	}
	// A centre the previous app installed must not leak into this one, but
	// one the program set itself with notification.SetPersistedCentre, before
	// NewApp, stays.
	if App != nil && App.persistedNotifications != nil {
		notification.SetPersistedCentre(nil)
	}
	App = &IridiumApp{
		Panels:          make([]*panel.Panel, 0),
		StandalonePages: make([]page.IPage, 0),
	}
	form.SetDefaultFormSuccessNotification(nil)
	App.setConfig(cfg)
	logger.SetEnabled(cfg.EnableInternalLogging)
	logger.SetLevel(cfg.InternalLogLevel)
	logger.SetAsserts(cfg.EnableInternalAsserts)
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
// which a deployment must not.
func logEnvironment(cfg *config.IridiumConfig) {
	if !cfg.IsDevelopment() {
		return
	}
	asserts := ""
	if cfg.EnableInternalAsserts {
		asserts = " internal asserts panic,"
	}
	logger.Warn("Iridium is running with development settings (AppEnv %s): session cookies are not Secure over plain HTTP,%s and registered assets are not cached. Leave AppEnv unset (EnvProduction) for a deployment.", cfg.AppEnv, asserts)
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

// RegisterStandalonePages serves pages outside every panel, without a panel's
// chrome (a sign-up or feedback page). A panel's StandalonePages does the same
// under the panel's path.
func (app *IridiumApp) RegisterStandalonePages(pages ...page.IPage) *IridiumApp {
	app.StandalonePages = append(app.StandalonePages, pages...)
	return app
}

func (app *IridiumApp) Initialize(mux *http.ServeMux) *IridiumApp {
	config.Config = app.Config

	appKey, encryptKey := app.Config.GetBase64Keys()
	auth.Store = sessions.NewCookieStore(appKey, encryptKey)
	i18n.SetDefaultLocale(app.Config.AppLocale)
	i18n.SetTranslateText(app.Config.TranslateText)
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
	config.Set(cfg)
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

func (app *IridiumApp) GetStandalonePages() []page.IPage {
	return app.StandalonePages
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
