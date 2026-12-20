package rules

import (
	"testing"

	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxrules"
)

type TestStruct struct{}

func NewFieldContext() *ctxform.Field[TestStruct] {
	return &ctxform.Field[TestStruct]{
		GetFn: func(path string, validate bool) (string, error) {
			return "", nil
		},
		GetArrFn: func(path string, validate bool) ([]string, error) {
			return []string{}, nil
		},
	}
}

func NewFieldContextWithData(data map[string][]string) *ctxform.Field[TestStruct] {
	return &ctxform.Field[TestStruct]{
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
	err := cb.Validate(NewFieldContext().Rule(), []string{"yes"})
	if err != nil {
		t.Fatal("expected accepted")
	}

	// Should fail - "no" is not accepted
	err = cb.Validate(NewFieldContext().Rule(), []string{"no"})
	if err == nil {
		t.Fatal("expected not accepted")
	}
}

func TestBooleanRule(t *testing.T) {
	cb := Boolean()

	if err := cb.Validate(NewFieldContext().Rule(), []string{"true", "0", "OFF"}); err != nil {
		t.Fatal("expected pass")
	}

	if err := cb.Validate(NewFieldContext().Rule(), []string{"yep"}); err == nil {
		t.Fatal("expected fail")
	}
}

func TestDeclined(t *testing.T) {
	cb := Declined()

	if err := cb.Validate(NewFieldContext().Rule(), []string{"no"}); err != nil {
		t.Fatal("expected pass")
	}

	if err := cb.Validate(NewFieldContext().Rule(), []string{"yes"}); err == nil {
		t.Fatal("expected fail")
	}
}

// Accepted and Declined mark their field required, but they skipped an
// empty value, and a rule's requiredness only sets the field's marker: a
// consent field that must be accepted ("type YES", a radio) accepted nothing.
func TestAcceptedAndDeclinedRefuseAnEmptyValue(t *testing.T) {
	for name, rule := range map[string]*Rule{"Accepted": Accepted(), "Declined": Declined()} {
		for _, value := range [][]string{nil, {}, {""}, {"  "}} {
			if err := rule.Validate(NewFieldContext().Rule(), value); err == nil {
				t.Errorf("%s accepted %q", name, value)
			}
		}
	}
	for _, value := range []string{"yes", "on", "true", "1", " YES "} {
		if err := Accepted().Validate(NewFieldContext().Rule(), []string{value}); err != nil {
			t.Errorf("Accepted refused %q: %v", value, err)
		}
	}
	for _, value := range []string{"no", "off", "false", "0"} {
		if err := Declined().Validate(NewFieldContext().Rule(), []string{value}); err != nil {
			t.Errorf("Declined refused %q: %v", value, err)
		}
	}
	// A condition that is off still skips the rule.
	if err := AcceptedFn(func(ctxrules.ICtxRule) bool { return false }).Validate(NewFieldContext().Rule(), nil); err != nil {
		t.Errorf("AcceptedFn with its condition off refused an empty value: %v", err)
	}
}
