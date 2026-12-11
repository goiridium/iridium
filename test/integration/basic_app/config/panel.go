package config

import (
	"net/http"

	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/network/middleware"
	"github.com/goiridium/iridium/test/integration/basic_app/config/city"
	"github.com/goiridium/iridium/test/integration/basic_app/config/company"
	"gorm.io/gorm"
)

// NewTestPanel is the test panel, its cities kept in db.
func NewTestPanel(mux *http.ServeMux, db *gorm.DB) *panel.Panel {
	return panel.New(mux).
		ID("test").
		Path("test").
		PanelItems(city.NewCityResource(db), company.NewCompanyResource()).
		// What `iridium init` mounts on a new panel: Iridium mounts nothing
		// on its own.
		Middleware(
			middleware.Recovery,
			middleware.SecurityHeaders,
			middleware.CSRF,
		).
		PanelMiddleware(
			middleware.Compression,
			middleware.Spa,
			middleware.ErrorPages,
		)
}
