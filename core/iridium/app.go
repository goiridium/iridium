package iridium

import (
	"net/http"

	"github.com/gorilla/sessions"
	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/notification"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/i18n"
)

var App *IridiumApp

type IridiumApp struct {
	Panels        []*panel.Panel
	ExternalPages []page.IPage
	Config        *config.IridiumConfig
	initialized   bool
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
	App.setConfig(cfg)
	logger.SetEnabled(cfg.EnableInternalLogging)
	logger.SetLevel(logger.LevelFromString(cfg.InternalLogLevel))

	return App
}

// DefaultFormSuccessNotification sets the notification sent after successful
// form actions that do not override or disable it on the form.
func (app *IridiumApp) DefaultFormSuccessNotification(value *notification.Notification) *IridiumApp {
	form.SetDefaultFormSuccessNotification(value)
	return app
}

func (app *IridiumApp) RegisterPanels(panels ...*panel.Panel) *IridiumApp {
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
	i18n.SetLocale(app.Config.AppLocale)
	InitRoutes(mux, app)
	app.initialized = true
	return app
}

func (app *IridiumApp) Serve(mux *http.ServeMux) {
	if app.initialized == false {
		app.Initialize(mux)
	}
	Serve(mux, app)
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
