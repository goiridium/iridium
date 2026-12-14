package actions_test

import (
	"html"
	"net/http"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/context/ctxaction"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
)

// A modal's title, description and submit label were fixed when the action
// was built. Their Fn variants work them out each time the modal is served,
// from the context the action's other callbacks get.
func TestModalTextFnsWorkOutTheTextPerRequest(t *testing.T) {
	viewdefaults.RegisterDefaultViews()
	order := func(ctx *ctxaction.Action) string { return ctx.Request.URL.Query().Get("order") }
	definition := form.New[ModalFormUser](nil).
		ID("refund").
		Schema(fields.NewInput[ModalFormUser]("Name"))
	action := actions.NewAction[*ctxaction.Action, any]("refund", resolvers.BaseActionResolver, "").
		ModalTitle("Refund").
		ModalTitleFn(func(ctx *ctxaction.Action) (string, error) { return "Refund order " + order(ctx), nil }).
		ModalDescriptionFn(func(ctx *ctxaction.Action) (string, error) { return "Order " + order(ctx) + " is paid.", nil }).
		ModalSubmitLabelFn(func(ctx *ctxaction.Action) (string, error) { return "Refund " + order(ctx) + " now", nil }).
		ModalForm(definition)
	mux := serveActionRoutes(action.GetActionable())

	for _, number := range []string{"42", "77"} {
		response := serve(mux, http.MethodGet, "/refund/modal/form?order="+number, nil)
		body := html.UnescapeString(response.Body.String())
		for _, want := range []string{"Refund order " + number, "Order " + number + " is paid.", "Refund " + number + " now"} {
			if response.Code != http.StatusOK || !strings.Contains(body, want) {
				t.Errorf("order %s: status %d, want 200 and %q in the modal", number, response.Code, want)
			}
		}
	}
}
