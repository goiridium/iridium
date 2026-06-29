package config

import (
	"net/http"

	"github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/network/middleware"
	"github.com/iridiumgo/iridium/test/integration/basic_app/config/city"
	"github.com/iridiumgo/iridium/test/integration/basic_app/config/company"
)

func NewTestPanel(mux *http.ServeMux) *panel.Panel {
	return panel.NewPanel(mux).
		ID("test").
		Path("test").
		Resources(city.NewCityResource(), company.NewCompanyResource()).
		PanelPages().
		PanelMiddleware(
			middleware.Compression,
			middleware.Spa,
			middleware.ErrorPages,
		)
}
