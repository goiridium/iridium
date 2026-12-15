// Package apptest gives Iridium's own tests the config that code outside
// every app reads (config.From of a context that carries no app): a component
// rendered on its own, a handler called without the app's routes. Apps can't
// import it; their code reaches the app's config through the request's
// context, or the app's Context.
package apptest

import (
	"bytes"
	"encoding/base64"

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

// Keyed gives cfg test keys (an AppKey and an AppEncryptionKey) where it has
// none, so its cookie store can sign and encrypt cookies, and returns it.
func Keyed(cfg *config.IridiumConfig) *config.IridiumConfig {
	if cfg.AppKey == "" {
		cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x33}, 32))
	}
	if cfg.AppEncryptionKey == "" {
		cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x44}, 32))
	}
	return cfg
}
