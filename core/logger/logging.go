package logger

import (
	"fmt"
	"log"
	"sync/atomic"

	"github.com/iridiumgo/iridium/config"
)

type Level int32

const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
)

func LevelFromString(s string) Level {
	switch s {
	case "debug":
		return LevelDebug
	case "info":
		return LevelInfo
	case "warn":
		return LevelWarn
	case "error":
		return LevelError
	default:
		return LevelDebug
	}
}

var globalLevel atomic.Int32 = atomic.Int32{}
var enabled atomic.Bool

func SetLevel(l Level)      { globalLevel.Store(int32(l)) }
func getLevel() Level       { return Level(globalLevel.Load()) }
func SetEnabled(value bool) { enabled.Store(value) }
func Enabled() bool         { return enabled.Load() }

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
	if getLevel() > LevelDebug {
		return
	}
	log.Printf("[DEBUG] "+msg, args...)
}

func (l *StdLogger) Info(msg string, args ...any) {
	if getLevel() > LevelInfo {
		return
	}
	log.Printf("[INFO] "+msg, args...)
}

func (l *StdLogger) Warn(msg string, args ...any) {
	if getLevel() > LevelWarn {
		return
	}
	log.Printf("[WARN] "+msg, args...)
}

func (l *StdLogger) Error(msg string, args ...any) {
	if getLevel() > LevelError {
		return
	}
	log.Printf("[ERROR] "+msg, args...)
}

// global instance
var Log ILogger = &StdLogger{}

func SetLogger(l ILogger) { Log = l }

// The package functions take a printf format and its arguments. A message
// without arguments is logged as it is, so text built into it (an error, a
// path) can hold a % without being read as a verb.

func Debug(msg string, args ...any) {
	if Enabled() {
		msg, args = literal(msg, args)
		Log.Debug(msg, args...)
	}
}
func Info(msg string, args ...any) {
	if Enabled() {
		msg, args = literal(msg, args)
		Log.Info(msg, args...)
	}
}
func Warn(msg string, args ...any) {
	if Enabled() {
		msg, args = literal(msg, args)
		Log.Warn(msg, args...)
	}
}
func Error(msg string, args ...any) {
	if Enabled() {
		msg, args = literal(msg, args)
		Log.Error(msg, args...)
	}
}
func Assert(msg string, args ...any) {
	msg, args = literal(msg, args)
	if config.Config.EnableInternalAsserts {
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
