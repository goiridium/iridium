// Package apptest gives Iridium's own tests the config that code outside
// every app reads (config.From of a context that carries no app): a component
// rendered on its own, a handler called without the app's routes. Apps can't
// import it; their code reaches the app's config through the request's
// context, or the app's Context.
package apptest

import (
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/internal/fallback"
)

// SetConfig makes cfg the config of contexts that carry no app; nil goes back
// to the defaults.
func SetConfig(cfg *config.IridiumConfig) {
	if cfg == nil {
		fallback.SetConfig(nil)
		return
	}
	fallback.SetConfig(cfg)
}

// Config returns the config SetConfig installed. Without one it installs one
// with the defaults' settings (production, asserts off), so a test that
// changes it never changes the defaults themselves.
func Config() *config.IridiumConfig {
	return fallback.ConfigOr(func() any {
		cfg := config.New()
		cfg.EnableInternalAsserts = false
		return cfg
	}).(*config.IridiumConfig)
}
