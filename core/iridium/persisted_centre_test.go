package iridium

import (
	"bytes"
	"encoding/base64"
	"testing"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/notification"
)

// stubCentre is a persisted centre that is never called.
type stubCentre struct{ notification.PersistedCentre }

// NewApp cleared the persisted centre unconditionally, so one the program set
// with notification.SetPersistedCentre before NewApp was lost and Persist
// failed. Only a centre an earlier app installed is cleared.
func TestNewAppKeepsAPersistedCentreSetBeforeIt(t *testing.T) {
	previousConfig, previousApp := config.Config, App
	t.Cleanup(func() {
		config.Config, App = previousConfig, previousApp
		notification.SetPersistedCentre(nil)
	})

	App = nil
	own := &stubCentre{}
	notification.SetPersistedCentre(own)
	NewApp(keyedConfig())
	if notification.GetPersistedCentre() != own {
		t.Fatal("NewApp cleared a persisted centre set before it")
	}

	installed := &stubCentre{}
	NewApp(keyedConfig()).PersistedNotifications(installed)
	NewApp(keyedConfig())
	if got := notification.GetPersistedCentre(); got != nil {
		t.Fatalf("a new app kept the previous app's centre %v", got)
	}
}

func keyedConfig() *config.IridiumConfig {
	cfg := config.New()
	cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 64))
	cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x22}, 32))
	return cfg
}
