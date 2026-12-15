package actions_test

import (
	"net/http"
	"net/url"
	"strings"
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

// An action's Authorize could only refuse with 403 and the generic message, so a
// user refused for a reason (an unpaid plan, a locked period) couldn't be
// told it. Authorize answers its callback and its modal form's routes with
// the check's own status and message, which htmx shows in the error toast.
func TestActionAuthorizeAnswersWithTheChecksDenial(t *testing.T) {
	viewdefaults.RegisterDefaultViews()
	access := auth.Allow()
	ran := 0
	callback := actions.NewAction[*ctxaction.Action, any]("close-period", resolvers.BaseActionResolver, "").
		Authorize(func(*ctxaction.Action) (auth.Response, error) { return access, nil }).
		Callback(func(*ctxaction.Action) error {
			ran++
			return nil
		})
	modal := actions.NewAction[*ctxaction.Action, any]("refund", resolvers.BaseActionResolver, "").
		Authorize(func(*ctxaction.Action) (auth.Response, error) { return access, nil }).
		ModalForm(form.New[ModalFormUser](nil).Schema(fields.NewInput[ModalFormUser]("Name")))
	callbackMux, modalMux := serveActionRoutes(callback.GetActionable()), serveActionRoutes(modal.GetActionable())

	for _, denial := range []struct {
		name     string
		response auth.Response
		status   int
		body     string
	}{
		{"with a message", auth.Deny("The period is locked"), http.StatusForbidden, "The period is locked"},
		{"with a status", auth.DenyWithStatus(http.StatusPaymentRequired, "Upgrade to close periods"), http.StatusPaymentRequired, "Upgrade to close periods"},
		{"as not found", auth.DenyAsNotFound(), http.StatusNotFound, "Page not found"},
	} {
		t.Run(denial.name, func(t *testing.T) {
			access = denial.response
			for _, route := range []struct {
				mux            http.Handler
				method, target string
			}{
				{callbackMux, http.MethodPost, "/close-period"},
				{modalMux, http.MethodGet, "/refund/modal/form"},
				{modalMux, http.MethodPost, "/refund/modal/form/action"},
			} {
				response := serve(route.mux, route.method, route.target, url.Values{"Name": {"x"}})
				if response.Code != denial.status || strings.TrimSpace(response.Body.String()) != denial.body {
					t.Errorf("%s %s: %d %q, want %d %q", route.method, route.target, response.Code, response.Body.String(), denial.status, denial.body)
				}
			}
		})
	}
	if ran != 0 {
		t.Fatalf("the callback ran %d time(s) for denied requests", ran)
	}

	access = auth.Allow()
	if response := serve(callbackMux, http.MethodPost, "/close-period", nil); response.Code != http.StatusOK || ran != 1 {
		t.Fatalf("an allowed request: status %d, callback ran %d time(s)", response.Code, ran)
	}
}

// A submenu's items answer with the trigger's denial when it denies.
func TestSubmenuItemsAnswerWithTheTriggersDenial(t *testing.T) {
	viewdefaults.RegisterDefaultViews()
	ran := false
	trigger := panelMenuItem("export").
		Authorize(func(*ctxpanel.PanelMenu) (auth.Response, error) { return auth.DenyAsNotFound(), nil }).
		Submenu(panelMenuItem("csv").Callback(func(*ctxpanel.PanelMenu) error {
			ran = true
			return nil
		}))
	response := serve(serveActionRoutes(trigger.GetActionable()), http.MethodPost, "/menu-actions/export/menu-actions/csv", nil)
	if response.Code != http.StatusNotFound || ran {
		t.Fatalf("a submenu item of a trigger denied as not found: status %d, ran %v; want 404 and not run", response.Code, ran)
	}
}
