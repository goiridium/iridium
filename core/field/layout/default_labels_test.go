package layout_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/field/display"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/field/layout/wizard"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/form/options"
	"github.com/goiridium/iridium/core/formstate"
)

type unlabelledModel struct {
	FirstName   string
	LastName    string
	CategoryID  string
	PublishedAt string
	Address     struct{ City string }
	OrderLines  []struct{ UnitPrice string }
}

func init() {
	batch.RegisterUserType[unlabelledModel]()
}

// A field, a display field or a layout without a label showed its name as the
// code has it: "FirstName", "Address.City", "user_details".
func TestALabelThatIsNotSetIsTheNameInWords(t *testing.T) {
	ctx := ctxform.NewFormSubmitContext(
		httptest.NewRequest(http.MethodGet, "/", nil),
		httptest.NewRecorder(),
		&unlabelledModel{},
		enum.FormOperationEdit,
		nil,
	)
	state := formstate.NewWithIdentity(formstate.Identity{Operation: ctx.Operation, RecordID: ctx.TargetID})
	ctx.SetState(state)
	definition := form.New[unlabelledModel](nil).Schema(
		layout.NewCard[unlabelledModel]("user_details").Schema(
			fields.NewInput[unlabelledModel]("FirstName"),
			fields.NewInput[unlabelledModel]("LastName").Label("LastName"),
			fields.NewSelect[unlabelledModel]("CategoryID"),
			fields.NewInput[unlabelledModel]("Address.City"),
			display.NewText[unlabelledModel]("PublishedAt"),
		),
		layout.NewFieldSet[unlabelledModel]("Paid by card?"),
		wizard.NewWizard[unlabelledModel]("Wizard").Schema(
			wizard.NewWizardStep[unlabelledModel]("ShippingAddress"),
		),
		repeater.NewRepeater[unlabelledModel]("OrderLines").FixedCount(1).Schema(
			fields.NewInput[unlabelledModel]("UnitPrice"),
		),
	)
	result, err := form.NewFormLifecycleManager(
		definition.Resolve(ctx), ctx, options.NewIgnoreAllFieldValidation(), state,
	).RunLoadLifecycle()
	if err != nil {
		t.Fatal(err)
	}

	labels := map[string]string{}
	for _, resolved := range result.FieldsMap {
		labels[resolved.GetName()] = resolved.GetLabel()
	}
	for name, want := range map[string]string{
		"user_details":            "User details",
		"FirstName":               "First name",
		"LastName":                "LastName", // the app's own label
		"CategoryID":              "Category ID",
		"Address.City":            "City",
		"PublishedAt":             "Published at",
		"Paid by card?":           "Paid by card?",
		"ShippingAddress":         "Shipping address",
		"OrderLines":              "Order lines",
		"OrderLines[0].UnitPrice": "Unit price",
	} {
		if labels[name] != want {
			t.Errorf("%s is labelled %q, want %q", name, labels[name], want)
		}
	}
}
