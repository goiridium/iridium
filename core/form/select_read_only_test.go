package form

import (
	"net/http/httptest"
	"testing"

	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form/options"
	"github.com/iridiumgo/iridium/core/formstate"
)

type readOnlySelectModel struct {
	Priority string
	Language string
}

// A select whose options change under a stored value (Language depends on
// Priority here) keeps that value: it shows as selected, and a save refuses
// it until the user picks again, as the native select does. It used to be
// cleared silently.
func TestReadOnlyResolutionKeepsAStaleSelectValue(t *testing.T) {
	ctx := ctxForm.NewFormSubmitContext[readOnlySelectModel](
		httptest.NewRequest("GET", "/selections", nil),
		httptest.NewRecorder(),
		nil,
		enum.FormOperationCreate,
		nil,
	)
	definition := NewForm[readOnlySelectModel](nil).
		Schema(
			components.NewSelectResolvable[readOnlySelectModel, string]("Priority").
				Options([]collections.Pair[string, string]{{Key: "high", Value: "High"}}),
			components.NewSelectResolvable[readOnlySelectModel, string]("Language").
				OptionsFn(func(ctx *ctxForm.Field[readOnlySelectModel]) []collections.Pair[string, string] {
					priority, err := ctx.Get("Priority")
					if err == nil && priority == "high" {
						return []collections.Pair[string, string]{{Key: "en", Value: "English"}}
					}
					return []collections.Pair[string, string]{{Key: "es", Value: "Spanish"}}
				}),
		).
		Resolve(ctx)

	state := formstate.NewWithIdentity(formstate.Identity{Operation: enum.FormOperationCreate.String()})
	if err := state.SetPresent("Priority", []string{"high"}); err != nil {
		t.Fatal(err)
	}
	if err := state.SetPresent("Language", []string{"es"}); err != nil {
		t.Fatal(err)
	}
	manager := NewFormLifecycleManager(definition, ctx, options.NewIgnoreAllFieldValidation(), state)
	result := manager.resolveFormReadOnly()
	if result == nil {
		t.Fatal("expected a read-only form resolution")
	}
	if got := result.FieldsMap["Language"].GetValue(); len(got) != 1 || got[0] != "es" {
		t.Fatalf("expected the stale language value to be kept, got %v", got)
	}
}
