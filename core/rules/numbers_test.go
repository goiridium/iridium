package rules

import (
	"math"
	"testing"

	"github.com/goiridium/iridium/i18n"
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

// Digits took any Unicode digit, so a PIN or postcode typed in full-width
// (１２３, an East Asian keyboard's wide mode) or Arabic-Indic digits (١٢٣)
// passed and was stored in those characters, which later compare unequal to
// the same number in 0-9. Integer already refused them.
func TestDigitsTakesOnlyZeroToNine(t *testing.T) {
	ctx := NewFieldContext()
	for _, value := range []string{"１２３", "١٢٣", "۱۲۳", "१२३", "12３"} {
		if err := Digits(3).ValidationCallback(ctx, []string{value}); err == nil {
			t.Errorf("Digits(3) accepted %q", value)
		}
	}
	if err := Digits(3).ValidationCallback(ctx, []string{"007"}); err != nil {
		t.Errorf("Digits(3) refused 007: %v", err)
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

// A browser counts steps from the input's min, so a min of 5 and a step of
// 10 offers 5, 15, 25 and refuses 10 and 20.
func TestStepFrom_CountsFromTheBase(t *testing.T) {
	for _, value := range []string{"5", "15", "25", "-5", "0.5e1"} {
		if err := StepFrom(5, 10).ValidationCallback(nil, []string{value}); err != nil {
			t.Errorf("%s: %v; want it valid from 5 in steps of 10", value, err)
		}
	}
	for _, value := range []string{"10", "20", "0", "16"} {
		if err := StepFrom(5, 10).ValidationCallback(nil, []string{value}); err == nil {
			t.Errorf("%s passed; want it off the steps from 5", value)
		}
	}
	if err := StepFrom(0.5, 0.25).ValidationCallback(nil, []string{"1.25"}); err != nil {
		t.Errorf("1.25 from 0.5 in steps of 0.25: %v", err)
	}
}

// The step check divided in floating point and allowed 1e-9 of a step, but
// the division's own rounding error grows with the value: Step(0.01), a
// number input's default, refused amounts such as 1234567.89.
func TestStepAcceptsLargeMultiplesOfASmallStep(t *testing.T) {
	ctx := NewFieldContext()
	for _, tc := range []struct {
		base, step float64
		values     []string
	}{
		{0, 0.01, []string{"1234567.89", "12345678.91", "987654321.01", "4503599627.37", "0.07", "19.99", "-1234567.89", "1234567.890"}},
		{0, 0.1, []string{"123456789.3", "9007199254.7"}},
		{0.5, 0.01, []string{"1234567.89", "0.51"}},
		{0.25, 0.5, []string{"1234567.75", "0.75"}},
		{-0.03, 0.05, []string{"1234567.87", "0.02"}},
	} {
		for _, value := range tc.values {
			if err := StepFrom(tc.base, tc.step).ValidationCallback(ctx, []string{value}); err != nil {
				t.Errorf("StepFrom(%v, %v) refused %s: %v", tc.base, tc.step, value, err)
			}
		}
	}

	for _, tc := range []struct {
		base, step float64
		values     []string
	}{
		{0, 0.01, []string{"1234567.895", "0.015", "12345678.911", "0.001"}},
		{0.5, 0.01, []string{"1234567.895", "0.505"}},
		{0.25, 0.5, []string{"1234567.5", "1"}},
	} {
		for _, value := range tc.values {
			if err := StepFrom(tc.base, tc.step).ValidationCallback(ctx, []string{value}); err == nil {
				t.Errorf("StepFrom(%v, %v) accepted %s", tc.base, tc.step, value)
			}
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

// Decimals counted only the digits after a point, so a number written with
// an exponent had as many places as it liked: 1e-10 passed Decimals(2).
func TestDecimalsCountsPlacesAnExponentAdds(t *testing.T) {
	ctx := NewFieldContext()
	for _, value := range []string{"1e-10", "1.5E-3", "0.01e-1", "1e-99999999999999999999", "1e-9223372036854775808"} {
		if err := Decimals(2).ValidationCallback(ctx, []string{value}); err == nil {
			t.Errorf("Decimals(2) accepted %q", value)
		}
	}
	for _, value := range []string{"12.34", "-0.5", "1.5e1", "1234e-2", "1.25E+1", "7"} {
		if err := Decimals(2).ValidationCallback(ctx, []string{value}); err != nil {
			t.Errorf("Decimals(2) refused %q: %v", value, err)
		}
	}
}

// strconv.ParseFloat also reads Go's hexadecimal floats, so 0x1p4 (16)
// passed every number rule and reached the field, where a database or the
// model's own parser may read it differently. A browser's number input never
// sends one; its exponent form (1e3) stays valid.
func TestNumberRulesRejectHexadecimalFloats(t *testing.T) {
	ctx := NewFieldContext()
	rules := map[string]*Rule{
		"Numeric":         Numeric(),
		"NumberBetween":   NumberBetween(0, 100),
		"GreaterThan":     GreaterThan(0),
		"LessThanOrEqual": LessThanOrEqual(100),
		"Step":            Step(0.5),
	}
	for name, rule := range rules {
		for _, value := range []string{"0x1p4", "0X10P0", "0x1.8p1", "-0x1p-2"} {
			if err := rule.ValidationCallback(ctx, []string{value}); err == nil {
				t.Errorf("%s accepted %q", name, value)
			}
		}
		for _, value := range []string{"16", "1.5e1", "4E0"} {
			if err := rule.ValidationCallback(ctx, []string{value}); err != nil {
				t.Errorf("%s refused %q: %v", name, value, err)
			}
		}
	}
}

// An input with only a minimum checks against the largest float as its
// maximum, and the message named it: "Must be between 1 and 1797693...",
// 309 digits long.
func TestNumberBetweenNamesOnlyTheBoundsItHas(t *testing.T) {
	ctx := NewFieldContext()

	err := NumberBetween(1, math.MaxFloat64).ValidationCallback(ctx, []string{"0"})
	assertRuleMessage(t, err, i18n.T("validation.greater_than_or_equal", "1"))

	err = NumberBetween(-math.MaxFloat64, 10).ValidationCallback(ctx, []string{"11"})
	assertRuleMessage(t, err, i18n.T("validation.less_than_or_equal", "10"))

	err = NumberBetween(1, 10).ValidationCallback(ctx, []string{"11"})
	assertRuleMessage(t, err, i18n.T("validation.between_number", "1", "10"))
}
