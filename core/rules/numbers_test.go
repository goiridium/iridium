package rules

import (
	"testing"
)

func TestNumericBasics(t *testing.T) {
	ctx := NewFieldContext()

	if ok, _ := NumberBetween(1.5, 3.5).ValidationCallback(ctx, []string{"2"}); !ok {
		t.Fatal("NumberBetween failed")
	}

	if ok, _ := Decimals(2).ValidationCallback(ctx, []string{"1.23"}); !ok {
		t.Fatal("Decimals pass failed")
	}

	if ok, _ := Decimals(2).ValidationCallback(ctx, []string{"1.234"}); ok {
		t.Fatal("Decimals should have failed")
	}

	if ok, _ := Integer().ValidationCallback(ctx, []string{"-10"}); !ok {
		t.Fatal("Integer failed")
	}
}

func TestDigits(t *testing.T) {
	ctx := NewFieldContext()

	if ok, _ := Digits(3).ValidationCallback(ctx, []string{"123"}); !ok {
		t.Fatal("Digits(3) failed")
	}

	if ok, _ := Digits(3).ValidationCallback(ctx, []string{"12"}); ok {
		t.Fatal("Digits(3) should have failed for 2 digits")
	}
}

func TestComparators(t *testing.T) {
	ctx := NewFieldContext()

	if ok, _ := GreaterThan(5).ValidationCallback(ctx, []string{"6"}); !ok {
		t.Fatal("gt failed")
	}

	if ok, _ := GreaterThanOrEqual(5).ValidationCallback(ctx, []string{"5"}); !ok {
		t.Fatal("gte failed")
	}

	if ok, _ := LessThan(5).ValidationCallback(ctx, []string{"4"}); !ok {
		t.Fatal("lt failed")
	}

	if ok, _ := LessThanOrEqual(5).ValidationCallback(ctx, []string{"5"}); !ok {
		t.Fatal("lte failed")
	}
}

func TestEqualityAndSteps(t *testing.T) {
	ctx := NewFieldContext()

	if ok, _ := EqualsInteger(42).ValidationCallback(ctx, []string{"42"}); !ok {
		t.Fatal("EqualsInteger failed")
	}

	if ok, _ := Equals(3.14).ValidationCallback(ctx, []string{"3.14"}); !ok {
		t.Fatal("Equals float failed")
	}

	if ok, _ := Step(0.5).ValidationCallback(ctx, []string{"1.5"}); !ok {
		t.Fatal("Step(0.5) failed for 1.5")
	}

	if ok, _ := Step(0.5).ValidationCallback(ctx, []string{"1.2"}); ok {
		t.Fatal("Step(0.5) should have failed for 1.2")
	}
}

func TestNumericEdgeCases(t *testing.T) {
	ctx := NewFieldContext()
	rule := Numeric()

	if ok, _ := rule.ValidationCallback(ctx, []string{"123456"}); !ok {
		t.Fatal("Numeric failed simple digits")
	}

	if ok, _ := rule.ValidationCallback(ctx, []string{"12.34"}); !ok {
		t.Fatal("Numeric failed decimal string")
	}

	if ok, _ := rule.ValidationCallback(ctx, []string{"abc"}); ok {
		t.Fatal("Numeric passed alphabet")
	}

	if ok, _ := rule.ValidationCallback(ctx, []string{""}); !ok {
		t.Fatal("Numeric failed empty skip")
	}
}

func TestInteger(t *testing.T) {
	ctx := NewFieldContext()
	rule := Integer()

	if ok, _ := rule.ValidationCallback(ctx, []string{"123"}); !ok {
		t.Error("Integer failed positive")
	}

	if ok, _ := rule.ValidationCallback(ctx, []string{"-123"}); !ok {
		t.Error("Integer failed negative")
	}

	if ok, _ := rule.ValidationCallback(ctx, []string{"12.34"}); ok {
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
		ok, _ := Step(step).ValidationCallback(nil, vals)
		if !ok {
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
		ok, _ := Step(step).ValidationCallback(nil, vals)
		if ok {
			t.Fatalf("expected %s to be invalid for step %f", vals, step)
		}
	}
}
