package config

import "strings"

// Env is the environment an app runs in. The zero value is EnvProduction, so
// an app that never sets AppEnv runs with production settings.
type Env int

const (
	// EnvProduction keeps every safety default. It is the zero value.
	EnvProduction Env = iota
	// EnvDevelopment relaxes the safety defaults for local work (see AppEnv).
	EnvDevelopment
	// EnvTest relaxes them as EnvDevelopment does, for an app's tests.
	EnvTest
	// EnvStaging keeps every safety default, as EnvProduction does, for a
	// deployment that rehearses production: the app (an ErrorReporter, a
	// banner) can tell the two apart.
	EnvStaging
)

// ParseEnv reads an environment name, as an app reads APP_ENV, in any case,
// with the names other frameworks give them (Laravel's local and testing):
// "development", "dev" and "local" give EnvDevelopment, "test" and "testing"
// EnvTest, "staging" and "stage" EnvStaging, and "production", "prod" or
// nothing EnvProduction. ok is false for any other name, which gives
// EnvProduction too.
func ParseEnv(name string) (env Env, ok bool) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "development", "dev", "local":
		return EnvDevelopment, true
	case "test", "testing":
		return EnvTest, true
	case "staging", "stage":
		return EnvStaging, true
	case "production", "prod", "":
		return EnvProduction, true
	}
	return EnvProduction, false
}

// String returns the environment's name: "production", "development",
// "test" or "staging".
func (e Env) String() string {
	switch e {
	case EnvDevelopment:
		return "development"
	case EnvTest:
		return "test"
	case EnvStaging:
		return "staging"
	}
	return "production"
}

// LogLevel is the least severe level Iridium's internal logger logs. The zero
// value is LogLevelDebug: every level.
type LogLevel int32

const (
	LogLevelDebug LogLevel = iota
	LogLevelInfo
	LogLevelWarn
	LogLevelError
)

// ParseLogLevel reads a level name in any case: "debug", "info", "warn" (or
// "warning") or "error". ok is false for any other name, which gives
// LogLevelDebug.
func ParseLogLevel(name string) (level LogLevel, ok bool) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "debug":
		return LogLevelDebug, true
	case "info":
		return LogLevelInfo, true
	case "warn", "warning":
		return LogLevelWarn, true
	case "error":
		return LogLevelError, true
	}
	return LogLevelDebug, false
}

// String returns the level's name: "debug", "info", "warn" or "error".
func (l LogLevel) String() string {
	switch l {
	case LogLevelInfo:
		return "info"
	case LogLevelWarn:
		return "warn"
	case LogLevelError:
		return "error"
	}
	return "debug"
}
