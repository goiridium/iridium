package rules

import (
	"fmt"
	"math"
	"regexp"
	"strconv"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	"github.com/iridiumgo/iridium/i18n"
)

const EPSILON = 1e-9

// Numeric validates that each non-empty value is a valid number (integer or decimal).
// Uses strconv.ParseFloat to handle both whole numbers and decimals.
// Skips empty values.
func Numeric[M core.Model]() *Rule[M] {
	return &Rule[M]{
		DeterminesRequiredState: false,
		ValidationCallback: func(ctx *ctxPage.Field[M], v []string) (bool, string) {
			for _, s := range v {
				if s == "" {
					continue
				}
				if _, err := strconv.ParseFloat(s, 64); err != nil {
					return false, i18n.T("validation.numeric")
				}
			}
			return true, ""
		},
	}
}

// Decimal validates decimal format with max decimal places using REGEX.
func Decimals[M core.Model](maxDecimalPlaces int) *Rule[M] {
	rx := regexp.MustCompile(fmt.Sprintf(`^[+-]?\d+(?:\.(\d{1,%d}))?$`, maxDecimalPlaces))
	return regexAll[M](rx, i18n.T("validation.decimal", strconv.Itoa(maxDecimalPlaces)))
}

// Integer validates that each non-empty value is a valid whole number using strconv.ParseInt
func Integer[M core.Model]() *Rule[M] {
	return &Rule[M]{
		DeterminesRequiredState: false,
		ValidationCallback: func(ctx *ctxPage.Field[M], v []string) (bool, string) {
			for _, s := range v {
				if s == "" {
					continue
				}
				if _, err := strconv.ParseInt(s, 10, 64); err != nil {
					return false, i18n.T("validation.integer")
				}
			}
			return true, ""
		},
	}
}

// BetweenNumber validates that each value lies within [min, max] inclusive.
// Skips empty values.
func BetweenNumber[M core.Model](min, max float64) *Rule[M] {
	return &Rule[M]{
		DeterminesRequiredState: false,
		ValidationCallback: func(ctx *ctxPage.Field[M], v []string) (bool, string) {
			for _, s := range v {
				if s == "" {
					continue
				}
				n, err := strconv.ParseFloat(s, 64)
				if err != nil || n < min || n > max {
					return false, i18n.T("validation.between_number", fmtFloat(min), fmtFloat(max))
				}
			}
			return true, ""
		},
	}
}

// Digits validates that each value is exactly n numeric digits.
// Example: Digits(3) will validate that each value is exactly 3 digits long.
func Digits[M core.Model](n int) *Rule[M] {
	rx := regexp.MustCompile(fmt.Sprintf(`^\d{%d}$`, n))
	return regexAll[M](rx, i18n.T("validation.digits", strconv.Itoa(n)))
}

// EqualsInteger validates that all non-empty values are exactly equal to target.
// Uses ParseInt for exact integer matching.
// Skips empty values.
func EqualsInteger[M core.Model](target int64) *Rule[M] {
	return &Rule[M]{
		DeterminesRequiredState: false,
		ValidationCallback: func(ctx *ctxPage.Field[M], v []string) (bool, string) {
			for _, s := range v {
				if s == "" {
					continue
				}
				n, err := strconv.ParseInt(s, 10, 64)
				if err != nil || n != target {
					return false, i18n.T("validation.equals_integer", strconv.FormatInt(target, 10))
				}
			}
			return true, ""
		},
	}
}

// Equals validates that all non-empty float values are equal to target within epsilon tolerance.
// Skips empty values. Accepts an optional epsilon with default of EPSILON.
func Equals[M core.Model](target float64, epsilon ...float64) *Rule[M] {
	e := EPSILON
	if len(epsilon) > 0 {
		e = epsilon[0]
	}
	return cmpFloatAll[M](
		func(n float64) bool {
			return math.Abs(n-target) <= e
		},
		i18n.T("validation.equals_float", fmtFloat(target)),
	)
}

// GreaterThan validates that all non-empty float values are strictly greater than threshold.
// Skips empty values.
func GreaterThan[M core.Model](threshold float64) *Rule[M] {
	return cmpFloatAll[M](
		func(n float64) bool { return n > threshold },
		i18n.T("validation.greater_than", fmtFloat(threshold)),
	)
}

// GreaterThanOrEqual validates that all non-empty float values are >= threshold.
// Uses epsilon tolerance to handle floating-point precision (checks if n > threshold OR nearly equal).
// Skips empty values. Accepts an optional epsilon with default of EPSILON.
func GreaterThanOrEqual[M core.Model](threshold float64, epsilon ...float64) *Rule[M] {
	e := EPSILON
	if len(epsilon) > 0 {
		e = epsilon[0]
	}
	return cmpFloatAll[M](
		func(n float64) bool {
			// Check if n > threshold OR nearly equal to threshold
			return n > threshold || math.Abs(n-threshold) <= e
		},
		i18n.T("validation.greater_than_or_equal", fmtFloat(threshold)),
	)
}

// LessThan validates that all non-empty float values are strictly less than threshold.
// Skips empty values.
func LessThan[M core.Model](threshold float64) *Rule[M] {
	return cmpFloatAll[M](
		func(n float64) bool { return n < threshold },
		i18n.T("validation.less_than", fmtFloat(threshold)),
	)
}

// LessThanOrEqual validates that all non-empty float values are <= threshold.
// Uses epsilon tolerance to handle floating-point precision (checks if n < threshold OR nearly equal).
// Skips empty values. Accepts an optional epsilon with default of EPSILON.
func LessThanOrEqual[M core.Model](threshold float64, epsilon ...float64) *Rule[M] {
	e := EPSILON
	if len(epsilon) > 0 {
		e = epsilon[0]
	}
	return cmpFloatAll[M](
		func(n float64) bool {
			return n < threshold || math.Abs(n-threshold) <= e
		},
		i18n.T("validation.less_than_or_equal", fmtFloat(threshold)),
	)
}
