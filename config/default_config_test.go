package config

import "testing"

// The configuration in force before the app sets its own had internal asserts
// on, although its unset AppEnv means production, so an assert hit while the
// app was being built (asset.Theme with a name it doesn't know, before
// NewApp) panicked in production.
func TestTheConfigBeforeTheAppsHasAssertsOff(t *testing.T) {
	if cfg := defaultConfig(); cfg.EnableInternalAsserts || !cfg.IsProduction() {
		t.Fatalf("the default config: asserts %v, production %v; want asserts off in production", cfg.EnableInternalAsserts, cfg.IsProduction())
	}
}

// config.New logged at debug, so every app printed Iridium's internal
// diagnostics unless it lowered the level itself.
func TestNewLogsAtInfo(t *testing.T) {
	if level := New().InternalLogLevel; level != LogLevelInfo {
		t.Fatalf("config.New() logs at %s; want info", level)
	}
}
