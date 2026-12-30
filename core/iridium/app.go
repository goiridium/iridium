package iridium

import (
	"context"
	"fmt"
	"net"
	"net/http"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/callbackerr"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/core/report"
	"github.com/goiridium/iridium/network/sse"
	"github.com/goiridium/iridium/network/wrapper"
)

type IridiumApp struct {
	Panels                 []*panel.Panel
	StandalonePages        []page.IPage
	Config                 *config.IridiumConfig
	persistedNotifications notification.PersistedCentre
	formSuccess            *notification.Notification
	broker                 *sse.Broker
	initialized            bool
	routeObserver          func(string)
}

// NewApp returns an app with the config given (config.New() without one),
// and starts its broker. A config that fails Validate (a missing or short
// AppKey, say) is an error, and no app is made. Apps keep
// their state apart, so a process can serve several, except the logger: an
// app's logging settings (EnableInternalLogging, InternalLogLevel,
// InternalAsserts) set the process's.
func NewApp(cfgs ...*config.IridiumConfig) (*IridiumApp, error) {
	var cfg *config.IridiumConfig
	if len(cfgs) > 0 {
		cfg = cfgs[0]
	} else {
		cfg = config.New()
	}
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("iridium: invalid config: %w", err)
	}
	app := &IridiumApp{
		Panels:          make([]*panel.Panel, 0),
		StandalonePages: make([]page.IPage, 0),
		Config:          cfg,
		broker:          sse.NewBroker().Start(),
	}
	logger.SetEnabled(cfg.EnableInternalLogging)
	logger.SetLevel(cfg.InternalLogLevel)
	logger.SetAsserts(cfg.InternalAsserts())
	logEnvironment(cfg)
	logNotificationPosition(cfg)

	return app, nil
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

// Context returns ctx carrying the app, for code outside its requests (a job,
// a goroutine) that sends or persists notifications or renders with the app's
// settings: its config, its broker, its notification centre, its forms'
// default success notification and its panels. The app's requests carry it
// already.
func (app *IridiumApp) Context(ctx context.Context) context.Context {
	ctx = config.NewContext(ctx, app.Config)
	ctx = sse.NewContext(ctx, app.broker)
	ctx = notification.NewCentreContext(ctx, app.persistedNotifications)
	ctx = form.NewSuccessNotificationContext(ctx, app.formSuccess)
	return panel.NewPanelsContext(ctx, app.Panels)
}

// Broker is the app's SSE broker, which its panels share: tell the pages open
// in them about data that changed outside a request (UpdateByFEID,
// RecordChanged). Code in a request takes it from the request's context
// (sse.From).
func (app *IridiumApp) Broker() *sse.Broker {
	return app.broker
}

// Middleware gives the requests next serves the app, as the app's own routes
// have it, and records the errors of the builder callbacks resolved for them,
// so that one failing fails its request (callbackerr). Serve and
// ServeListener give it to every request; a program serving the mux some
// other way wraps a handler of its own that renders Iridium components or
// sends notifications.
func (app *IridiumApp) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r = r.WithContext(callbackerr.Track(app.Context(r.Context())))
		next.ServeHTTP(w, r)
		if err := callbackerr.Unanswered(r.Context()); err != nil {
			report.Errorf(r, "%s %s: a callback failed, but the route answered without checking: %w", r.Method, r.URL.Path, err)
		}
	})
}

// PersistedNotifications enables the authenticated notification inbox using
// the typed store wrapped by centre. All registered panels share the service,
// and Persist finds it through the app's requests and Context.
func (app *IridiumApp) PersistedNotifications(centre notification.PersistedCentre) *IridiumApp {
	app.persistedNotifications = centre
	for _, p := range app.Panels {
		p.PersistedNotifications(centre)
	}
	return app
}

// DefaultFormSuccessNotification sets the notification sent after successful
// form actions that do not override or disable it on the form.
func (app *IridiumApp) DefaultFormSuccessNotification(value *notification.Notification) *IridiumApp {
	app.formSuccess = value
	return app
}

func (app *IridiumApp) RegisterPanels(panels ...*panel.Panel) *IridiumApp {
	for _, p := range panels {
		p.AppContext(app.Context)
	}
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
	general := wrapper.NewGeneralMux(mux).ObserveRoutes("", app.routeObserver).InContext(app.Context(context.Background()))
	InitRoutes(general.WithMiddleware(app.Middleware), app)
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
