package config_test

import (
	"bytes"
	"encoding/base64"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/logger"
)

func configForEnv(t *testing.T, appEnv string) *config.IridiumConfig {
	t.Helper()
	previous := config.Config
	t.Cleanup(func() { config.Config = previous })
	cfg := config.NewIridiumConfig()
	cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 64))
	cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x22}, 32))
	cfg.AppEnv, _ = config.ParseEnv(appEnv)
	config.SetIridiumConfig(cfg)
	return cfg
}

// An app deployed without AppEnv, or with a value that isn't a development
// one, used to run as development: session cookies without Secure on a public
// host, internal asserts that panic the request, and uploads under
// ./test_files. Only an explicit development value relaxes those now.
func TestAppEnvGetsProductionSettingsUnlessItIsADevelopmentValue(t *testing.T) {
	public := httptest.NewRequest("GET", "http://admin.example.com/admin", nil)

	for _, appEnv := range []string{"", "production", "prod", "staging", "prod-eu", "live", "developer"} {
		t.Run("production/"+appEnv, func(t *testing.T) {
			cfg := configForEnv(t, appEnv)
			if !cfg.IsProduction() {
				t.Error("IsProduction() = false")
			}
			if !cfg.GetCookieSecure() || !cfg.GetCookieSecureForRequest(public) || !cfg.CookieOptions(public, 60).Secure {
				t.Error("cookies on a public host are not Secure")
			}
			if cfg.EnableInternalAsserts {
				t.Error("internal asserts are on")
			}
			func() {
				defer func() {
					if recovered := recover(); recovered != nil {
						t.Errorf("an internal assert panicked: %v", recovered)
					}
				}()
				logger.Assert("an assert in production is logged")
			}()
			for _, path := range []string{cfg.RootFileStoragePath, cfg.RootFileTempStoragePath} {
				if strings.Contains(path, "test_files") {
					t.Errorf("default upload path %q", path)
				}
			}
		})
	}

	for _, appEnv := range []string{"development", "dev", "local", "test", "DEV", " Development "} {
		t.Run("development/"+appEnv, func(t *testing.T) {
			cfg := configForEnv(t, appEnv)
			if cfg.IsProduction() {
				t.Error("IsProduction() = true")
			}
			if cfg.GetCookieSecureForRequest(public) {
				t.Error("development cookies on plain HTTP are Secure")
			}
			if !cfg.EnableInternalAsserts {
				t.Error("internal asserts are off in development")
			}
		})
	}
}
