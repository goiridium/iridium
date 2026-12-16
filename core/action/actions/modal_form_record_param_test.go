package actions_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/action/traits"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page"
)

// On a record page whose RecordParam isn't "id", a header action's form looked
// for its record under "id", so "Edit" opened empty and saving made a new
// record.
func TestAModalFormReadsItsActionsRecordParam(t *testing.T) {
	viewdefaults.RegisterDefaultViews()
	orders := []refundOrder{{ID: 1, Note: "the stored note"}}
	orderDriver := slicedriver.New(&orders, nil)
	action := page.NewHeaderRecordAction[refundOrder]("edit").Driver(orderDriver).
		ModalForm(form.New[refundOrder](orderDriver).Schema(fields.NewInput[refundOrder]("Note")))
	action.SetRecordParam("order")
	mux := serveActionRoutes(traits.NewActionable().PrefixedSubActionable("/orders/{order}", action.GetActionable()))

	response := serve(mux, http.MethodGet, "/orders/1/header-actions/edit/modal/form", nil)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "the stored note") {
		t.Errorf("the modal answered %d without the record's note", response.Code)
	}

	// The form of another model is found under that name too.
	defer func() {
		if message := fmt.Sprint(recover()); !strings.Contains(message, `Operation("create")`) {
			t.Errorf("a form for another model registered with %q, want a panic", message)
		}
	}()
	var notes []refundNote
	other := page.NewHeaderRecordAction[refundOrder]("add").
		ModalForm(form.New[refundNote](slicedriver.New(&notes, nil)).Schema(fields.NewInput[refundNote]("Text")))
	other.SetRecordParam("order")
	serveActionRoutes(traits.NewActionable().PrefixedSubActionable("/orders/{order}", other.GetActionable()))
}
