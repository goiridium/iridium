package actions

import (
	"fmt"
	"strings"
	"testing"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/logger"
)

type warningRecorder struct{ warnings []string }

func (r *warningRecorder) Debug(string, ...any) {}
func (r *warningRecorder) Info(string, ...any)  {}
func (r *warningRecorder) Warn(msg string, args ...any) {
	r.warnings = append(r.warnings, fmt.Sprintf(msg, args...))
}
func (r *warningRecorder) Error(string, ...any) {}

type menuModelA struct{}
type menuModelB struct{}

// The panel menu's resolver for any was registered again for every model, so
// an app with a user menu and two resources logged "overwriting resolver" at
// every start.
func TestPanelMenuActionsForSeveralModelsRegisterTheSharedResolverOnce(t *testing.T) {
	previousLog, previousLevel, previousEnabled := logger.Log, logger.GetLevel(), logger.Enabled()
	t.Cleanup(func() {
		logger.SetLogger(previousLog)
		logger.SetLevel(previousLevel)
		logger.SetEnabled(previousEnabled)
	})
	recorder := &warningRecorder{}
	logger.SetLogger(recorder)
	logger.SetEnabled(true)
	logger.SetLevel(config.LogLevelWarn)

	RegisterPanelMenuAction[menuModelA]()
	RegisterPanelMenuAction[menuModelB]()
	RegisterPanelMenuAction[any]()

	for _, warning := range recorder.warnings {
		if strings.Contains(warning, "overwriting resolver") {
			t.Errorf("registering the panel menu for several models logged %q", warning)
		}
	}
}
