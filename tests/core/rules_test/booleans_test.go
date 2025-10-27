package rules_test

import (
	"testing"

	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/rules"
)

type TestStruct struct{}

func NewFieldContext() *context.FieldContext[TestStruct] {
	return &context.FieldContext[TestStruct]{
		Data: make(map[string][]string),
		Get: func(path string) (string, error) {
			return "", nil
		},
		GetArr: func(path string) ([]string, error) {
			return []string{}, nil
		},
	}
}

func NewFieldContextWithData(data map[string][]string) *context.FieldContext[TestStruct] {
	return &context.FieldContext[TestStruct]{
		Data: data,
		Get: func(path string) (string, error) {
			if val, exists := data[path]; exists && len(val) > 0 {
				return val[0], nil
			}
			return "", nil
		},
		GetArr: func(path string) ([]string, error) {
			if val, exists := data[path]; exists {
				return val, nil
			}
			return []string{}, nil
		},
	}
}

func TestAccepted(t *testing.T) {
	cb := rules.Accepted[TestStruct]()

	// Should pass - "yes" is accepted
	ok, _ := cb(NewFieldContext(), []string{"yes"})
	if !ok {
		t.Fatal("expected accepted")
	}

	// Should fail - "no" is not accepted
	ok, _ = cb(NewFieldContext(), []string{"no"})
	if ok {
		t.Fatal("expected not accepted")
	}
}

func TestAcceptedIf(t *testing.T) {
	ctx := NewFieldContextWithData(map[string][]string{"tos": {"required"}})
	cb := rules.AcceptedIf[TestStruct]("tos", "required")

	ok, _ := cb(ctx, []string{"on"})
	if !ok {
		t.Fatal("expected pass")
	}

	ok, _ = cb(ctx, []string{"off"})
	if ok {
		t.Fatal("expected fail")
	}
}

func TestBooleanRule(t *testing.T) {
	cb := rules.Boolean[TestStruct]()

	if ok, _ := cb(NewFieldContext(), []string{"true", "0", "OFF"}); !ok {
		t.Fatal("expected pass")
	}

	if ok, _ := cb(NewFieldContext(), []string{"yep"}); ok {
		t.Fatal("expected fail")
	}
}

func TestDeclined(t *testing.T) {
	cb := rules.Declined[TestStruct]()

	if ok, _ := cb(NewFieldContext(), []string{"no"}); !ok {
		t.Fatal("expected pass")
	}

	if ok, _ := cb(NewFieldContext(), []string{"yes"}); ok {
		t.Fatal("expected fail")
	}
}

func TestDeclinedIf(t *testing.T) {
	ctx := NewFieldContextWithData(map[string][]string{"close": {"now"}})
	cb := rules.DeclinedIf[TestStruct]("close", "now")

	if ok, _ := cb(ctx, []string{"off"}); !ok {
		t.Fatal("expected pass")
	}

	if ok, _ := cb(ctx, []string{"on"}); ok {
		t.Fatal("expected fail")
	}
}
