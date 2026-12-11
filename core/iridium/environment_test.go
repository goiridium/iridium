package iridium

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/logger"
)

type recordingLogger struct {
	mu       sync.Mutex
	warnings []string
}

func (l *recordingLogger) Debug(string, ...any) {}
func (l *recordingLogger) Info(string, ...any)  {}
func (l *recordingLogger) Error(string, ...any) {}
func (l *recordingLogger) Warn(msg string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.warnings = append(l.warnings, fmt.Sprintf(msg, args...))
}

// Development settings (cookies without Secure, asserts that panic) are the
// ones a deployment must not run with, so starting with them says so.
func TestStartupWarnsAboutDevelopmentSettings(t *testing.T) {
	previousConfig, previousApp := config.Config, App
	t.Cleanup(func() {
		config.Config, App = previousConfig, previousApp
		logger.SetLogger(&logger.StdLogger{})
		logger.SetEnabled(true)
	})

	for appEnv, wantWarning := range map[string]bool{"development": true, "test": true, "": false, "production": false, "staging": false} {
		t.Run(appEnv, func(t *testing.T) {
			recorder := &recordingLogger{}
			logger.SetLogger(recorder)
			cfg := config.New()
			cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 64))
			cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x22}, 32))
			cfg.AppEnv, _ = config.ParseEnv(appEnv)
			NewApp(cfg)

			warned := false
			for _, warning := range recorder.warnings {
				if strings.Contains(warning, "development settings") {
					warned = true
				}
			}
			if warned != wantWarning {
				t.Fatalf("AppEnv %q: development warning logged = %v, want %v (warnings: %q)", appEnv, warned, wantWarning, recorder.warnings)
			}
		})
	}
}

// Assert read config.Config, so it followed whichever config a package set
// last, and panicked on a nil one. It is the logger's switch, which NewApp
// sets from the app's config: on in development, off in production.
func TestNewAppSetsTheAssertsSwitch(t *testing.T) {
	previousConfig, previousApp, previousAsserts := config.Config, App, logger.Asserts()
	t.Cleanup(func() {
		config.Config, App = previousConfig, previousApp
		logger.SetAsserts(previousAsserts)
	})
	for appEnv, want := range map[string]bool{"development": true, "production": false} {
		cfg := config.New()
		cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 64))
		cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x22}, 32))
		cfg.AppEnv, _ = config.ParseEnv(appEnv)
		NewApp(cfg)
		if logger.Asserts() != want {
			t.Errorf("after NewApp in %s, asserts %v, want %v", appEnv, logger.Asserts(), want)
		}
	}
	config.Config = nil
	logger.SetAsserts(false)
	logger.Assert("an assert with no config")
}
