package iridium

import (
	"net/http"

	"github.com/gorilla/sessions"
	"github.com/iridiumgo/iridium/_app/models"
	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/i18n"
)

var App *IridiumApp

type IridiumApp struct {
	Panels        []*panel.Panel
	ExternalPages []page.IPage
	Config        *config.IridiumConfig
	UserType      auth.IUser
	initialized   bool
}

func NewIridiumApp() *IridiumApp {
	InitDefaultBootstraps()
	App = &IridiumApp{
		Panels:        make([]*panel.Panel, 0),
		ExternalPages: make([]page.IPage, 0),
		Config:        config.NewIridiumConfig(),
	}
	return App
}

func (app *IridiumApp) RegisterPanels(panels ...*panel.Panel) *IridiumApp {
	app.Panels = append(app.Panels, panels...)
	return app
}

func (app *IridiumApp) RegisterExternalPages(pages ...page.IPage) *IridiumApp {
	app.ExternalPages = append(app.ExternalPages, pages...)
	return app
}

func (app *IridiumApp) RegisterConfig(cfg *config.IridiumConfig) *IridiumApp {
	app.Config = cfg
	return app
}

func (app *IridiumApp) RegisterAuthUserType(t auth.IUser) *IridiumApp {
	app.UserType = t
	return app
}

func (app *IridiumApp) Initialize(mux *http.ServeMux) *IridiumApp {
	config.Config = app.Config
	auth.Store = sessions.NewCookieStore([]byte(app.Config.AppKey))
	i18n.SetLocale(app.Config.AppLocale)
	InitRoutes(mux, app)
	app.initialized = true

	if app.UserType != nil {
		auth.SetUserResolver[*models.User]()

	}
	return app
}

func (app *IridiumApp) Serve(mux *http.ServeMux) {
	if app.initialized == false {
		app.Initialize(mux)
	}
	Serve(mux, app)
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
