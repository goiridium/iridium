package form_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/components"
	"github.com/goiridium/iridium/core/form"
)

type fillModelSettings struct {
	Mode int
	Port int
}

type fillModelOptionalSettings struct {
	Mode *int
	Port *int
}

var fillModelModes = []collections.Pair[string, string]{{Key: "0", Value: "Main"}, {Key: "1", Value: "Backup"}}

// renderSettingsForm renders a form with no record route, the way a panel form
// page backed by FillModel is set up, and returns its Mode select and the
// value of its Port input.
func renderSettingsForm[T core.Model](t *testing.T, definition *form.FormDefinitionResolvable[T], fields ...field.IFormFieldResolvable[T]) (mode *components.SelectConcrete, port string) {
	t.Helper()
	configureStatefulForms(t)
	batch.RegisterUserType[T]()
	viewdefaults.RegisterDefaultViews()
	definition.Schema(fields...)
	resolvable := form.NewFormResolvable("settings", definition)
	checkpoint, _ := renderStatefulFormRequest(t, resolvable, httptest.NewRequest(http.MethodGet, "/settings/form", nil))
	for _, field := range checkpoint.FieldsArr {
		switch field.GetFormName() {
		case "Mode":
			mode, _ = field.(*components.SelectConcrete)
		case "Port":
			port = strings.Join(field.GetValue(), ",")
		}
	}
	if mode == nil {
		t.Fatal("the Mode select did not render")
	}
	return mode, port
}

// A form with no record route runs as a create form, which treated every zero
// in the model as not filled in, including the model FillModel supplied. A
// settings page storing Mode 0 therefore showed no option selected although
// "0" is one of the select's options. A supplied model now shows as it is.
func TestFillModelKeepsZeroValues(t *testing.T) {
	definition := form.NewForm[fillModelSettings](nil).
		FillModel(func(*ctxForm.FormSubmit[fillModelSettings]) (*fillModelSettings, error) {
			return &fillModelSettings{Mode: 0, Port: 0}, nil
		})
	mode, port := renderSettingsForm(t, definition,
		components.NewSelectResolvable[fillModelSettings, string]("Mode").Options(fillModelModes),
		components.NewInputResolvable[fillModelSettings, int]("Port").DefaultValue(8080),
	)

	if strings.Join(mode.ValueArr, ",") != "0" || strings.Join(mode.AlpineKeysArr, ",") != "0" {
		t.Fatalf("Mode value %q, selected keys %q; want the stored 0 selected", mode.ValueArr, mode.AlpineKeysArr)
	}
	var markup bytes.Buffer
	if err := mode.Component().Render(context.Background(), &markup); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(markup.String(), `&#34;keys&#34;:[&#34;0&#34;]`) {
		t.Fatalf("the select markup does not select key 0:\n%s", markup.String())
	}
	if port != "0" {
		t.Fatalf("Port value %q, want the stored 0 over the field default", port)
	}
}

// A model field that should start empty says so with a nil pointer: the
// select shows no option and the input shows its DefaultValue.
func TestFillModelNilPointerStartsEmpty(t *testing.T) {
	definition := form.NewForm[fillModelOptionalSettings](nil).
		FillModel(func(*ctxForm.FormSubmit[fillModelOptionalSettings]) (*fillModelOptionalSettings, error) {
			return &fillModelOptionalSettings{}, nil
		})
	mode, port := renderSettingsForm(t, definition,
		components.NewSelectResolvable[fillModelOptionalSettings, string]("Mode").Options(fillModelModes),
		components.NewInputResolvable[fillModelOptionalSettings, int]("Port").DefaultValue(8080),
	)

	if len(mode.AlpineKeysArr) != 0 || port != "8080" {
		t.Fatalf("selected %q and Port %q; want nothing selected and the default 8080", mode.AlpineKeysArr, port)
	}
}

// A create form without FillModel starts from the zero model, so its zeros
// carry no information and still render empty.
func TestCreateFormStartsWithoutZeroValues(t *testing.T) {
	var rows []fillModelSettings
	definition := form.NewForm[fillModelSettings](slicedriver.NewSliceDriver(&rows, nil))
	mode, port := renderSettingsForm(t, definition,
		components.NewSelectResolvable[fillModelSettings, string]("Mode").Options(fillModelModes),
		components.NewInputResolvable[fillModelSettings, int]("Port"),
	)

	if len(mode.AlpineKeysArr) != 0 || port != "" {
		t.Fatalf("a new create form selected %q and filled Port %q; want both empty", mode.AlpineKeysArr, port)
	}
}
