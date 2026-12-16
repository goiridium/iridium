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

// recordOverwrites returns the "overwriting resolver" warnings logged from
// here to the end of the test.
func recordOverwrites(t *testing.T) func() []string {
	t.Helper()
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
	return func() []string {
		var overwrites []string
		for _, warning := range recorder.warnings {
			if strings.Contains(warning, "overwriting resolver") {
				overwrites = append(overwrites, warning)
			}
		}
		return overwrites
	}
}

// The panel menu's resolver for any was registered again for every model, so
// an app with a user menu and two resources logged "overwriting resolver" at
// every start.
func TestPanelMenuActionsForSeveralModelsRegisterTheSharedResolverOnce(t *testing.T) {
	overwrites := recordOverwrites(t)

	RegisterPanelMenuAction[menuModelA]()
	RegisterPanelMenuAction[menuModelB]()
	RegisterPanelMenuAction[any]()

	for _, warning := range overwrites() {
		t.Errorf("registering the panel menu for several models logged %q", warning)
	}
}

// A row's own actions and its menu resolve their buttons the same way, and
// each registered the resolver: a table with both logged "overwriting
// resolver" at every start.
func TestRowActionsAndARowMenuRegisterTheirSharedResolverOnce(t *testing.T) {
	overwrites := recordOverwrites(t)

	RegisterTableRowAction[menuModelA]()
	RegisterTableMenuAction[menuModelA]()
	RegisterTableMenuAction[menuModelB]()
	RegisterTableRowAction[menuModelB]()

	for _, warning := range overwrites() {
		t.Errorf("registering row actions and a row menu logged %q", warning)
	}
}
