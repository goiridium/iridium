package form_test

import (
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
)

func TestDynamicFormDisabledDoesNotMutateRegisteredSchema(t *testing.T) {
	batch.RegisterUserType[TestForm]()

	disabled := true
	baseField := components.NewInputResolvable[TestForm, string]("Name")
	definition := form.NewForm[TestForm](nil).
		DisabledFn(func(_ *ctxForm.FormSubmit[TestForm]) bool {
			return disabled
		}).
		Schema(baseField)

	first := definition.Resolve(basicEmptyCtx())
	if !first.DisabledBool {
		t.Fatal("expected the first form resolution to be disabled")
	}
	firstField, ok := first.FieldsMap["Name"].(*components.InputResolvable[TestForm, string])
	if !ok {
		t.Fatalf("expected Name to resolve as an input, got %T", first.FieldsMap["Name"])
	}
	if !firstField.DisabledBool.Get(nil) {
		t.Fatal("expected fields in the disabled form resolution to be disabled")
	}
	if first.FieldsArr[0] != first.FieldsMap["Name"] {
		t.Fatal("expected FieldsArr and FieldsMap to reference the same request-scoped field")
	}

	disabled = false
	second := definition.Resolve(basicEmptyCtx())
	if second.DisabledBool {
		t.Fatal("expected the second form resolution to be enabled")
	}
	secondField, ok := second.FieldsMap["Name"].(*components.InputResolvable[TestForm, string])
	if !ok {
		t.Fatalf("expected Name to resolve as an input, got %T", second.FieldsMap["Name"])
	}
	if secondField.DisabledBool.Get(nil) {
		t.Fatal("a false DisabledFn result must not inherit the previous request's disabled state")
	}
	if firstField == secondField {
		t.Fatal("expected separate field definitions for separate requests")
	}
	if baseField.DisabledBool.Get(nil) {
		t.Fatal("the registered base field must remain unchanged")
	}
}
