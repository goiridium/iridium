package rules

import (
	"math"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/iridiumgo/iridium/core/context/ctxRules"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/i18n"
)

const EPSILON = 1e-9

// Numeric validates that each non-empty value is a valid number (integer or decimal).
// Uses strconv.ParseFloat to handle both whole numbers and decimals.
// Skips empty values.
func Numeric() *Rule {
	return &Rule{
		CurrentlyRequired: false,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, s := range value {
				if s == "" {
					continue
				}
				if _, err := strconv.ParseFloat(s, 64); err != nil {
					return false, w(i18n.T("validation.numeric"))
				}
			}
			return true, []string{}
		},
	}
}

// Decimal validates decimal format with max decimal places using REGEX.
func Decimals(maxDecimalPlaces int) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, v := range value {
				if v == "" {
					continue
				}
				if _, err := strconv.ParseFloat(v, 64); err != nil {
					return false, w(i18n.T("validation.numeric", maxDecimalPlaces))
				}

				if dot := strings.IndexByte(v, '.'); dot != -1 {
					if len(v)-dot-1 > maxDecimalPlaces {
						return false, w(i18n.T("validation.decimal", strconv.Itoa(maxDecimalPlaces)))
					}
				}
			}
			return true, nil
		},
	}
}

// Integer validates that each non-empty value is a valid whole number using strconv.ParseInt
func Integer() *Rule {
	return &Rule{
		CurrentlyRequired: false,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, s := range value {
				if s == "" {
					continue
				}
				if _, err := strconv.ParseInt(s, 10, 64); err != nil {
					return false, w(i18n.T("validation.integer"))
				}
			}
			return true, []string{}
		},
	}
}

// NumberBetween validates that each value lies within [min, max] inclusive.
// Skips empty values.
func NumberBetween(min, max float64) *Rule {
	return &Rule{
		CurrentlyRequired: false,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, s := range value {
				if s == "" {
					continue
				}
				n, err := strconv.ParseFloat(s, 64)
				if err != nil {
					return false, w(i18n.T("validation.numeric"))
				}
				if n < min || n > max {
					return false, w(i18n.T("validation.between_number", fmtFloat(min), fmtFloat(max)))
				}
			}
			return true, []string{}
		},
	}
}

// Digits validates that each value is exactly n numeric digits.
// Example: Digits(3) will validate that each value is exactly 3 digits long.
func Digits(n int) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, v := range value {
				if v == "" {
					continue
				}
				if utf8.RuneCountInString(v) != n {
					return false, w(i18n.T("validation.digits", n))
				}

				for _, r := range v {
					if !unicode.IsDigit(r) {
						return false, w(i18n.T("validation.digits", n))
					}
				}
			}
			return true, []string{}
		},
	}
}

// EqualsInteger validates that all non-empty values are exactly equal to target.
// Uses ParseInt for exact integer matching.
// Skips empty values.
func EqualsInteger(target int64) *Rule {
	return &Rule{
		CurrentlyRequired: false,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, s := range value {
				if s == "" {
					continue
				}
				n, err := strconv.ParseInt(s, 10, 64)
				if err != nil {
					return false, w(i18n.T("validation.numeric"))
				}
				if err != nil || n != target {
					return false, w(i18n.T("validation.equals_integer", strconv.FormatInt(target, 10)))
				}
			}
			return true, []string{}
		},
	}
}

// Equals validates that all non-empty float values are equal to target within epsilon tolerance.
// Skips empty values. Accepts an optional epsilon with default of EPSILON.
func Equals(target float64, epsilon ...float64) *Rule {
	e := EPSILON
	if len(epsilon) > 0 {
		e = epsilon[0]
	}
	return cmpFloatAll(
		func(n float64) bool {
			return math.Abs(n-target) <= e
		},
		i18n.T("validation.equals_float", fmtFloat(target)),
	)
}

// GreaterThan validates that all non-empty float values are strictly greater than threshold.
// Skips empty values.
func GreaterThan(threshold float64) *Rule {
	return cmpFloatAll(
		func(n float64) bool { return n > threshold },
		i18n.T("validation.greater_than", fmtFloat(threshold)),
	)
}

// GreaterThanOrEqual validates that all non-empty float values are >= threshold.
// Uses epsilon tolerance to handle floating-point precision (checks if n > threshold OR nearly equal).
// Skips empty values. Accepts an optional epsilon with default of EPSILON.
func GreaterThanOrEqual(threshold float64, epsilon ...float64) *Rule {
	e := EPSILON
	if len(epsilon) > 0 {
		e = epsilon[0]
	}
	return cmpFloatAll(
		func(n float64) bool {
			// Check if n > threshold OR nearly equal to threshold
			return n > threshold || math.Abs(n-threshold) <= e
		},
		i18n.T("validation.greater_than_or_equal", fmtFloat(threshold)),
	)
}

// LessThan validates that all non-empty float values are strictly less than threshold.
// Skips empty values.
func LessThan(threshold float64) *Rule {
	return cmpFloatAll(
		func(n float64) bool { return n < threshold },
		i18n.T("validation.less_than", fmtFloat(threshold)),
	)
}

// LessThanOrEqual validates that all non-empty float values are <= threshold.
// Uses epsilon tolerance to handle floating-point precision (checks if n < threshold OR nearly equal).
// Skips empty values. Accepts an optional epsilon with default of EPSILON.
func LessThanOrEqual(threshold float64, epsilon ...float64) *Rule {
	e := EPSILON
	if len(epsilon) > 0 {
		e = epsilon[0]
	}
	return cmpFloatAll(
		func(n float64) bool {
			return n < threshold || math.Abs(n-threshold) <= e
		},
		i18n.T("validation.less_than_or_equal", fmtFloat(threshold)),
	)
}

// --- Fn (dynamic) variants ---

// NumericFn runs Numeric only when the callback returns true.
func NumericFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, Numeric()) }

// IntegerFn runs Integer only when the callback returns true.
func IntegerFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, Integer()) }

// DecimalsFn is the dynamic variant of Decimals.
func DecimalsFn(fn func(ctx ctxRules.ICtxRule) (maxPlaces int, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			maxPlaces, run := fn(ctx)
			if !run {
				return true, []string{}
			}
			return Decimals(maxPlaces).ValidationCallback(ctx, value)
		},
	}
}

// NumberBetweenFn is the dynamic variant of NumberBetween.
func NumberBetweenFn(fn func(ctx ctxRules.ICtxRule) (min, max float64, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			min, max, run := fn(ctx)
			if !run {
				return true, []string{}
			}
			return NumberBetween(min, max).ValidationCallback(ctx, value)
		},
	}
}

// DigitsFn is the dynamic variant of Digits.
func DigitsFn(fn func(ctx ctxRules.ICtxRule) (n int, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			n, run := fn(ctx)
			if !run {
				return true, []string{}
			}
			return Digits(n).ValidationCallback(ctx, value)
		},
	}
}

// EqualsIntegerFn is the dynamic variant of EqualsInteger.
func EqualsIntegerFn(fn func(ctx ctxRules.ICtxRule) (target int64, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			target, run := fn(ctx)
			if !run {
				return true, []string{}
			}
			return EqualsInteger(target).ValidationCallback(ctx, value)
		},
	}
}

// EqualsFn is the dynamic variant of Equals (uses default epsilon).
func EqualsFn(fn func(ctx ctxRules.ICtxRule) (target float64, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			target, run := fn(ctx)
			if !run {
				return true, []string{}
			}
			return Equals(target).ValidationCallback(ctx, value)
		},
	}
}

// GreaterThanFn is the dynamic variant of GreaterThan.
func GreaterThanFn(fn func(ctx ctxRules.ICtxRule) (threshold float64, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			threshold, run := fn(ctx)
			if !run {
				return true, []string{}
			}
			return GreaterThan(threshold).ValidationCallback(ctx, value)
		},
	}
}

// GreaterThanOrEqualFn is the dynamic variant of GreaterThanOrEqual (uses default epsilon).
func GreaterThanOrEqualFn(fn func(ctx ctxRules.ICtxRule) (threshold float64, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			threshold, run := fn(ctx)
			if !run {
				return true, []string{}
			}
			return GreaterThanOrEqual(threshold).ValidationCallback(ctx, value)
		},
	}
}

// LessThanFn is the dynamic variant of LessThan.
func LessThanFn(fn func(ctx ctxRules.ICtxRule) (threshold float64, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			threshold, run := fn(ctx)
			if !run {
				return true, []string{}
			}
			return LessThan(threshold).ValidationCallback(ctx, value)
		},
	}
}

// LessThanOrEqualFn is the dynamic variant of LessThanOrEqual (uses default epsilon).
func LessThanOrEqualFn(fn func(ctx ctxRules.ICtxRule) (threshold float64, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			threshold, run := fn(ctx)
			if !run {
				return true, []string{}
			}
			return LessThanOrEqual(threshold).ValidationCallback(ctx, value)
		},
	}
}

// StepFn is the dynamic variant of Step: step size and run flag resolved per request.
func StepFn(fn func(ctx ctxRules.ICtxRule) (step float64, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			step, run := fn(ctx)
			if !run {
				return true, []string{}
			}
			return Step(step).ValidationCallback(ctx, value)
		},
	}
}

// Step validates that each non-empty value is a multiple of the given step.
func Step(step float64, epsilon ...float64) *Rule {
	e := EPSILON
	if len(epsilon) > 0 {
		e = epsilon[0]
	}

	return &Rule{
		CurrentlyRequired: false,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			if step <= 0 {
				logger.Error("Step must be greater than 0")
				return false, []string{}
			}

			for _, s := range value {
				if s == "" {
					continue
				}

				n, err := strconv.ParseFloat(s, 64)
				if err != nil {
					return false, w(i18n.T("validation.numeric"))
				}

				q := n / step
				if math.Abs(q-math.Round(q)) > e {
					return false, w(i18n.T("validation.step", fmtFloat(step)))
				}
			}

			return true, []string{}
		},
	}
}
