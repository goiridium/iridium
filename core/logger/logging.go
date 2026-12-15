package logger

import (
	"fmt"
	"log"
	"sync/atomic"

	"github.com/goiridium/iridium/config"
)

var globalLevel atomic.Int32 = atomic.Int32{}
var enabled atomic.Bool

// asserts is the app's EnableInternalAsserts: off until an app is built, so
// an assert hit while one is being set up is logged.
var asserts atomic.Bool

// SetLevel sets the least severe level logged (the app's InternalLogLevel).
func SetLevel(l config.LogLevel) { globalLevel.Store(int32(l)) }
func getLevel() config.LogLevel  { return config.LogLevel(globalLevel.Load()) }

// GetLevel returns the level set with SetLevel: messages below it are not
// logged.
func GetLevel() config.LogLevel { return getLevel() }
func SetEnabled(value bool)     { enabled.Store(value) }
func Enabled() bool             { return enabled.Load() }

// SetAsserts sets whether Assert panics (the app's EnableInternalAsserts)
// rather than logging an error. NewApp sets it.
func SetAsserts(on bool) { asserts.Store(on) }

// Asserts reports whether Assert panics.
func Asserts() bool { return asserts.Load() }

// ILogger receives what Iridium logs. Each method gets a printf format and its
// arguments, to be formatted together (fmt.Sprintf(msg, args...)); a message
// logged without arguments arrives as "%s" and the message. An adapter to a
// structured logger must format them rather than read args as attributes.
type ILogger interface {
	Debug(msg string, args ...any)
	Info(msg string, args ...any)
	Warn(msg string, args ...any)
	Error(msg string, args ...any)
}

type StdLogger struct{}

func (l *StdLogger) Debug(msg string, args ...any) {
	if getLevel() > config.LogLevelDebug {
		return
	}
	log.Printf("[DEBUG] "+msg, args...)
}

func (l *StdLogger) Info(msg string, args ...any) {
	if getLevel() > config.LogLevelInfo {
		return
	}
	log.Printf("[INFO] "+msg, args...)
}

func (l *StdLogger) Warn(msg string, args ...any) {
	if getLevel() > config.LogLevelWarn {
		return
	}
	log.Printf("[WARN] "+msg, args...)
}

func (l *StdLogger) Error(msg string, args ...any) {
	if getLevel() > config.LogLevelError {
		return
	}
	log.Printf("[ERROR] "+msg, args...)
}

// global instance
var Log ILogger = &StdLogger{}

// SetLogger installs the logger Iridium logs to. It gets only messages at or
// above the level set with SetLevel (the app's InternalLogLevel): the
// package functions filter before calling it.
func SetLogger(l ILogger) { Log = l }

// logs reports whether a message at level is logged.
func logs(level config.LogLevel) bool {
	return Enabled() && getLevel() <= level
}

// The package functions take a printf format and its arguments. A message
// without arguments is logged as it is, so text built into it (an error, a
// path) can hold a % without being read as a verb.

func Debug(msg string, args ...any) {
	if logs(config.LogLevelDebug) {
		msg, args = literal(msg, args)
		Log.Debug(msg, args...)
	}
}
func Info(msg string, args ...any) {
	if logs(config.LogLevelInfo) {
		msg, args = literal(msg, args)
		Log.Info(msg, args...)
	}
}
func Warn(msg string, args ...any) {
	if logs(config.LogLevelWarn) {
		msg, args = literal(msg, args)
		Log.Warn(msg, args...)
	}
}
func Error(msg string, args ...any) {
	if logs(config.LogLevelError) {
		msg, args = literal(msg, args)
		Log.Error(msg, args...)
	}
}
func Assert(msg string, args ...any) {
	msg, args = literal(msg, args)
	if asserts.Load() {
		panic(fmt.Sprintf("[ASSERT FAILED] "+msg, args...))
	} else {
		Error("[ASSERT FAILURE RECOVERED] "+msg, args...)
	}
}

// literal turns a message without arguments into a format that prints it
// unchanged; a message with arguments is returned as it is.
func literal(msg string, args []any) (string, []any) {
	if len(args) == 0 {
		return "%s", []any{msg}
	}
	return msg, args
}

func init() {
	globalLevel.Store(3)
	enabled.Store(true)
}
