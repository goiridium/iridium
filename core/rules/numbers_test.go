package rules

import (
	"testing"
)

func TestNumericBasics(t *testing.T) {
	ctx := NewFieldContext()

	if err := NumberBetween(1.5, 3.5).ValidationCallback(ctx, []string{"2"}); err != nil {
		t.Fatal("NumberBetween failed")
	}

	if err := Decimals(2).ValidationCallback(ctx, []string{"1.23"}); err != nil {
		t.Fatal("Decimals pass failed")
	}

	if err := Decimals(2).ValidationCallback(ctx, []string{"1.234"}); err == nil {
		t.Fatal("Decimals should have failed")
	}

	if err := Integer().ValidationCallback(ctx, []string{"-10"}); err != nil {
		t.Fatal("Integer failed")
	}
}

func TestDigits(t *testing.T) {
	ctx := NewFieldContext()

	if err := Digits(3).ValidationCallback(ctx, []string{"123"}); err != nil {
		t.Fatal("Digits(3) failed")
	}

	if err := Digits(3).ValidationCallback(ctx, []string{"12"}); err == nil {
		t.Fatal("Digits(3) should have failed for 2 digits")
	}
}

func TestComparators(t *testing.T) {
	ctx := NewFieldContext()

	if err := GreaterThan(5).ValidationCallback(ctx, []string{"6"}); err != nil {
		t.Fatal("gt failed")
	}

	if err := GreaterThanOrEqual(5).ValidationCallback(ctx, []string{"5"}); err != nil {
		t.Fatal("gte failed")
	}

	if err := LessThan(5).ValidationCallback(ctx, []string{"4"}); err != nil {
		t.Fatal("lt failed")
	}

	if err := LessThanOrEqual(5).ValidationCallback(ctx, []string{"5"}); err != nil {
		t.Fatal("lte failed")
	}
}

func TestEqualityAndSteps(t *testing.T) {
	ctx := NewFieldContext()

	if err := EqualsInteger(42).ValidationCallback(ctx, []string{"42"}); err != nil {
		t.Fatal("EqualsInteger failed")
	}

	if err := Equals(3.14).ValidationCallback(ctx, []string{"3.14"}); err != nil {
		t.Fatal("Equals float failed")
	}

	if err := Step(0.5).ValidationCallback(ctx, []string{"1.5"}); err != nil {
		t.Fatal("Step(0.5) failed for 1.5")
	}

	if err := Step(0.5).ValidationCallback(ctx, []string{"1.2"}); err == nil {
		t.Fatal("Step(0.5) should have failed for 1.2")
	}
}

func TestNumericEdgeCases(t *testing.T) {
	ctx := NewFieldContext()
	rule := Numeric()

	if err := rule.ValidationCallback(ctx, []string{"123456"}); err != nil {
		t.Fatal("Numeric failed simple digits")
	}

	if err := rule.ValidationCallback(ctx, []string{"12.34"}); err != nil {
		t.Fatal("Numeric failed decimal string")
	}

	if err := rule.ValidationCallback(ctx, []string{"abc"}); err == nil {
		t.Fatal("Numeric passed alphabet")
	}

	if err := rule.ValidationCallback(ctx, []string{""}); err != nil {
		t.Fatal("Numeric failed empty skip")
	}
}

func TestInteger(t *testing.T) {
	ctx := NewFieldContext()
	rule := Integer()

	if err := rule.ValidationCallback(ctx, []string{"123"}); err != nil {
		t.Error("Integer failed positive")
	}

	if err := rule.ValidationCallback(ctx, []string{"-123"}); err != nil {
		t.Error("Integer failed negative")
	}

	if err := rule.ValidationCallback(ctx, []string{"12.34"}); err == nil {
		t.Error("Integer passed decimal")
	}
}

func TestStep_ValidFloatingPointCases(t *testing.T) {
	tests := map[float64][]string{
		0.1:   []string{"0.1", "0.2", "0.3", "0.4", "1", "1203.3"},
		1:     []string{"1", "1203"},
		10.25: []string{"10.25", "20.50"},
		2:     []string{"-2", "-40"},
	}

	for step, vals := range tests {
		err := Step(step).ValidationCallback(nil, vals)
		if err != nil {
			t.Fatalf("expected %s to be valid for step %f", vals, step)
		}
	}
}

func TestStep_InValidFloatingPointCases(t *testing.T) {
	tests := map[float64][]string{
		0.1: []string{"0.01", "0.1"}, // One is wrong
		2:   []string{"3", "333"},
	}

	for step, vals := range tests {
		err := Step(step).ValidationCallback(nil, vals)
		if err == nil {
			t.Fatalf("expected %s to be invalid for step %f", vals, step)
		}
	}
}

// strconv.ParseFloat accepts "NaN" and "Inf". NaN compares false against
// every bound, so NumberBetween used to accept it, and Numeric/Decimals/Step
// treated NaN and ±Inf as valid numbers that then failed (or were stored)
// downstream. Non-finite values are not user numbers.
func TestNumberRulesRejectNonFiniteValues(t *testing.T) {
	ctx := NewFieldContext()
	rules := map[string]*Rule{
		"Numeric":         Numeric(),
		"Decimals":        Decimals(2),
		"NumberBetween":   NumberBetween(0, 100),
		"GreaterThan":     GreaterThan(0),
		"LessThanOrEqual": LessThanOrEqual(100),
		"Step":            Step(0.5),
	}
	for name, rule := range rules {
		for _, value := range []string{"NaN", "nan", "Inf", "+Inf", "-Inf", "infinity"} {
			if err := rule.ValidationCallback(ctx, []string{value}); err == nil {
				t.Errorf("%s accepted %q", name, value)
			}
		}
		if err := rule.ValidationCallback(ctx, []string{"50"}); err != nil {
			t.Errorf("%s rejected a valid number: %v", name, err)
		}
	}
}
