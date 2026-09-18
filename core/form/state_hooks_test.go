package form_test

import (
	"net/url"
	"testing"

	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form/options"
	"github.com/iridiumgo/iridium/core/formstate"
)

func TestStateNativeFillHooksUseTheSingleDraft(t *testing.T) {
	definition := GetNewTestForm(driver).
		Schema(components.NewInputResolvable[TestForm, string]("Name")).
		FillState(func(ctx *ctxForm.FormSubmit[TestForm]) error {
			return ctx.SetStateValue("Name", formstate.Present("from fill state"))
		}).
		MutateStateBeforeFill(func(ctx *ctxForm.FormSubmit[TestForm]) error {
			return ctx.SetStateValue("Name", formstate.Present("from mutation"))
		})

	ctx := basicEmptyCtx()
	resolved := definition.Resolve(ctx)
	manager := newLifecycleManager(resolved, url.Values{}, ctx, options.NewIgnoreAllFieldValidation())
	result, err := manager.RunLoadLifecycle()
	if err != nil {
		t.Fatal(err)
	}
	if got := result.FieldsMap["Name"].GetValue(); len(got) != 1 || got[0] != "from mutation" {
		t.Fatalf("state-native hooks did not control the rendered draft: %#v", got)
	}
	if got, ok := ctx.State().Get("Name"); !ok || got.Values()[0] != "from mutation" {
		t.Fatalf("state-native hooks were not retained in the context: %#v, present=%v", got, ok)
	}
}
