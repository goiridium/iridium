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

// formLabels loads a form and returns the label of each of its fields, by name.
func formLabels(t *testing.T, definition *form.FormDefinitionResolvable[unlabelledModel]) map[string]string {
	t.Helper()
	ctx := ctxform.NewFormSubmitContext(
		httptest.NewRequest(http.MethodGet, "/", nil),
		httptest.NewRecorder(),
		&unlabelledModel{},
		enum.FormOperationEdit,
		nil,
	)
	state := formstate.NewWithIdentity(formstate.Identity{Operation: ctx.Operation, RecordID: ctx.TargetID})
	ctx.SetState(state)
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
	return labels
}

// A field, a display field or a layout without a label showed its name as the
// code has it: "FirstName", "Address.City", "user_details".
func TestALabelThatIsNotSetIsTheNameInWords(t *testing.T) {
	labels := formLabels(t, form.New[unlabelledModel](nil).Schema(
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
	))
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

// A fieldset without a border only groups its fields: it has a legend when
// Label sets one, and doesn't show its name as one.
func TestAFieldsetWithoutABorderHasOnlyTheLabelItIsGiven(t *testing.T) {
	always := func(want bool) func(*ctxform.Field[unlabelledModel]) (bool, error) {
		return func(*ctxform.Field[unlabelledModel]) (bool, error) { return want, nil }
	}
	copied := layout.NewFieldSet[unlabelledModel]("copied").Label("Contact").HideBorder().Copy()
	labels := formLabels(t, form.New[unlabelledModel](nil).Schema(
		layout.NewFieldSet[unlabelledModel]("bordered"),
		layout.NewFieldSet[unlabelledModel]("bordered_now").HideBorderFn(always(false)),
		layout.NewFieldSet[unlabelledModel]("borderless").HideBorder(),
		layout.NewFieldSet[unlabelledModel]("borderless_now").HideBorderFn(always(true)),
		layout.NewFieldSet[unlabelledModel]("labelled").HideBorder().Label("Address"),
		layout.NewFieldSet[unlabelledModel]("labelled_now").HideBorder().LabelFn(
			func(*ctxform.Field[unlabelledModel]) (string, error) { return "Delivery", nil }),
		copied,
	))
	for name, want := range map[string]string{
		"bordered":       "Bordered",
		"bordered_now":   "Bordered now",
		"borderless":     "",
		"borderless_now": "",
		"labelled":       "Address",
		"labelled_now":   "Delivery",
		"copied":         "Contact",
	} {
		if got, ok := labels[name]; !ok || got != want {
			t.Errorf("%s has the legend %q (rendered: %v), want %q", name, got, ok, want)
		}
	}
}
