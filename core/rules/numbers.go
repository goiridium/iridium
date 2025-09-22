package rules

import (
	"fmt"
	"math"
	"regexp"
	"strconv"

	"github.com/asosick/iridium/core/context"
)

// BetweenNumber validates that each non-empty string parses as float64
// and lies within [min, max] inclusive.
func BetweenNumber[Context context.CustomContext](min, max float64) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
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

// Decimal validates that each non-empty value matches a decimal format with
// up to maxDecimalPlaces digits after the decimal point.
func Decimal[Context context.CustomContext](maxDecimalPlaces int) ValidationCallback[Context] {
	rx := regexp.MustCompile(fmt.Sprintf(`^[+-]?\d+(?:\.(\d{1,%d}))?$`, maxDecimalPlaces))
	return regexAll[Context](rx, "Invalid decimal format")
}

// DifferentNumberField validates that each non-empty value is different from another field's first value.
// Comparison is string-based; if you need numeric comparison, parse both sides before comparing.
func DifferentNumberField[Context context.CustomContext](other string, get GetField[Context]) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
		ov, _ := get(ctx, other)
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
func Digits[Context context.CustomContext](n int) ValidationCallback[Context] {
	rx := regexp.MustCompile(fmt.Sprintf(`^\d{%d}$`, n))
	return regexAll[Context](rx, fmt.Sprintf("Must be exactly %d digits", n))
}

// DigitsBetween validates that each non-empty value has a digit length within [min, max].
func DigitsBetween[Context context.CustomContext](min, max int) ValidationCallback[Context] {
	rx := regexp.MustCompile(fmt.Sprintf(`^\d{%d,%d}$`, min, max))
	return regexAll[Context](rx, fmt.Sprintf("Must be %d to %d digits", min, max))
}

// GreaterThan validates that each non-empty numeric value is strictly greater than threshold.
func GreaterThan[Context context.CustomContext](threshold float64) ValidationCallback[Context] {
	return cmpFloatAll[Context](
		func(n float64) bool { return n > threshold }, fmt.Sprintf("Must be greater than %s", fmtFloat(threshold)),
	)
}

// GreaterThanOrEqual validates that each non-empty numeric value is >= threshold.
func GreaterThanOrEqual[Context context.CustomContext](threshold float64) ValidationCallback[Context] {
	return cmpFloatAll[Context](
		func(n float64) bool { return n >= threshold }, fmt.Sprintf("Must be at least %s", fmtFloat(threshold)),
	)
}

// IntegerRule validates that each non-empty value is an integer string (optional +/-, digits only).
func IntegerRule[Context context.CustomContext]() ValidationCallback[Context] {
	rx := regexp.MustCompile(`^[+-]?\d+$`)
	return regexAll[Context](rx, "Must be an integer")
}

// LessThan validates that each non-empty numeric value is strictly less than threshold.
func LessThan[Context context.CustomContext](threshold float64) ValidationCallback[Context] {
	return cmpFloatAll[Context](
		func(n float64) bool { return n < threshold }, fmt.Sprintf("Must be less than %s", fmtFloat(threshold)),
	)
}

// LessThanOrEqual validates that each non-empty numeric value is <= threshold.
func LessThanOrEqual[Context context.CustomContext](threshold float64) ValidationCallback[Context] {
	return cmpFloatAll[Context](
		func(n float64) bool { return n <= threshold }, fmt.Sprintf("Must be at most %s", fmtFloat(threshold)),
	)
}

// MaxNumber convenience comparator for <= max.
func MaxNumber[Context context.CustomContext](max float64) ValidationCallback[Context] {
	return LessThanOrEqual[Context](max)
}

// MaxDigits validates that each non-empty value contains at most n digits (0-9).
func MaxDigits[Context context.CustomContext](n int) ValidationCallback[Context] {
	rx := regexp.MustCompile(fmt.Sprintf(`^\d{0,%d}$`, n))
	return regexAll[Context](rx, fmt.Sprintf("Must have at most %d digits", n))
}

// MinNumber convenience comparator for >= min.
func MinNumber[Context context.CustomContext](min float64) ValidationCallback[Context] {
	return GreaterThanOrEqual[Context](min)
}

// MinDigits validates that each non-empty value contains at least n digits (0-9).
func MinDigits[Context context.CustomContext](n int) ValidationCallback[Context] {
	rx := regexp.MustCompile(fmt.Sprintf(`^\d{%d,}$`, n))
	return regexAll[Context](rx, fmt.Sprintf("Must have at least %d digits", n))
}

// MultipleOf validates that each non-empty numeric value is an exact multiple of k.
func MultipleOf[Context context.CustomContext](k float64) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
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

// Numeric validates that each non-empty value contains only digits (0-9).
func Numeric[Context context.CustomContext]() ValidationCallback[Context] {
	rx := regexp.MustCompile(`^[0-9]+$`)
	return func(ctx Context, value []string) (bool, string) {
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

// NumericRule is an alias for Numeric to keep API parity.
func NumericRule[Context context.CustomContext]() ValidationCallback[Context] {
	return Numeric[Context]()
}

// SameNumberField validates that each non-empty value equals the other field's first value (string equality).
func SameNumberField[Context context.CustomContext](other string, get GetField[Context]) ValidationCallback[Context] {
	return SameField[Context](other, get)
}

// SizeNumber validates that each non-empty numeric value equals an exact number (float comparison).
func SizeNumber[Context context.CustomContext](exact float64) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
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
