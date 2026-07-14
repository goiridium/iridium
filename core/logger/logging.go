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

func Debug(msg string, args ...any) {
	if Enabled() {
		Log.Debug(msg, args...)
	}
}
func Info(msg string, args ...any) {
	if Enabled() {
		Log.Info(msg, args...)
	}
}
func Warn(msg string, args ...any) {
	if Enabled() {
		Log.Warn(msg, args...)
	}
}
func Error(msg string, args ...any) {
	if Enabled() {
		Log.Error(msg, args...)
	}
}
func Assert(msg string, args ...any) {
	if config.Config.EnableInternalAsserts {
		panic(fmt.Sprintf("[ASSERT FAILED] "+msg, args...))
	} else {
		Error("[ASSERT FAILURE RECOVERED] "+msg, args...)
	}
}

func init() {
	globalLevel.Store(3)
	enabled.Store(true)
}
