package form_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout"
	"github.com/goiridium/iridium/core/form"
)

type fillMutatorDevice struct {
	ID   uint
	Code int
}

// A stored code of 80 means unit 0, and the select's options are the
// unit numbers, so MutateStateBeforeFill translates the stored value into an
// option. The form resolves once before the fill mutators run, and that pass
// dropped 80 from the select because it is not an option: the mutator
// received "" and the select showed nothing. The mutator now receives the
// loaded value.
func TestFillMutatorReceivesTheLoadedValue(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[fillMutatorDevice]()
	viewdefaults.RegisterDefaultViews()
	rows := []fillMutatorDevice{{ID: 1, Code: 80}}
	var received []string
	dev := fields.NewSelect[fillMutatorDevice]("Code").
		OptionsFn(func(*ctxform.Field[fillMutatorDevice]) ([]collections.Pair[string, string], error) {
			return []collections.Pair[string, string]{{Key: "0", Value: "Unit 1"}, {Key: "1", Value: "Unit 2"}}, nil
		}).
		MutateStateBeforeFill(func(state string, _ *ctxform.Field[fillMutatorDevice]) (string, error) {
			received = append(received, state)
			unit, err := strconv.Atoi(state)
			if err != nil || unit < 80 {
				return "", nil
			}
			return strconv.Itoa(unit - 80), nil
		})
	definition := form.New[fillMutatorDevice](slicedriver.New(&rows, nil)).
		Operation("edit").
		Schema(layout.NewGrid[fillMutatorDevice]("container").Schema(
			layout.NewFieldSet[fillMutatorDevice]("UnitSettings").Schema(dev),
		))
	resolvable := form.NewFormResolvable("channels/{id}", definition)
	request := httptest.NewRequest(http.MethodGet, "/channels/1/form", nil)
	request.SetPathValue("id", "1")
	checkpoint, _ := renderStatefulFormRequest(t, resolvable, request)

	if strings.Join(received, ",") != "80" {
		t.Fatalf("MutateStateBeforeFill received %q, want the loaded 80", received)
	}
	var markup bytes.Buffer
	if err := checkpoint.Component().Render(context.Background(), &markup); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(markup.String(), `name="Code" value="0"`) {
		t.Fatalf("Code does not render unit 0:\n%s", markup.String())
	}
}

// A field whose loaded value is empty still hands its DefaultValue to the
// mutator, as before.
func TestFillMutatorReceivesTheDefaultForAnEmptyValue(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[fillMutatorDevice]()
	viewdefaults.RegisterDefaultViews()
	var received []string
	dev := fields.NewInput[fillMutatorDevice]("Code").
		DefaultValue("81").
		MutateStateBeforeFill(func(state string, _ *ctxform.Field[fillMutatorDevice]) (string, error) {
			received = append(received, state)
			return state, nil
		})
	var rows []fillMutatorDevice
	definition := form.New[fillMutatorDevice](slicedriver.New(&rows, nil)).Schema(dev)
	resolvable := form.NewFormResolvable("channels", definition)
	renderStatefulFormRequest(t, resolvable, httptest.NewRequest(http.MethodGet, "/channels/form", nil))

	if strings.Join(received, ",") != "81" {
		t.Fatalf("MutateStateBeforeFill received %q, want the default 81", received)
	}
}
