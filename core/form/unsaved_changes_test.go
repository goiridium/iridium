package form_test

import (
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/internal/apptest"
)

func TestWarnOnUnsavedChangesIsOptInAndSurvivesCopy(t *testing.T) {
	batch.RegisterUserType[TestForm]()

	definition := form.New[TestForm](driver).WarnOnUnsavedChanges()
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

	definition := form.New[TestForm](driver).Card()
	if !definition.Resolve(basicEmptyCtx()).CardBool {
		t.Fatal("expected Card to enable the card surface")
	}
	if !definition.Copy().Resolve(basicEmptyCtx()).CardBool {
		t.Fatal("expected copied form to retain the card surface")
	}

	dynamic := form.New[TestForm](driver).CardFn(func(*ctxform.FormSubmit[TestForm]) (bool, error) {
		return true, nil
	})
	if !dynamic.Resolve(basicEmptyCtx()).CardBool {
		t.Fatal("expected CardFn to enable the card surface")
	}
}

func TestWarnOnUnsavedChangesUsesAppDefaultAndExplicitOptOut(t *testing.T) {
	batch.RegisterUserType[TestForm]()

	previous := apptest.Config().WarnOnUnsavedChanges
	apptest.Config().WarnOnUnsavedChanges = true
	t.Cleanup(func() { apptest.Config().WarnOnUnsavedChanges = previous })

	inherited := form.New[TestForm](driver).Resolve(basicEmptyCtx())
	if !inherited.WarnOnUnsavedChangesBool {
		t.Fatal("expected forms to inherit the application default")
	}

	optedOut := form.New[TestForm](driver).WarnOnUnsavedChanges(false).Resolve(basicEmptyCtx())
	if optedOut.WarnOnUnsavedChangesBool {
		t.Fatal("expected an explicit false to opt the form out of the application default")
	}
}

func TestWarnOnUnsavedChangesDefaultsOffAndExplicitOptInWins(t *testing.T) {
	batch.RegisterUserType[TestForm]()

	previous := apptest.Config().WarnOnUnsavedChanges
	apptest.Config().WarnOnUnsavedChanges = false
	t.Cleanup(func() { apptest.Config().WarnOnUnsavedChanges = previous })

	if form.New[TestForm](driver).Resolve(basicEmptyCtx()).WarnOnUnsavedChangesBool {
		t.Fatal("expected an unconfigured form to follow the disabled application default")
	}
	if !form.New[TestForm](driver).WarnOnUnsavedChanges(true).Resolve(basicEmptyCtx()).WarnOnUnsavedChangesBool {
		t.Fatal("expected an explicit opt-in to win over the disabled application default")
	}
}

func TestWarnOnUnsavedChangesOptOutSurvivesCopy(t *testing.T) {
	batch.RegisterUserType[TestForm]()

	previous := apptest.Config().WarnOnUnsavedChanges
	apptest.Config().WarnOnUnsavedChanges = true
	t.Cleanup(func() { apptest.Config().WarnOnUnsavedChanges = previous })

	optedOut := form.New[TestForm](driver).WarnOnUnsavedChanges(false)
	if optedOut.Copy().Resolve(basicEmptyCtx()).WarnOnUnsavedChangesBool {
		t.Fatal("expected a copied form to keep its explicit opt-out over the application default")
	}
}
