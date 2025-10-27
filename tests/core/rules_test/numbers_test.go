package rules_test

import (
	"testing"

	"github.com/iridiumgo/iridium/core/rules"
)

func TestBetweenNumberAndDecimal(t *testing.T) {
	ctx := NewFieldContext()

	if ok, _ := rules.BetweenNumber[TestStruct](1.5, 3.5)(ctx, []string{"2"}); !ok {
		t.Fatal("between number pass")
	}
	if ok, _ := rules.Decimal[TestStruct](2)(ctx, []string{"1.23"}); !ok {
		t.Fatal("decimal pass")
	}
	if ok, _ := rules.Decimal[TestStruct](2)(ctx, []string{"1.234"}); ok {
		t.Fatal("decimal fail expected")
	}
}

func TestDigitsFamily(t *testing.T) {
	ctx := NewFieldContext()

	if ok, _ := rules.Digits[TestStruct](3)(ctx, []string{"123"}); !ok {
		t.Fatal("digits pass")
	}
	if ok, _ := rules.DigitsBetween[TestStruct](2, 4)(ctx, []string{"1234"}); !ok {
		t.Fatal("digitsBetween pass")
	}
}

func TestComparators(t *testing.T) {
	ctx := NewFieldContext()

	if ok, _ := rules.GreaterThan[TestStruct](5)(ctx, []string{"6"}); !ok {
		t.Fatal("gt pass")
	}
	if ok, _ := rules.GreaterThanOrEqual[TestStruct](5)(ctx, []string{"5"}); !ok {
		t.Fatal("gte pass")
	}
	if ok, _ := rules.LessThan[TestStruct](5)(ctx, []string{"4"}); !ok {
		t.Fatal("lt pass")
	}
	if ok, _ := rules.LessThanOrEqual[TestStruct](5)(ctx, []string{"5"}); !ok {
		t.Fatal("lte pass")
	}
	if ok, _ := rules.MaxNumber[TestStruct](10)(ctx, []string{"9"}); !ok {
		t.Fatal("max number pass")
	}
	if ok, _ := rules.MinNumber[TestStruct](3)(ctx, []string{"3"}); !ok {
		t.Fatal("min number pass")
	}
}

func TestDigitsLimitsAndKinds(t *testing.T) {
	ctx := NewFieldContext()

	if ok, _ := rules.MaxDigits[TestStruct](3)(ctx, []string{"123"}); !ok {
		t.Fatal("max digits pass")
	}
	if ok, _ := rules.MinDigits[TestStruct](2)(ctx, []string{"12"}); !ok {
		t.Fatal("min digits pass")
	}
	if ok, _ := rules.IntegerRule[TestStruct]()(ctx, []string{"-10"}); !ok {
		t.Fatal("integer pass")
	}
	if ok, _ := rules.MultipleOf[TestStruct](2)(ctx, []string{"6"}); !ok {
		t.Fatal("multipleOf pass")
	}
	if ok, _ := rules.Numeric[TestStruct]()(ctx, []string{"123"}); !ok {
		t.Fatal("numeric pass")
	}
	if ok, _ := rules.SizeNumber[TestStruct](7)(ctx, []string{"7"}); !ok {
		t.Fatal("size number pass")
	}
}

func TestNumeric(t *testing.T) {
	ctx := NewFieldContext()
	cb := rules.Numeric[TestStruct]()

	// Should pass - only digits
	if ok, _ := cb(ctx, []string{"123456"}); !ok {
		t.Fatal("expected pass with numeric string")
	}

	// Should fail - contains non-digits
	if ok, _ := cb(ctx, []string{"12.34"}); ok {
		t.Fatal("expected fail with decimal point")
	}

	if ok, _ := cb(ctx, []string{"abc"}); ok {
		t.Fatal("expected fail with letters")
	}

	// Should pass - empty values skipped
	if ok, _ := cb(ctx, []string{"123", "", "456"}); !ok {
		t.Fatal("expected pass with empty values")
	}
}

func TestDecimal(t *testing.T) {
	ctx := NewFieldContext()
	cb := rules.Decimal[TestStruct](2)

	// Should pass - valid decimals
	if ok, _ := cb(ctx, []string{"1.23"}); !ok {
		t.Fatal("expected pass with 2 decimal places")
	}

	if ok, _ := cb(ctx, []string{"1.2"}); !ok {
		t.Fatal("expected pass with 1 decimal place")
	}

	if ok, _ := cb(ctx, []string{"123"}); !ok {
		t.Fatal("expected pass with no decimal places")
	}

	// Should fail - too many decimal places
	if ok, _ := cb(ctx, []string{"1.234"}); ok {
		t.Fatal("expected fail with 3 decimal places")
	}
}

func TestIntegerRule(t *testing.T) {
	ctx := NewFieldContext()
	cb := rules.IntegerRule[TestStruct]()

	// Should pass - valid integers
	if ok, _ := cb(ctx, []string{"123"}); !ok {
		t.Fatal("expected pass with positive integer")
	}

	if ok, _ := cb(ctx, []string{"-123"}); !ok {
		t.Fatal("expected pass with negative integer")
	}

	if ok, _ := cb(ctx, []string{"+123"}); !ok {
		t.Fatal("expected pass with explicit positive sign")
	}

	// Should fail - not an integer
	if ok, _ := cb(ctx, []string{"12.34"}); ok {
		t.Fatal("expected fail with decimal")
	}
}

func TestBetweenNumber(t *testing.T) {
	ctx := NewFieldContext()
	cb := rules.BetweenNumber[TestStruct](1.5, 3.5)

	// Should pass - within range
	if ok, _ := cb(ctx, []string{"2"}); !ok {
		t.Fatal("expected pass with value in range")
	}

	if ok, _ := cb(ctx, []string{"1.5"}); !ok {
		t.Fatal("expected pass with min value")
	}

	if ok, _ := cb(ctx, []string{"3.5"}); !ok {
		t.Fatal("expected pass with max value")
	}

	// Should fail - out of range
	if ok, _ := cb(ctx, []string{"1"}); ok {
		t.Fatal("expected fail below min")
	}

	if ok, _ := cb(ctx, []string{"4"}); ok {
		t.Fatal("expected fail above max")
	}
}

func TestDifferentNumberField(t *testing.T) {
	ctxWithNumber := NewFieldContextWithData(map[string][]string{"other_number": {"42"}})
	cb := rules.DifferentNumberField[TestStruct]("other_number")

	// Should pass - different values
	if ok, _ := cb(ctxWithNumber, []string{"43"}); !ok {
		t.Fatal("expected pass with different value")
	}

	// Should fail - same value
	if ok, _ := cb(ctxWithNumber, []string{"42"}); ok {
		t.Fatal("expected fail with same value")
	}
}

func TestDigits(t *testing.T) {
	ctx := NewFieldContext()
	cb := rules.Digits[TestStruct](3)

	// Should pass - exactly 3 digits
	if ok, _ := cb(ctx, []string{"123"}); !ok {
		t.Fatal("expected pass with exactly 3 digits")
	}

	// Should fail - wrong number of digits
	if ok, _ := cb(ctx, []string{"12"}); ok {
		t.Fatal("expected fail with 2 digits")
	}

	if ok, _ := cb(ctx, []string{"1234"}); ok {
		t.Fatal("expected fail with 4 digits")
	}
}

func TestDigitsBetween(t *testing.T) {
	ctx := NewFieldContext()
	cb := rules.DigitsBetween[TestStruct](2, 4)

	// Should pass - within range
	if ok, _ := cb(ctx, []string{"12"}); !ok {
		t.Fatal("expected pass with 2 digits")
	}

	if ok, _ := cb(ctx, []string{"123"}); !ok {
		t.Fatal("expected pass with 3 digits")
	}

	if ok, _ := cb(ctx, []string{"1234"}); !ok {
		t.Fatal("expected pass with 4 digits")
	}

	// Should fail - out of range
	if ok, _ := cb(ctx, []string{"1"}); ok {
		t.Fatal("expected fail with 1 digit")
	}

	if ok, _ := cb(ctx, []string{"12345"}); ok {
		t.Fatal("expected fail with 5 digits")
	}
}

func TestGreaterThan(t *testing.T) {
	ctx := NewFieldContext()
	cb := rules.GreaterThan[TestStruct](5)

	// Should pass
	if ok, _ := cb(ctx, []string{"6"}); !ok {
		t.Fatal("expected pass with value > 5")
	}

	// Should fail
	if ok, _ := cb(ctx, []string{"5"}); ok {
		t.Fatal("expected fail with value = 5")
	}

	if ok, _ := cb(ctx, []string{"4"}); ok {
		t.Fatal("expected fail with value < 5")
	}
}

func TestGreaterThanOrEqual(t *testing.T) {
	ctx := NewFieldContext()
	cb := rules.GreaterThanOrEqual[TestStruct](5)

	// Should pass
	if ok, _ := cb(ctx, []string{"6"}); !ok {
		t.Fatal("expected pass with value > 5")
	}

	if ok, _ := cb(ctx, []string{"5"}); !ok {
		t.Fatal("expected pass with value = 5")
	}

	// Should fail
	if ok, _ := cb(ctx, []string{"4"}); ok {
		t.Fatal("expected fail with value < 5")
	}
}

func TestLessThan(t *testing.T) {
	ctx := NewFieldContext()
	cb := rules.LessThan[TestStruct](5)

	// Should pass
	if ok, _ := cb(ctx, []string{"4"}); !ok {
		t.Fatal("expected pass with value < 5")
	}

	// Should fail
	if ok, _ := cb(ctx, []string{"5"}); ok {
		t.Fatal("expected fail with value = 5")
	}

	if ok, _ := cb(ctx, []string{"6"}); ok {
		t.Fatal("expected fail with value > 5")
	}
}

func TestLessThanOrEqual(t *testing.T) {
	ctx := NewFieldContext()
	cb := rules.LessThanOrEqual[TestStruct](5)

	// Should pass
	if ok, _ := cb(ctx, []string{"4"}); !ok {
		t.Fatal("expected pass with value < 5")
	}

	if ok, _ := cb(ctx, []string{"5"}); !ok {
		t.Fatal("expected pass with value = 5")
	}

	// Should fail
	if ok, _ := cb(ctx, []string{"6"}); ok {
		t.Fatal("expected fail with value > 5")
	}
}

func TestMaxDigits(t *testing.T) {
	ctx := NewFieldContext()
	cb := rules.MaxDigits[TestStruct](3)

	// Should pass
	if ok, _ := cb(ctx, []string{"123"}); !ok {
		t.Fatal("expected pass with 3 digits")
	}

	if ok, _ := cb(ctx, []string{"12"}); !ok {
		t.Fatal("expected pass with 2 digits")
	}

	// Should fail
	if ok, _ := cb(ctx, []string{"1234"}); ok {
		t.Fatal("expected fail with 4 digits")
	}
}

func TestMinDigits(t *testing.T) {
	ctx := NewFieldContext()
	cb := rules.MinDigits[TestStruct](2)

	// Should pass
	if ok, _ := cb(ctx, []string{"12"}); !ok {
		t.Fatal("expected pass with 2 digits")
	}

	if ok, _ := cb(ctx, []string{"123"}); !ok {
		t.Fatal("expected pass with 3 digits")
	}

	// Should fail
	if ok, _ := cb(ctx, []string{"1"}); ok {
		t.Fatal("expected fail with 1 digit")
	}
}

func TestMultipleOf(t *testing.T) {
	ctx := NewFieldContext()
	cb := rules.MultipleOf[TestStruct](2)

	// Should pass - multiples of 2
	if ok, _ := cb(ctx, []string{"6"}); !ok {
		t.Fatal("expected pass with 6")
	}

	if ok, _ := cb(ctx, []string{"0"}); !ok {
		t.Fatal("expected pass with 0")
	}

	// Should fail - not a multiple of 2
	if ok, _ := cb(ctx, []string{"5"}); ok {
		t.Fatal("expected fail with 5")
	}
}

func TestSizeNumber(t *testing.T) {
	ctx := NewFieldContext()
	cb := rules.SizeNumber[TestStruct](7)

	// Should pass - exact value
	if ok, _ := cb(ctx, []string{"7"}); !ok {
		t.Fatal("expected pass with exact value 7")
	}

	if ok, _ := cb(ctx, []string{"7.0"}); !ok {
		t.Fatal("expected pass with 7.0")
	}

	// Should fail - different value
	if ok, _ := cb(ctx, []string{"7.1"}); ok {
		t.Fatal("expected fail with 7.1")
	}

	if ok, _ := cb(ctx, []string{"6"}); ok {
		t.Fatal("expected fail with 6")
	}
}
