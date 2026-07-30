package form_test

import (
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/form/options"
)

type nullableUint8InputForm struct {
	Id     uint
	Amount *uint8
}

func (m nullableUint8InputForm) GetID() uint { return m.Id }

func TestNullableIntegerInputHydratesUint8PointerModel(t *testing.T) {
	batch.RegisterUserType[nullableUint8InputForm]()

	tests := []struct {
		name      string
		value     string
		expected  *uint8
		wantError bool
	}{
		{name: "empty remains nil", value: ""},
		{name: "value uses model backing type", value: "255", expected: uint8Pointer(255)},
		{name: "overflow is rejected", value: "256", wantError: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var submitted *nullableUint8InputForm
			formCtx := ctxForm.NewFormSubmitContext[nullableUint8InputForm](
				httptest.NewRequest("POST", "/", nil),
				httptest.NewRecorder(),
				&nullableUint8InputForm{},
				enum.FormOperationCreate,
				nil,
			)
			definition := form.NewForm[nullableUint8InputForm](nil).
				Schema(components.NewInputResolvable[nullableUint8InputForm, string]("Amount").NullableInteger()).
				Action(func(ctx *ctxForm.FormSubmit[nullableUint8InputForm]) error {
					model, modelErr := ctx.FormModel()
					if modelErr != nil {
						return modelErr
					}

					submitted = model
					return nil
				}).
				Resolve(formCtx)

			manager := form.NewFormLifecycleManager(
				definition,
				url.Values{"Amount": {tt.value}},
				formCtx,
				options.NewIncludeAllFieldValidation(),
			)
			_, err := manager.RunActionLifecycle()
			if tt.wantError {
				if err == nil {
					t.Fatal("expected model hydration to fail")
				}
				if submitted != nil {
					t.Fatal("expected action not to run after failed model hydration")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if submitted == nil {
				t.Fatal("expected action to receive hydrated model")
			}
			if tt.expected == nil {
				if submitted.Amount != nil {
					t.Fatalf("expected nil amount, got %d", *submitted.Amount)
				}
				return
			}
			if submitted.Amount == nil || *submitted.Amount != *tt.expected {
				t.Fatalf("expected amount %d, got %#v", *tt.expected, submitted.Amount)
			}
		})
	}
}

func uint8Pointer(value uint8) *uint8 { return &value }
