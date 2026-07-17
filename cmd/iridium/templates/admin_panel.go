package templates

const AdminPanelTemplate = `
package panels

import (
	"net/http"

	"github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/network/middleware"
)

func NewAdminPanel(mux *http.ServeMux) *panel.Panel {
	return panel.NewPanel(mux).
		ID("admin").
		Path("admin").
		PanelItems().
		Pages().
		Middleware(
			middleware.SetPanel,
			middleware.Compression,
			middleware.Spa,
			middleware.ErrorPages,
		).
		ThemePath("./static/theme.css").
		AuthMiddleware()
}

`
