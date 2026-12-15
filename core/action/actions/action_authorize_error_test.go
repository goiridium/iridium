package actions_test

import (
	"errors"
	"net/http"
	"net/url"
	"testing"

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/context/ctxaction"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
)

// An action's Authorize could only allow or deny, so a check that couldn't
// tell (its store was down) had to pick one. It returns an error, which
// fails every route the action guards: each answers with the error, and the
// callback never runs, whatever the Response says.
func TestAFailingActionCheckFailsItsRoutes(t *testing.T) {
	viewdefaults.RegisterDefaultViews()
	broken := func(*ctxaction.Action) (auth.Response, error) {
		return auth.Allow(), errors.New("ledger offline")
	}
	ran := 0
	callback := actions.NewAction[*ctxaction.Action, any]("close-period", resolvers.BaseActionResolver, "").
		Authorize(broken).
		Callback(func(*ctxaction.Action) error {
			ran++
			return nil
		})
	modal := actions.NewAction[*ctxaction.Action, any]("refund", resolvers.BaseActionResolver, "").
		Authorize(broken).
		ModalForm(form.New[ModalFormUser](nil).Schema(fields.NewInput[ModalFormUser]("Name")))
	callbackMux, modalMux := serveActionRoutes(callback.GetActionable()), serveActionRoutes(modal.GetActionable())

	for _, route := range []struct {
		mux            http.Handler
		method, target string
	}{
		{callbackMux, http.MethodPost, "/close-period"},
		{modalMux, http.MethodGet, "/refund/modal/form"},
		{modalMux, http.MethodPost, "/refund/modal/form/action"},
	} {
		if response := serve(route.mux, route.method, route.target, url.Values{"Name": {"x"}}); response.Code != http.StatusInternalServerError {
			t.Errorf("%s %s: status %d, want 500 for the check's error", route.method, route.target, response.Code)
		}
	}
	if ran != 0 {
		t.Fatalf("the callback ran %d time(s) after its check failed", ran)
	}
}

// A submenu's items answer to the trigger's check: one that fails fails
// theirs too.
func TestAFailingTriggerCheckFailsItsSubmenuItems(t *testing.T) {
	viewdefaults.RegisterDefaultViews()
	ran := false
	trigger := panelMenuItem("export").
		Authorize(func(*ctxpanel.PanelMenu) (auth.Response, error) { return auth.Allow(), errors.New("roles offline") }).
		Submenu(panelMenuItem("csv").Callback(func(*ctxpanel.PanelMenu) error {
			ran = true
			return nil
		}))
	response := serve(serveActionRoutes(trigger.GetActionable()), http.MethodPost, "/menu-actions/export/menu-actions/csv", nil)
	if response.Code != http.StatusInternalServerError || ran {
		t.Fatalf("a submenu item of a trigger whose check failed: status %d, ran %v; want 500 and not run", response.Code, ran)
	}
}
