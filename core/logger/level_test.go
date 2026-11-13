package logger

import (
	"fmt"
	"testing"

	"github.com/goiridium/iridium/config"
)

type recordingLogger struct{ lines []string }

func (r *recordingLogger) Debug(msg string, args ...any) {
	r.lines = append(r.lines, "debug "+fmt.Sprintf(msg, args...))
}
func (r *recordingLogger) Info(msg string, args ...any) {
	r.lines = append(r.lines, "info "+fmt.Sprintf(msg, args...))
}
func (r *recordingLogger) Warn(msg string, args ...any) {
	r.lines = append(r.lines, "warn "+fmt.Sprintf(msg, args...))
}
func (r *recordingLogger) Error(msg string, args ...any) {
	r.lines = append(r.lines, "error "+fmt.Sprintf(msg, args...))
}

// Level filtering lived inside StdLogger, so a logger installed with
// SetLogger got every level whatever InternalLogLevel said. The package
// functions filter before calling the installed logger.
func TestAnInstalledLoggerGetsOnlyTheConfiguredLevels(t *testing.T) {
	previousLog, previousLevel, previousEnabled := Log, getLevel(), Enabled()
	t.Cleanup(func() { Log = previousLog; SetLevel(previousLevel); SetEnabled(previousEnabled) })
	recording := &recordingLogger{}
	SetLogger(recording)
	SetEnabled(true)
	SetLevel(config.LogLevelWarn)

	Debug("noise")
	Info("started")
	Warn("slow")
	Error("failed")
	if fmt.Sprint(recording.lines) != "[warn slow error failed]" {
		t.Errorf("at warn the logger got %v", recording.lines)
	}
}
