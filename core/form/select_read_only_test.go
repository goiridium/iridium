package form

import (
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form/options"
	"github.com/goiridium/iridium/core/formstate"
	"github.com/goiridium/iridium/core/ref"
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
	ctx := ctxform.NewFormSubmitContext[readOnlySelectModel](
		httptest.NewRequest("GET", "/selections", nil),
		httptest.NewRecorder(),
		nil,
		enum.FormOperationCreate,
		nil,
	)
	definition := New[readOnlySelectModel](nil).
		Schema(
			fields.NewSelect[readOnlySelectModel]("Priority").
				Options([]collections.Pair[string, string]{{Key: "high", Value: "High"}}),
			fields.NewSelect[readOnlySelectModel]("Language").
				OptionsFn(func(ctx *ctxform.Field[readOnlySelectModel]) ([]collections.Pair[string, string], error) {
					priority, err := ctx.Get(ref.Path[string]("Priority"))
					if err == nil && priority == "high" {
						return []collections.Pair[string, string]{{Key: "en", Value: "English"}}, nil
					}
					return []collections.Pair[string, string]{{Key: "es", Value: "Spanish"}}, nil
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
