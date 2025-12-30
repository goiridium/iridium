package rules

import (
	"fmt"
	"math"
	"regexp"
	"strconv"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
)

// Numeric validates that each non-empty value contains only digits (0-9).
func Numeric[M core.Model]() ValidationCallback[M] {
	rx := regexp.MustCompile(`^[0-9]+$`)
	return func(ctx *ctxPage.FieldContext[M], value []string) (bool, string) {
		for _, v := range value {
			if v == "" {
				continue
			}
			if !rx.MatchString(v) {
				return false, "All values must contain only numbers"
			}
		}
		return true, ""
	}
}

// Decimal validates that each non-empty value matches a decimal format with
// up to maxDecimalPlaces digits after the decimal point.
func Decimal[M core.Model](maxDecimalPlaces int) ValidationCallback[M] {
	rx := regexp.MustCompile(fmt.Sprintf(`^[+-]?\d+(?:\.(\d{1,%d}))?$`, maxDecimalPlaces))
	return regexAll[M](rx, "Invalid decimal format")
}

// IntegerRule validates that each non-empty value is an integer string (optional +/-, digits only).
func IntegerRule[M core.Model]() ValidationCallback[M] {
	rx := regexp.MustCompile(`^[+-]?\d+$`)
	return regexAll[M](rx, "Must be an integer")
}

// BetweenNumber validates that each non-empty string parses as float64
// and lies within [min, max] inclusive.
func BetweenNumber[M core.Model](min, max float64) ValidationCallback[M] {
	return func(ctx *ctxPage.FieldContext[M], v []string) (bool, string) {
		for _, s := range v {
			if s == "" {
				continue
			}
			n, err := strconv.ParseFloat(s, 64)
			if err != nil || n < min || n > max {
				return false, "Must be between " + fmtFloat(min) + " and " + fmtFloat(max)
			}
		}
		return true, ""
	}
}

// DifferentNumberField validates that each non-empty value is different from another field's first value.
// Comparison is string-based; if you need numeric comparison, parse both sides before comparing.
func DifferentNumberField[M core.Model](other string) ValidationCallback[M] {
	return func(ctx *ctxPage.FieldContext[M], v []string) (bool, string) {
		ov, _ := ctx.GetArr(other)
		ref := ""
		if len(ov) > 0 {
			ref = ov[0]
		}
		for _, s := range v {
			if s == "" {
				continue
			}
			if s == ref {
				return false, "Must be different from " + other
			}
		}
		return true, ""
	}
}

// Digits validates that each non-empty value is exactly n numeric digits (0-9).
func Digits[M core.Model](n int) ValidationCallback[M] {
	rx := regexp.MustCompile(fmt.Sprintf(`^\d{%d}$`, n))
	return regexAll[M](rx, fmt.Sprintf("Must be exactly %d digits", n))
}

// DigitsBetween validates that each non-empty value has a digit length within [min, max].
func DigitsBetween[M core.Model](min, max int) ValidationCallback[M] {
	rx := regexp.MustCompile(fmt.Sprintf(`^\d{%d,%d}$`, min, max))
	return regexAll[M](rx, fmt.Sprintf("Must be %d to %d digits", min, max))
}

// GreaterThan validates that each non-empty numeric value is strictly greater than threshold.
func GreaterThan[M core.Model](threshold float64) ValidationCallback[M] {
	return cmpFloatAll[M](
		func(n float64) bool { return n > threshold }, fmt.Sprintf("Must be greater than %s", fmtFloat(threshold)),
	)
}

// GreaterThanOrEqual validates that each non-empty numeric value is >= threshold.
func GreaterThanOrEqual[M core.Model](threshold float64) ValidationCallback[M] {
	return cmpFloatAll[M](
		func(n float64) bool { return n >= threshold }, fmt.Sprintf("Must be at least %s", fmtFloat(threshold)),
	)
}

// LessThan validates that each non-empty numeric value is strictly less than threshold.
func LessThan[M core.Model](threshold float64) ValidationCallback[M] {
	return cmpFloatAll[M](
		func(n float64) bool { return n < threshold }, fmt.Sprintf("Must be less than %s", fmtFloat(threshold)),
	)
}

// LessThanOrEqual validates that each non-empty numeric value is <= threshold.
func LessThanOrEqual[M core.Model](threshold float64) ValidationCallback[M] {
	return cmpFloatAll[M](
		func(n float64) bool { return n <= threshold }, fmt.Sprintf("Must be at most %s", fmtFloat(threshold)),
	)
}

// MaxNumber convenience comparator for <= max.
func MaxNumber[M core.Model](max float64) ValidationCallback[M] {
	return LessThanOrEqual[M](max)
}

// MaxDigits validates that each non-empty value contains at most n digits (0-9).
func MaxDigits[M core.Model](n int) ValidationCallback[M] {
	rx := regexp.MustCompile(fmt.Sprintf(`^\d{0,%d}$`, n))
	return regexAll[M](rx, fmt.Sprintf("Must have at most %d digits", n))
}

// MinNumber convenience comparator for >= min.
func MinNumber[M core.Model](min float64) ValidationCallback[M] {
	return GreaterThanOrEqual[M](min)
}

// MinDigits validates that each non-empty value contains at least n digits (0-9).
func MinDigits[M core.Model](n int) ValidationCallback[M] {
	rx := regexp.MustCompile(fmt.Sprintf(`^\d{%d,}$`, n))
	return regexAll[M](rx, fmt.Sprintf("Must have at least %d digits", n))
}

// MultipleOf validates that each non-empty numeric value is an exact multiple of k.
func MultipleOf[M core.Model](k float64) ValidationCallback[M] {
	return func(ctx *ctxPage.FieldContext[M], v []string) (bool, string) {
		for _, s := range v {
			if s == "" {
				continue
			}
			n, err := strconv.ParseFloat(s, 64)
			if err != nil || math.Mod(n, k) != 0 {
				return false, fmt.Sprintf("Must be a multiple of %s", fmtFloat(k))
			}
		}
		return true, ""
	}
}

// SizeNumber validates that each non-empty numeric value equals an exact number (float comparison).
func SizeNumber[M core.Model](exact float64) ValidationCallback[M] {
	return func(ctx *ctxPage.FieldContext[M], v []string) (bool, string) {
		for _, s := range v {
			if s == "" {
				continue
			}
			n, err := strconv.ParseFloat(s, 64)
			if err != nil || n != exact {
				return false, fmt.Sprintf("Must be %s", fmtFloat(exact))
			}
		}
		return true, ""
	}
}
