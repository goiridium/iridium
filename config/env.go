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
)

// ParseEnv reads an environment name, as an app reads APP_ENV, in any case:
// "development", "dev" and "local" give EnvDevelopment, "test" gives EnvTest,
// and "production", "prod" or nothing give EnvProduction. ok is false for any
// other name, which gives EnvProduction too.
func ParseEnv(name string) (env Env, ok bool) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "development", "dev", "local":
		return EnvDevelopment, true
	case "test":
		return EnvTest, true
	case "production", "prod", "":
		return EnvProduction, true
	}
	return EnvProduction, false
}

// String returns the environment's name: "production", "development" or
// "test".
func (e Env) String() string {
	switch e {
	case EnvDevelopment:
		return "development"
	case EnvTest:
		return "test"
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
