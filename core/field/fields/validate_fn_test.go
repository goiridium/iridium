package fields

import (
	"errors"
	"testing"

	"github.com/goiridium/iridium/core/context/ctxform"
)

type validateFnModel struct{}

func TestValidateFnStacksAndReturnsErrors(t *testing.T) {
	field := NewInput[validateFnModel]("Name").
		ValidateFn(func(ctx *ctxform.Field[validateFnModel]) error {
			return nil
		}).
		ValidateFn(func(ctx *ctxform.Field[validateFnModel]) error {
			return errors.New("name is not valid")
		})

	if len(field.CustomValidationRulesArr) != 2 {
		t.Fatalf("expected 2 custom validation rules, got %d", len(field.CustomValidationRulesArr))
	}

	err := field.CustomValidationRulesArr[1].Validate((&ctxform.Field[validateFnModel]{WillValidateBool: true}).Rule(), []string{"bad"})
	if err == nil {
		t.Fatal("expected custom validation error to fail")
	}
	if err.Error() != "name is not valid" {
		t.Fatalf("expected validation message, got %#v", err.Error())
	}
}
