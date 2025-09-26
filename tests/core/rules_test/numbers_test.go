package rules_test

import (
	"testing"

	"github.com/iridiumgo/iridium/core/rules"
)

func TestBetweenNumberAndDecimal(t *testing.T) {
	if ok, _ := rules.BetweenNumber[*testCtx](1.5, 3.5)(&testCtx{}, []string{"2"}); !ok {
		t.Fatal("between number pass")
	}
	if ok, _ := rules.Decimal[*testCtx](2)(&testCtx{}, []string{"1.23"}); !ok {
		t.Fatal("decimal pass")
	}
	if ok, _ := rules.Decimal[*testCtx](2)(&testCtx{}, []string{"1.234"}); ok {
		t.Fatal("decimal fail expected")
	}
}

func TestDigitsFamily(t *testing.T) {
	if ok, _ := rules.Digits[*testCtx](3)(&testCtx{}, []string{"123"}); !ok {
		t.Fatal("digits pass")
	}
	if ok, _ := rules.DigitsBetween[*testCtx](2, 4)(&testCtx{}, []string{"1234"}); !ok {
		t.Fatal("digitsBetween pass")
	}
}

func TestComparators(t *testing.T) {
	if ok, _ := rules.GreaterThan[*testCtx](5)(&testCtx{}, []string{"6"}); !ok {
		t.Fatal("gt pass")
	}
	if ok, _ := rules.GreaterThanOrEqual[*testCtx](5)(&testCtx{}, []string{"5"}); !ok {
		t.Fatal("gte pass")
	}
	if ok, _ := rules.LessThan[*testCtx](5)(&testCtx{}, []string{"4"}); !ok {
		t.Fatal("lt pass")
	}
	if ok, _ := rules.LessThanOrEqual[*testCtx](5)(&testCtx{}, []string{"5"}); !ok {
		t.Fatal("lte pass")
	}
	if ok, _ := rules.MaxNumber[*testCtx](10)(&testCtx{}, []string{"9"}); !ok {
		t.Fatal("max number pass")
	}
	if ok, _ := rules.MinNumber[*testCtx](3)(&testCtx{}, []string{"3"}); !ok {
		t.Fatal("min number pass")
	}
}

func TestDigitsLimitsAndKinds(t *testing.T) {
	if ok, _ := rules.MaxDigits[*testCtx](3)(&testCtx{}, []string{"123"}); !ok {
		t.Fatal("max digits pass")
	}
	if ok, _ := rules.MinDigits[*testCtx](2)(&testCtx{}, []string{"12"}); !ok {
		t.Fatal("min digits pass")
	}
	if ok, _ := rules.IntegerRule[*testCtx]()(&testCtx{}, []string{"-10"}); !ok {
		t.Fatal("integer pass")
	}
	if ok, _ := rules.MultipleOf[*testCtx](2)(&testCtx{}, []string{"6"}); !ok {
		t.Fatal("multipleOf pass")
	}
	if ok, _ := rules.NumericRule[*testCtx]()(&testCtx{}, []string{"123"}); !ok {
		t.Fatal("numeric pass")
	}
	if ok, _ := rules.SizeNumber[*testCtx](7)(&testCtx{}, []string{"7"}); !ok {
		t.Fatal("size number pass")
	}
}
