package actions_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/context/ctxaction"
	"github.com/goiridium/iridium/internal/apptest"
)

// An action callback's error was only logged. One that answers 500 reaches
// the app's ErrorReporter, its cause kept.
func TestAFailedActionCallbackIsReported(t *testing.T) {
	viewdefaults.RegisterDefaultViews()
	previous := apptest.Config()
	t.Cleanup(func() { apptest.SetConfig(previous) })
	apptest.SetConfig(config.New())
	var reported []error
	apptest.Config().ErrorReporter = func(_ *http.Request, err error) { reported = append(reported, err) }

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
}
