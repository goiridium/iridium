package config

import (
	"bytes"
	"encoding/base64"
	"testing"
)

// Reviewer probe: SetIridiumConfig accepts a signing key far shorter than the
// 32 bytes an HMAC-SHA256 session signature needs.
func TestReviewerAppKeyLengthIsChecked(t *testing.T) {
	for name, key := range map[string][]byte{
		"1 byte":   {0x61},
		"8 bytes":  bytes.Repeat([]byte{0x62}, 8),
		"16 bytes": bytes.Repeat([]byte{0x63}, 16),
	} {
		t.Run(name, func(t *testing.T) {
			cfg := NewIridiumConfig()
			cfg.AppKey = base64.StdEncoding.EncodeToString(key)
			cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x22}, 32))
			var recovered any
			func() {
				defer func() { recovered = recover() }()
				SetIridiumConfig(cfg)
			}()
			t.Logf("AppKey of %s: SetIridiumConfig panicked: %v", name, recovered)
			if recovered == nil {
				t.Errorf("a %s session signing key was accepted", name)
			}
		})
	}
}

// Reviewer probe: a config that never sets AppEnv behaves as development:
// cookies without Secure and asserts that panic.
func TestReviewerDefaultEnvironment(t *testing.T) {
	cfg := NewIridiumConfig()
	cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 64))
	cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x22}, 32))
	SetIridiumConfig(cfg)
	t.Logf("AppEnv=%q production=%v cookieSecure=%v asserts=%v storage=%q", cfg.AppEnv, cfg.IsProduction(), cfg.GetCookieSecure(), cfg.EnableInternalAsserts, cfg.RootFileStoragePath)
}
