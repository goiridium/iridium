package rules

import (
	"testing"

	"github.com/iridiumgo/iridium/core/context/ctxForm"
)

type TestStruct struct{}

func NewFieldContext() *ctxForm.Field[TestStruct] {
	return &ctxForm.Field[TestStruct]{
		Data: make(map[string][]string),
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
		Data: data,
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
	ok, _ := cb.Validate(NewFieldContext(), []string{"yes"})
	if !ok {
		t.Fatal("expected accepted")
	}

	// Should fail - "no" is not accepted
	ok, _ = cb.Validate(NewFieldContext(), []string{"no"})
	if ok {
		t.Fatal("expected not accepted")
	}
}

func TestAcceptedIf(t *testing.T) {
	ctx := NewFieldContextWithData(map[string][]string{"tos": {"required"}})
	cb := AcceptedIf("tos", []string{"required"})

	ok, _ := cb.Validate(ctx, []string{"on"})
	if !ok {
		t.Fatal("expected pass")
	}

	ok, _ = cb.Validate(ctx, []string{"off"})
	if ok {
		t.Fatal("expected fail")
	}
}

func TestBooleanRule(t *testing.T) {
	cb := Boolean()

	if ok, _ := cb.Validate(NewFieldContext(), []string{"true", "0", "OFF"}); !ok {
		t.Fatal("expected pass")
	}

	if ok, _ := cb.Validate(NewFieldContext(), []string{"yep"}); ok {
		t.Fatal("expected fail")
	}
}

func TestDeclined(t *testing.T) {
	cb := Declined()

	if ok, _ := cb.Validate(NewFieldContext(), []string{"no"}); !ok {
		t.Fatal("expected pass")
	}

	if ok, _ := cb.Validate(NewFieldContext(), []string{"yes"}); ok {
		t.Fatal("expected fail")
	}
}

func TestDeclinedIf(t *testing.T) {
	ctx := NewFieldContextWithData(map[string][]string{"close": {"now"}})
	cb := DeclinedIf("close", "now")

	if ok, _ := cb.Validate(ctx, []string{"off"}); !ok {
		t.Fatal("expected pass")
	}

	if ok, _ := cb.Validate(ctx, []string{"on"}); ok {
		t.Fatal("expected fail")
	}
}
