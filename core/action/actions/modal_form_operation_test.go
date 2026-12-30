package actions_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/goiridium/iridium/core/action/traits"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page"
	"github.com/goiridium/iridium/core/table/tableactions"
	"github.com/goiridium/iridium/network/routes"
)

type refundNote struct {
	ID   uint
	Text string
}

// "Add note" on an order's row, without an operation, opened and saved over the
// note with the order's ID. The app doesn't start with such a form.
func TestAFormForAnotherModelOnARecordNeedsAnOperation(t *testing.T) {
	var notes []refundNote
	var orders []refundOrder
	note := func() *form.FormDefinitionResolvable[refundNote] {
		return form.New[refundNote](slicedriver.New(&notes, nil)).Schema(fields.NewInput[refundNote]("Text"))
	}
	row := func(f *form.FormDefinitionResolvable[refundNote]) *traits.Actionable {
		return tableactions.NewRowAction[refundOrder]("add").ModalForm(f).GetActionable()
	}
	fill := func(d *form.FormDefinitionResolvable[refundNote]) *form.FormDefinitionResolvable[refundNote] {
		return d.FillModel(func(ctx *ctxform.FormSubmit[refundNote]) (*refundNote, error) { return &refundNote{}, nil })
	}

	for _, test := range []struct {
		name    string
		actions *traits.Actionable
		refused bool
	}{
		{"row action", row(note()), true},
		{"row menu action", tableactions.NewMenuAction[refundOrder]("add").ModalForm(note()).GetActionable(), true},
		{"row action with FillModel", row(fill(note())), true},
		{"create", row(note().Operation("create")), false},
		{"edit", row(note().Operation("edit")), false},
		{"OperationFn", row(note().OperationFn(func(*ctxbase.Context) (string, error) { return "create", nil })), false},
		{"no driver", row(form.New[refundNote](nil).Schema(fields.NewInput[refundNote]("Text"))), false},
		{"the row's own model", tableactions.NewRowAction[refundOrder]("edit").
			ModalForm(form.New[refundOrder](slicedriver.New(&orders, nil)).Schema(fields.NewInput[refundOrder]("Note"))).GetActionable(), false},
		{"table header action", tableactions.NewHeaderAction[refundOrder]("add").ModalForm(note()).GetActionable(), false},
		{"page header action", page.NewHeaderAction[any]("add").ModalForm(note()).GetActionable(), false},
	} {
		t.Run(test.name, func(t *testing.T) {
			var message string
			func() {
				defer func() {
					if r := recover(); r != nil {
						message = fmt.Sprint(r)
					}
				}()
				// A menu's items are served under the row's route.
				if strings.Contains(test.name, "menu") {
					test.actions = traits.NewActionable().PrefixedSubActionable("/grouped-actions/{"+routes.TableRowParam+"}/", test.actions)
				}
				serveActionRoutes(test.actions)
			}()
			if !test.refused && message != "" {
				t.Fatalf("the routes were refused: %s", message)
			}
			if test.refused && (!strings.Contains(message, `action "add"`) || !strings.Contains(message, `Operation("create")`) || !strings.Contains(message, "refundNote")) {
				t.Fatalf("registering answered %q, want a panic naming the action, the model and the fix", message)
			}
		})
	}
}
