package config

import (
	"net/http"

	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/network/middleware"
	"github.com/goiridium/iridium/test/integration/basic_app/config/city"
	"github.com/goiridium/iridium/test/integration/basic_app/config/company"
)

func NewTestPanel(mux *http.ServeMux) *panel.Panel {
	return panel.NewPanel(mux).
		ID("test").
		Path("test").
		PanelItems(city.NewCityResource(), company.NewCompanyResource()).
		// What `iridium init` mounts on a new panel: Iridium mounts nothing
		// on its own.
		Middleware(
			middleware.RecoveryMiddleware,
			middleware.SecurityHeaders,
			middleware.CSRFMiddleware,
		).
		PanelMiddleware(
			middleware.Compression,
			middleware.Spa,
			middleware.ErrorPages,
		)
}
