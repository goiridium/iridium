package iridium

import (
	"strings"
	"testing"

	"github.com/goiridium/iridium/config"
)

// newTestApp is NewApp for a test whose config is valid: a config error
// fails the test.
func newTestApp(t testing.TB, cfg *config.IridiumConfig) *IridiumApp {
	t.Helper()
	app, err := NewApp(cfg)
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}
	return app
}

// NewApp panicked on a config that failed Validate, so a program (or a
// framework building the app for each command) had to recover it. It
// returns the error, and no app.
func TestNewAppReturnsAConfigError(t *testing.T) {
	cfg := config.New()
	cfg.AppKey = ""
	app, err := NewApp(cfg)
	if err == nil || app != nil {
		t.Fatalf("NewApp without keys = (%v, %v), want no app and an error", app, err)
	}
	if !strings.Contains(err.Error(), "app_key") {
		t.Errorf("NewApp's error %q doesn't name the missing key", err)
	}

	app, err = NewApp(keyedConfig())
	if err != nil || app == nil {
		t.Fatalf("NewApp with a valid config = (%v, %v), want an app", app, err)
	}
	app.Broker().Close()
}
