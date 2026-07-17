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
			components.NewSelectResolvable[nullableMultipleIntSelectForm, int64]("Categories").
				Nullable().
				Multiple().
				Options([]collections.Pair[string, string]{
					{Key: "1", Value: "One"},
					{Key: "2", Value: "Two"},
				}),
			components.NewSelectResolvable[nullableMultipleIntSelectForm, int64]("NullableCategories").
				Nullable().
				Multiple().
				Options([]collections.Pair[string, string]{
					{Key: "1", Value: "One"},
					{Key: "2", Value: "Two"},
				}),
		).
		Action(func(model *nullableMultipleIntSelectForm, _ *ctxForm.FormSubmit[nullableMultipleIntSelectForm]) error {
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
