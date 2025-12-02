package config

import (
	"net/http"

	"github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/network/middleware"
)

func NewTestPanel(mux *http.ServeMux) *panel.Panel {
	return panel.NewPanel(mux).
		ID("test").
		Path("test").
		Resources().
		Pages().
		RootMiddleware(
			middleware.SetPanel,
		).
		PanelMiddleware(
			middleware.Spa,
			middleware.ErrorPages,
		)
}
