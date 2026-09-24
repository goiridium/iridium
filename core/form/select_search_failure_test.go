package form_test

import (
	"errors"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/formstate"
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
	config.Config.EnableInternalAsserts = true
	batch.RegisterUserType[remoteSelectModel]()
	viewdefaults.RegisterDefaultViews()

	owner := components.NewSelectResolvable[remoteSelectModel, string]("Owner").
		OptionLabelFromValue(func(_ *ctxForm.Field[remoteSelectModel], value string) (string, error) {
			return "User " + value, nil
		})
	owner.SearchResultsCallback = func(*ctxForm.SelectSearch) (collections.IOrderedMap[string, string], error) {
		return nil, errors.New("directory unavailable")
	}
	definition := form.NewForm[remoteSelectModel](nil).
		Operation(enum.FormOperationCreate.String()).
		FEID("remote-select").
		Schema(owner).
		FillState(func(ctx *ctxForm.FormSubmit[remoteSelectModel]) error {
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
