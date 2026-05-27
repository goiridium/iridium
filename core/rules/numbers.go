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

// Numeric fails if any non-empty value cannot be parsed as an integer or decimal number.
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

// NumericFn runs Numeric only when the callback returns true.
func NumericFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, Numeric()) }

// Integer fails if any non-empty value cannot be parsed as a whole number.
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

// IntegerFn runs Integer only when the callback returns true.
func IntegerFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, Integer()) }

// Decimals fails if any non-empty value is not a valid number or has more than maxDecimalPlaces decimal digits.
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

// DecimalsFn is the dynamic variant of Decimals; resolves the max decimal places per request.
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

// NumberBetween fails if any non-empty value, parsed as a float, is outside [min, max].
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

// NumberBetweenFn is the dynamic variant of NumberBetween; resolves min and max per request.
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

// Digits fails if any non-empty value is not exactly n numeric digits long.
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

// DigitsFn is the dynamic variant of Digits; resolves the required digit count per request.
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

// EqualsInteger fails if any non-empty value does not equal target as an integer.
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

// EqualsIntegerFn is the dynamic variant of EqualsInteger; resolves the target per request.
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

// Equals fails if any non-empty float value differs from target by more than epsilon (default 1e-9).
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

// EqualsFn is the dynamic variant of Equals (uses default epsilon); resolves the target per request.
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

// GreaterThan fails if any non-empty float value is not strictly greater than threshold.
func GreaterThan(threshold float64) *Rule {
	return cmpFloatAll(
		func(n float64) bool { return n > threshold },
		i18n.T("validation.greater_than", fmtFloat(threshold)),
	)
}

// GreaterThanFn is the dynamic variant of GreaterThan; resolves the threshold per request.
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

// GreaterThanOrEqual fails if any non-empty float value is less than threshold (with epsilon tolerance).
func GreaterThanOrEqual(threshold float64, epsilon ...float64) *Rule {
	e := EPSILON
	if len(epsilon) > 0 {
		e = epsilon[0]
	}
	return cmpFloatAll(
		func(n float64) bool {
			return n > threshold || math.Abs(n-threshold) <= e
		},
		i18n.T("validation.greater_than_or_equal", fmtFloat(threshold)),
	)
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

// LessThan fails if any non-empty float value is not strictly less than threshold.
func LessThan(threshold float64) *Rule {
	return cmpFloatAll(
		func(n float64) bool { return n < threshold },
		i18n.T("validation.less_than", fmtFloat(threshold)),
	)
}

// LessThanFn is the dynamic variant of LessThan; resolves the threshold per request.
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

// LessThanOrEqual fails if any non-empty float value exceeds threshold (with epsilon tolerance).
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

// Step fails if any non-empty value is not a multiple of step.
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

// StepFn is the dynamic variant of Step; resolves the step size per request.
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
