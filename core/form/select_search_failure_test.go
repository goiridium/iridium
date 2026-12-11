package form_test

import (
	"errors"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/formstate"
	"github.com/goiridium/iridium/core/logger"
)

type remoteSelectModel struct {
	ID    uint
	Owner string
}

// A select whose search callback fails used to hit logger.Assert (a panic
// outside production), so the whole form failed to render. The field now
// renders with its current value and the failure is logged.
func TestSelectWithFailingSearchCallbackStillRenders(t *testing.T) {
	configureStatefulForms(t)
	previousAsserts := logger.Asserts()
	logger.SetAsserts(true)
	t.Cleanup(func() { logger.SetAsserts(previousAsserts) })
	batch.RegisterUserType[remoteSelectModel]()
	viewdefaults.RegisterDefaultViews()

	owner := fields.NewSelect[remoteSelectModel]("Owner").
		OptionLabelFromValue(func(_ *ctxform.Field[remoteSelectModel], value string) (string, error) {
			return "User " + value, nil
		})
	owner.SearchResultsCallback = func(*ctxform.SelectSearch) (collections.IOrderedMap[string, string], error) {
		return nil, errors.New("directory unavailable")
	}
	definition := form.New[remoteSelectModel](nil).
		Operation(enum.FormOperationCreate.String()).
		ID("remote-select").
		Schema(owner).
		FillState(func(ctx *ctxform.FormSubmit[remoteSelectModel]) error {
			return ctx.SetStateValue("Owner", formstate.Present("42"))
		})

	checkpoint, _ := renderStatefulForm(t, form.NewFormResolvable("remote-select", definition), "/remote-select/form")
	for _, field := range checkpoint.FieldsArr {
		if field.GetFormName() == "Owner" {
			if value := field.GetValue(); len(value) != 1 || value[0] != "42" {
				t.Fatalf("Owner value = %v, want [42]", value)
			}
			return
		}
	}
	t.Fatal("Owner field was not rendered")
}
