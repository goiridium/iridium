package actions_test

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/context/ctxaction"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/internal/apptest"
)

// errorLines keeps the lines logged at error level.
type errorLines struct{ lines []string }

func (l *errorLines) Debug(string, ...any) {}
func (l *errorLines) Info(string, ...any)  {}
func (l *errorLines) Warn(string, ...any)  {}
func (l *errorLines) Error(msg string, args ...any) {
	l.lines = append(l.lines, fmt.Sprintf(msg, args...))
}

// An action callback's error was only logged. One that answers 500 reaches
// the app's ErrorReporter, its cause kept. The log has it once, with the
// action's route, and the user isn't shown it.
func TestAFailedActionCallbackIsReported(t *testing.T) {
	viewdefaults.RegisterDefaultViews()
	previous := apptest.Config()
	t.Cleanup(func() { apptest.SetConfig(previous) })
	apptest.SetConfig(config.New())
	var reported []error
	apptest.Config().ErrorReporter = func(_ *http.Request, err error) { reported = append(reported, err) }
	log, previousLogger := &errorLines{}, logger.Log
	logger.SetLogger(log)
	t.Cleanup(func() { logger.SetLogger(previousLogger) })

	cause := errors.New("ledger unavailable")
	action := actions.NewAction[*ctxaction.Action, any]("close-period", resolvers.BaseActionResolver, "").
		Callback(func(*ctxaction.Action) error { return cause })
	response := serve(serveActionRoutes(action.GetActionable()), http.MethodPost, "/close-period", nil)
	if response.Code != http.StatusInternalServerError {
		t.Fatalf("status %d, want 500", response.Code)
	}
	if len(reported) != 1 || !errors.Is(reported[0], cause) {
		t.Fatalf("reported %v; want the callback's error", reported)
	}
	if len(log.lines) != 1 || !strings.Contains(log.lines[0], cause.Error()) || !strings.Contains(log.lines[0], "POST /close-period") {
		t.Errorf("logged at error level: %q; want one line with the error and the action's route", log.lines)
	}
	if shown := response.Body.String(); strings.Contains(shown, cause.Error()) {
		t.Errorf("the user is shown the callback's error: %q", shown)
	}
}
