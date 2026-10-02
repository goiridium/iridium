package form_test

import (
	"errors"
	"net/url"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form/options"
)

// A custom Action that persists without ctx.Save() still completes the submit.
// If the draft is left dirty, the browser keeps warning about unsaved changes
// after a successful save.
func TestSuccessfulCustomActionMarksStateClean(t *testing.T) {
	batch.RegisterUserType[TestForm]()

	run := func(action func(*ctxForm.FormSubmit[TestForm]) error) (*ctxForm.FormSubmit[TestForm], error) {
		f := GetNewTestForm(driver).
			Schema(components.NewInputResolvable[TestForm, string]("Name")).
			Action(action)
		ctx := basicEmptyCtx()
		manager := newLifecycleManager[TestForm](f.Resolve(ctx), url.Values{
			"Name": {"edited"},
		}, ctx, options.NewIgnoreAllFieldValidation())
		_, err := manager.RunActionLifecycle()
		return ctx, err
	}

	ctx, err := run(func(*ctxForm.FormSubmit[TestForm]) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	if !ctx.StateCleanRequested() {
		t.Fatal("a successful custom action must mark the form state clean")
	}

	ctx, err = run(func(*ctxForm.FormSubmit[TestForm]) error { return errors.New("not saved") })
	if err == nil {
		t.Fatal("expected the failing action's error")
	}
	if ctx.StateCleanRequested() {
		t.Fatal("a failed action must leave the form state dirty")
	}
}
