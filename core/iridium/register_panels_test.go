package iridium

import (
	"bytes"
	"encoding/base64"
	"net/http"
	"testing"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/panel"
)

// A panel whose routes are already registered can still be listed on an app
// that observes no routes. Only an app with a route observer refuses it, since
// the panel's routes went in unobserved.
func TestRegisterPanelsTakesARegisteredPanelWithoutAnObserver(t *testing.T) {
	previousConfig, previousApp := config.Config, App
	t.Cleanup(func() { config.Config, App = previousConfig, previousApp })
	newApp := func() *IridiumApp {
		cfg := config.NewIridiumConfig()
		cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 64))
		cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x22}, 32))
		cfg.AppEnv = config.EnvTest
		return NewIridiumApp(cfg)
	}
	registered := func(path string) *panel.Panel {
		p := panel.NewPanel(http.NewServeMux()).Path(path)
		p.RegisterRoutes()
		return p
	}
	panics := func(register func()) (recovered any) {
		defer func() { recovered = recover() }()
		register()
		return nil
	}

	app := newApp()
	if recovered := panics(func() { app.RegisterPanels(registered("admin")) }); recovered != nil {
		t.Fatalf("registering a panel whose routes are registered panicked: %v", recovered)
	}
	if len(app.Panels) != 1 {
		t.Fatalf("the app lists %d panels, want 1", len(app.Panels))
	}

	app = newApp().ObserveRoutes(func(string) {})
	if recovered := panics(func() { app.RegisterPanels(registered("operator")) }); recovered == nil {
		t.Fatal("an app observing routes took a panel whose routes went in unobserved")
	}
}
