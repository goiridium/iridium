package config_test

import (
	"testing"

	"github.com/goiridium/iridium/config"
)

// Level names were read only in exact lower case, so InternalLogLevel
// "warning" (or "WARN") logged everything.
func TestLogLevelNamesAreReadLeniently(t *testing.T) {
	for name, want := range map[string]config.LogLevel{"warning": config.LogLevelWarn, "WARN": config.LogLevelWarn, " Info ": config.LogLevelInfo, "error": config.LogLevelError, "debug": config.LogLevelDebug} {
		if got, ok := config.ParseLogLevel(name); got != want || !ok {
			t.Errorf("ParseLogLevel(%q) = %v, %v; want %v, true", name, got, ok, want)
		}
	}
	if _, ok := config.ParseLogLevel("verbose"); ok {
		t.Error("ParseLogLevel accepted an unknown name")
	}
}

// AppEnv was a string, so a mistyped value such as "developement" compiled
// and ran with production settings. It is an Env; ParseEnv reads the names an
// app's APP_ENV holds.
func TestParseEnvReadsTheEnvironmentNames(t *testing.T) {
	for name, want := range map[string]config.Env{
		"development": config.EnvDevelopment, " Dev ": config.EnvDevelopment, "LOCAL": config.EnvDevelopment,
		"test": config.EnvTest, "production": config.EnvProduction, "prod": config.EnvProduction, "": config.EnvProduction,
	} {
		if got, ok := config.ParseEnv(name); got != want || !ok {
			t.Errorf("ParseEnv(%q) = %v, %v; want %v, true", name, got, ok, want)
		}
	}
	if got, ok := config.ParseEnv("staging"); got != config.EnvProduction || ok {
		t.Errorf("ParseEnv(\"staging\") = %v, %v; want production, false", got, ok)
	}
	if !(&config.IridiumConfig{AppEnv: config.EnvTest}).IsDevelopment() || (&config.IridiumConfig{}).IsDevelopment() {
		t.Error("EnvTest should relax the defaults and an unset AppEnv should not")
	}
}

// IsDevelopment was "not EnvProduction", so an Env that is none of the three
// (a miscalculated or converted value) relaxed the safety defaults.
func TestAnUnknownEnvKeepsTheSafetyDefaults(t *testing.T) {
	cfg := &config.IridiumConfig{AppEnv: config.Env(7)}
	if cfg.IsDevelopment() || !cfg.IsProduction() {
		t.Error("an AppEnv that is no named environment should run with production settings")
	}
}
