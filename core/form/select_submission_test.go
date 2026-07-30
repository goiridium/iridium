package form_test

import (
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/form/options"
)

type nullableMultipleIntSelectForm struct {
	Id                 uint
	Categories         []int
	NullableCategories []*int
}

func (m nullableMultipleIntSelectForm) GetID() uint { return m.Id }

type disabledOptionSelectForm struct {
	Id     uint
	Status string
}

func (m disabledOptionSelectForm) GetID() uint { return m.Id }

func TestDisabledSelectOptionIsRejectedBeforeAction(t *testing.T) {
	batch.RegisterUserType[disabledOptionSelectForm]()

	actionCalled := false
	formCtx := ctxForm.NewFormSubmitContext[disabledOptionSelectForm](
		httptest.NewRequest("POST", "/", nil),
		httptest.NewRecorder(),
		&disabledOptionSelectForm{},
		enum.FormOperationCreate,
		nil,
	)
	definition := form.NewForm[disabledOptionSelectForm](nil).
		Schema(
			components.NewSelectResolvable[disabledOptionSelectForm, string]("Status").
				Options([]collections.Pair[string, string]{
					{Key: "active", Value: "Active"},
					{Key: "archived", Value: "Archived"},
				}).
				DisabledOptions([]string{"archived"}),
		).
		Action(func(ctx *ctxForm.FormSubmit[disabledOptionSelectForm]) error {
			actionCalled = true
			return nil
		}).
		Resolve(formCtx)

	manager := form.NewFormLifecycleManager(
		definition,
		url.Values{"Status": {"archived"}},
		formCtx,
		options.NewIncludeAllFieldValidation(),
	)
	result, err := manager.RunActionLifecycle()
	if err != nil {
		t.Fatalf("run action lifecycle: %v", err)
	}
	if result.AllValidationPassed {
		t.Fatal("expected disabled option submission to fail validation")
	}
	if !result.FieldsMap["Status"].HasFailedValidation() {
		t.Fatal("expected disabled option validation error on Status")
	}
	if actionCalled {
		t.Fatal("expected action not to run for a disabled option")
	}
}

func TestNullableMultipleIntSelectEmptySubmissionHydratesEmptySlice(t *testing.T) {
	batch.RegisterUserType[nullableMultipleIntSelectForm]()

	var submitted *nullableMultipleIntSelectForm
	formCtx := ctxForm.NewFormSubmitContext[nullableMultipleIntSelectForm](
		httptest.NewRequest("POST", "/", nil),
		httptest.NewRecorder(),
		&nullableMultipleIntSelectForm{},
		enum.FormOperationCreate,
		nil,
	)
	definition := form.NewForm[nullableMultipleIntSelectForm](nil).
		Schema(
			components.NewSelectResolvable[nullableMultipleIntSelectForm, int]("Categories").
				Nullable().
				Multiple().
				Options([]collections.Pair[string, string]{
					{Key: "1", Value: "One"},
					{Key: "2", Value: "Two"},
				}),
			components.NewSelectResolvable[nullableMultipleIntSelectForm, int]("NullableCategories").
				Nullable().
				Multiple().
				Options([]collections.Pair[string, string]{
					{Key: "1", Value: "One"},
					{Key: "2", Value: "Two"},
				}),
		).
		Action(func(ctx *ctxForm.FormSubmit[nullableMultipleIntSelectForm]) error {
			model, modelErr := ctx.FormModel()
			if modelErr != nil {
				return modelErr
			}

			submitted = model
			return nil
		}).
		Resolve(formCtx)

	// The custom select always submits its first hidden input. With no selected
	// keys, that input has an empty value rather than being absent from the form.
	manager := form.NewFormLifecycleManager(
		definition,
		url.Values{"Categories": {""}, "NullableCategories": {""}},
		formCtx,
		options.NewIncludeAllFieldValidation(),
	)
	if _, err := manager.RunActionLifecycle(); err != nil {
		t.Fatalf("run action lifecycle: %v", err)
	}
	if submitted == nil {
		t.Fatal("expected the form action to receive a submitted model")
	}
	if len(submitted.Categories) != 0 {
		t.Fatalf("expected no selected categories, got %#v", submitted.Categories)
	}
	if len(submitted.NullableCategories) != 0 {
		t.Fatalf("expected no selected nullable categories, got %#v", submitted.NullableCategories)
	}
}
