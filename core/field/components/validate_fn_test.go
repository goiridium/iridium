package components

import (
	"errors"
	"testing"

	"github.com/iridiumgo/iridium/core/context/ctxForm"
)

type validateFnModel struct{}

func TestValidateFnStacksAndReturnsErrors(t *testing.T) {
	field := NewInputResolvable[validateFnModel, string]("Name").
		ValidateFn(func(ctx *ctxForm.Field[validateFnModel]) error {
			return nil
		}).
		ValidateFn(func(ctx *ctxForm.Field[validateFnModel]) error {
			return errors.New("name is not valid")
		})

	if len(field.CustomValidationRulesArr) != 2 {
		t.Fatalf("expected 2 custom validation rules, got %d", len(field.CustomValidationRulesArr))
	}

	err := field.CustomValidationRulesArr[1].Validate(&ctxForm.Field[validateFnModel]{WillValidateBool: true}, []string{"bad"})
	if err != nil {
		t.Fatal("expected custom validation error to fail")
	}
	if len(err.Error()) != 1 || err.Error() != "name is not valid" {
		t.Fatalf("expected validation message, got %#v", err.Error())
	}
}
