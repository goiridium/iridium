package layout_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/layout"
	"github.com/iridiumgo/iridium/core/field/layout/repeater"
	"github.com/iridiumgo/iridium/core/field/layout/tabs"
	"github.com/iridiumgo/iridium/core/field/layout/wizard"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/form/options"
	"github.com/iridiumgo/iridium/core/formstate"
)

type allLayoutModel struct {
	GridValue      string
	CardValue      string
	FieldSetValue  string
	TabValue       string
	WizardValue    string
	RepeaterValues []struct {
		Value string
	}
}

func init() {
	batch.RegisterUserType[allLayoutModel]()
}

func TestFormResolvesEverySupportedLayout(t *testing.T) {
	data := url.Values{
		"GridValue":               {"grid"},
		"CardValue":               {"card"},
		"FieldSetValue":           {"fieldset"},
		"TabValue":                {"tab"},
		"WizardValue":             {"wizard"},
		"RepeaterValues[0].Value": {"repeater"},
	}
	ctx := ctxForm.NewFormSubmitContext(
		httptest.NewRequest(http.MethodGet, "/", nil),
		httptest.NewRecorder(),
		&allLayoutModel{},
		enum.FormOperationEdit,
		nil,
	)
	state := formstate.NewWithIdentity(formstate.Identity{Operation: ctx.Operation, RecordID: ctx.TargetID})
	values := make(map[string]formstate.Value, len(data))
	for path, items := range data {
		values[path] = formstate.PresentValues(items)
	}
	if err := state.Replace(values); err != nil {
		t.Fatal(err)
	}
	ctx.SetState(state)
	definition := form.NewForm[allLayoutModel](nil).Schema(
		layout.NewGridResolvable[allLayoutModel]("Grid").
			Schema(components.NewInputResolvable[allLayoutModel, string]("GridValue")),
		layout.NewCardResolvable[allLayoutModel]("Card").
			Schema(components.NewInputResolvable[allLayoutModel, string]("CardValue")),
		layout.NewFieldSetResolvable[allLayoutModel]("FieldSet").
			HideBorder().
			Schema(components.NewInputResolvable[allLayoutModel, string]("FieldSetValue")),
		tabs.NewTabContainerResolvable[allLayoutModel]("Tabs").
			Schema(
				tabs.NewTabResolvable[allLayoutModel]("Tab").
					Schema(components.NewInputResolvable[allLayoutModel, string]("TabValue")),
			),
		wizard.NewWizardResolvable[allLayoutModel]("Wizard").
			Schema(
				wizard.NewWizardStepResolvable[allLayoutModel]("WizardStep").
					Schema(components.NewInputResolvable[allLayoutModel, string]("WizardValue")),
			),
		repeater.NewRepeaterResolvable[allLayoutModel]("RepeaterValues").
			FixedCount(1).
			Schema(components.NewInputResolvable[allLayoutModel, string]("Value")),
	)
	manager := form.NewFormLifecycleManager(
		definition.Resolve(ctx),
		ctx,
		options.NewIgnoreAllFieldValidation(),
		state,
	)

	result, err := manager.RunLoadLifecycle()
	if err != nil {
		t.Fatal(err)
	}

	want := map[reflect.Type]int{
		reflect.TypeFor[*layout.GridConcrete]():           1,
		reflect.TypeFor[*layout.CardConcrete]():           1,
		reflect.TypeFor[*layout.FieldSetConcrete]():       1,
		reflect.TypeFor[*tabs.TabContainerConcrete]():     1,
		reflect.TypeFor[*tabs.TabConcrete]():              1,
		reflect.TypeFor[*wizard.WizardConcrete]():         1,
		reflect.TypeFor[*wizard.WizardStepConcrete]():     1,
		reflect.TypeFor[*repeater.RepeaterConcrete]():     1,
		reflect.TypeFor[*repeater.RepeaterCardConcrete](): 1,
	}
	got := make(map[reflect.Type]int)
	for _, resolved := range result.FieldsMap {
		if _, tracked := want[reflect.TypeOf(resolved)]; tracked {
			got[reflect.TypeOf(resolved)]++
		}
	}
	for typ, count := range want {
		if got[typ] != count {
			t.Errorf("resolved %d fields of type %v, want %d", got[typ], typ, count)
		}
	}

	fieldSet := findResolvedField[*layout.FieldSetConcrete](result.FieldsMap)
	if fieldSet == nil || !fieldSet.IsBorderless() {
		t.Fatal("fieldset HideBorder configuration did not reach the concrete layout")
	}
}

func findResolvedField[T field.IField](fields map[string]field.IField) T {
	var zero T
	for _, resolved := range fields {
		if typed, ok := resolved.(T); ok {
			return typed
		}
	}
	return zero
}
