package registry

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

// Each resolver and context factory Iridium registered was logged at debug, so
// a new app's first run opened with dozens of lines naming internal types.
// Registering one logs nothing.
func TestRegisteringAResolverOrFactoryLogsNothing(t *testing.T) {
	beforeEach()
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

	RegisterContextResolver[*ResolvableType, *ConcreteType, *MockCtx]("quiet", func(ctx *MockCtx, i *ResolvableType) (*ConcreteType, error) {
		return &ConcreteType{}, nil
	})
	RegisterContextFactory[*ResolvableType, *MockCtx]("quiet", func(w http.ResponseWriter, r *http.Request, v *ResolvableType) (*MockCtx, error) {
		return &MockCtx{}, nil
	})

	if len(recording.lines) != 0 {
		t.Errorf("registering a resolver and a factory logged %q", recording.lines)
	}
}
