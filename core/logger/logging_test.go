package logger

import (
	"testing"

	"github.com/goiridium/iridium/config"
)

type countingLogger struct {
	infoCalls int
}

func (l *countingLogger) Debug(string, ...any) {}
func (l *countingLogger) Info(string, ...any)  { l.infoCalls++ }
func (l *countingLogger) Warn(string, ...any)  {}
func (l *countingLogger) Error(string, ...any) {}

func TestInternalLoggingCanBeDisabled(t *testing.T) {
	originalLogger := Log
	originalEnabled := Enabled()
	originalLevel := getLevel()
	t.Cleanup(func() {
		SetLogger(originalLogger)
		SetEnabled(originalEnabled)
		SetLevel(originalLevel)
	})

	// An installed logger gets the levels SetLevel allows (the package starts
	// at error only, until the app sets InternalLogLevel).
	SetLevel(config.LogLevelInfo)
	recorded := &countingLogger{}
	SetLogger(recorded)
	SetEnabled(false)
	Info("hidden")
	if recorded.infoCalls != 0 {
		t.Fatal("expected disabled internal logging to suppress log output")
	}

	SetEnabled(true)
	Info("visible")
	if recorded.infoCalls != 1 {
		t.Fatalf("expected enabled internal logging to emit once, got %d", recorded.infoCalls)
	}
}
