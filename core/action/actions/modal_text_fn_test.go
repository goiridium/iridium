package actions_test

import (
	"html"
	"net/http"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/context/ctxAction"
	"github.com/goiridium/iridium/core/field/components"
	"github.com/goiridium/iridium/core/form"
)

// A modal's title, description and submit label were fixed when the action
// was built. Their Fn variants work them out each time the modal is served,
// from the context the action's other callbacks get.
func TestModalTextFnsWorkOutTheTextPerRequest(t *testing.T) {
	viewdefaults.RegisterDefaultViews()
	order := func(ctx *ctxAction.Action) string { return ctx.Request.URL.Query().Get("order") }
	definition := form.New[ModalFormUser](nil).
		ID("refund").
		Schema(components.NewInputResolvable[ModalFormUser]("Name"))
	action := actions.NewActionResolvable[*ctxAction.Action, any]("refund", resolvers.BaseActionResolver, "").
		ModalTitle("Refund").
		ModalTitleFn(func(ctx *ctxAction.Action) string { return "Refund order " + order(ctx) }).
		ModalDescriptionFn(func(ctx *ctxAction.Action) string { return "Order " + order(ctx) + " is paid." }).
		ModalSubmitLabelFn(func(ctx *ctxAction.Action) string { return "Refund " + order(ctx) + " now" }).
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
