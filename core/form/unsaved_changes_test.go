package form_test

import (
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/form"
)

func TestWarnOnUnsavedChangesIsOptInAndSurvivesCopy(t *testing.T) {
	batch.RegisterUserType[TestForm]()

	definition := form.NewForm[TestForm](driver).WarnOnUnsavedChanges()
	if !definition.WarnOnUnsavedChangesBool {
		t.Fatal("expected unsaved-change protection to be enabled")
	}

	concrete := definition.Copy().Resolve(basicEmptyCtx())
	if !concrete.WarnOnUnsavedChangesBool {
		t.Fatal("expected copied form to retain unsaved-change protection")
	}
}

func TestCardIsOptInAndSurvivesCopy(t *testing.T) {
	batch.RegisterUserType[TestForm]()

	definition := form.NewForm[TestForm](driver).Card()
	if !definition.Resolve(basicEmptyCtx()).CardBool {
		t.Fatal("expected Card to enable the card surface")
	}
	if !definition.Copy().Resolve(basicEmptyCtx()).CardBool {
		t.Fatal("expected copied form to retain the card surface")
	}

	dynamic := form.NewForm[TestForm](driver).CardFn(func(*ctxForm.FormSubmit[TestForm]) bool {
		return true
	})
	if !dynamic.Resolve(basicEmptyCtx()).CardBool {
		t.Fatal("expected CardFn to enable the card surface")
	}
}

func TestWarnOnUnsavedChangesUsesAppDefaultAndExplicitOptOut(t *testing.T) {
	batch.RegisterUserType[TestForm]()

	previous := config.Config.WarnOnUnsavedChanges
	config.Config.WarnOnUnsavedChanges = true
	t.Cleanup(func() { config.Config.WarnOnUnsavedChanges = previous })

	inherited := form.NewForm[TestForm](driver).Resolve(basicEmptyCtx())
	if !inherited.WarnOnUnsavedChangesBool {
		t.Fatal("expected forms to inherit the application default")
	}

	optedOut := form.NewForm[TestForm](driver).WarnOnUnsavedChanges(false).Resolve(basicEmptyCtx())
	if optedOut.WarnOnUnsavedChangesBool {
		t.Fatal("expected an explicit false to opt the form out of the application default")
	}
}
