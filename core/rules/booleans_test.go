package rules

import (
	"testing"

	"github.com/iridiumgo/iridium/core/context/ctxForm"
)

type TestStruct struct{}

func NewFieldContext() *ctxForm.Field[TestStruct] {
	return &ctxForm.Field[TestStruct]{
		FormSubmit: ctxForm.FormSubmit[TestStruct]{
			Data: make(map[string][]string),
		},
		GetFn: func(path string, validate bool) (string, error) {
			return "", nil
		},
		GetArrFn: func(path string, validate bool) ([]string, error) {
			return []string{}, nil
		},
	}
}

func NewFieldContextWithData(data map[string][]string) *ctxForm.Field[TestStruct] {
	return &ctxForm.Field[TestStruct]{
		FormSubmit: ctxForm.FormSubmit[TestStruct]{
			Data: data,
		},
		GetFn: func(path string, validate bool) (string, error) {
			if val, exists := data[path]; exists && len(val) > 0 {
				return val[0], nil
			}
			return "", nil
		},
		GetArrFn: func(path string, validate bool) ([]string, error) {
			if val, exists := data[path]; exists {
				return val, nil
			}
			return []string{}, nil
		},
	}
}

func TestAccepted(t *testing.T) {
	cb := Accepted()

	// Should pass - "yes" is accepted
	err := cb.Validate(NewFieldContext(), []string{"yes"})
	if err != nil {
		t.Fatal("expected accepted")
	}

	// Should fail - "no" is not accepted
	err = cb.Validate(NewFieldContext(), []string{"no"})
	if err == nil {
		t.Fatal("expected not accepted")
	}
}

func TestBooleanRule(t *testing.T) {
	cb := Boolean()

	if err := cb.Validate(NewFieldContext(), []string{"true", "0", "OFF"}); err != nil {
		t.Fatal("expected pass")
	}

	if err := cb.Validate(NewFieldContext(), []string{"yep"}); err == nil {
		t.Fatal("expected fail")
	}
}

func TestDeclined(t *testing.T) {
	cb := Declined()

	if err := cb.Validate(NewFieldContext(), []string{"no"}); err != nil {
		t.Fatal("expected pass")
	}

	if err := cb.Validate(NewFieldContext(), []string{"yes"}); err == nil {
		t.Fatal("expected fail")
	}
}
