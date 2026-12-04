package wrapper

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/logger"
)

type recordingLogger struct{ lines []string }

func (r *recordingLogger) Debug(msg string, args ...any) {
	r.lines = append(r.lines, fmt.Sprintf(msg, args...))
}
func (r *recordingLogger) Info(msg string, args ...any) {
	r.lines = append(r.lines, fmt.Sprintf(msg, args...))
}
func (r *recordingLogger) Warn(msg string, args ...any) {
	r.lines = append(r.lines, fmt.Sprintf(msg, args...))
}
func (r *recordingLogger) Error(msg string, args ...any) {
	r.lines = append(r.lines, fmt.Sprintf(msg, args...))
}

// Every route Iridium registered was logged at debug, twice through a
// middleware mux, so a new app's first run printed ~80 route lines before its
// address. Registering a route logs nothing.
func TestRegisteringARouteLogsNothing(t *testing.T) {
	previousLog, previousLevel, previousEnabled := logger.Log, logger.GetLevel(), logger.Enabled()
	t.Cleanup(func() {
		logger.SetLogger(previousLog)
		logger.SetLevel(previousLevel)
		logger.SetEnabled(previousEnabled)
	})
	recording := &recordingLogger{}
	logger.SetLogger(recording)
	logger.SetEnabled(true)
	logger.SetLevel(config.LogLevelDebug)

	ok := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})
	mux := NewGeneralMux(http.NewServeMux())
	mux.Handle("/plain", ok)
	withMiddleware := mux.WithMiddleware(func(h http.Handler) http.Handler { return h })
	withMiddleware.Handle("/wrapped", ok)
	withMiddleware.HandleFunc("/wrapped-func", ok)

	if len(recording.lines) != 0 {
		t.Errorf("registering routes logged %q", recording.lines)
	}
}
