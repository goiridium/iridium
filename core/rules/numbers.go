package rules

import (
	"math"
	"math/big"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/goiridium/iridium/core/context/ctxrules"
)

const EPSILON = 1e-9

// Numeric fails if any non-empty value cannot be parsed as an integer or decimal number.
func Numeric() *Rule {
	return &Rule{
		CurrentlyRequired: false,
		ValidationCallback: func(ctx ctxrules.ICtxRule, value []string) error {
			for _, s := range value {
				if s == "" {
					continue
				}
				if _, err := parseFiniteFloat(s); err != nil {
					return NewValidationError(Message(ctx, "validation.numeric"))
				}
			}
			return nil
		},
	}
}

// NumericFn runs Numeric only when the callback returns true.
func NumericFn(fn func(ctx ctxrules.ICtxRule) bool) *Rule { return Conditional(fn, Numeric()) }

// Integer fails if any non-empty value cannot be parsed as a whole number.
func Integer() *Rule {
	return &Rule{
		CurrentlyRequired: false,
		ValidationCallback: func(ctx ctxrules.ICtxRule, value []string) error {
			for _, s := range value {
				if s == "" {
					continue
				}
				if _, err := strconv.ParseInt(s, 10, 64); err != nil {
					return NewValidationError(Message(ctx, "validation.integer"))
				}
			}
			return nil
		},
	}
}

// IntegerFn runs Integer only when the callback returns true.
func IntegerFn(fn func(ctx ctxrules.ICtxRule) bool) *Rule { return Conditional(fn, Integer()) }

// Decimals fails if any non-empty value is not a valid number or has more than maxDecimalPlaces decimal digits.
func Decimals(maxDecimalPlaces int) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxrules.ICtxRule, value []string) error {
			for _, v := range value {
				if v == "" {
					continue
				}
				if _, err := parseFiniteFloat(v); err != nil {
					return NewValidationError(Message(ctx, "validation.numeric"))
				}

				if decimalPlaces(v) > maxDecimalPlaces {
					return NewValidationError(Message(ctx, "validation.decimal", strconv.Itoa(maxDecimalPlaces)))
				}
			}
			return nil
		},
	}
}

// decimalPlaces counts the places after the point of a decimal number as
// written, trailing zeros included, with what an exponent adds or takes
// away: 1.50 has two, 1e-10 ten, 1.5e1 none.
func decimalPlaces(v string) int {
	mantissa, exponent := v, 0
	if e := strings.IndexAny(v, "eE"); e != -1 {
		mantissa = v[:e]
		parsed, err := strconv.Atoi(v[e+1:])
		if err != nil || parsed < -10000 || parsed > 10000 {
			// Far past what a float64 holds either way; the value is not a
			// number of a few places.
			return math.MaxInt
		}
		exponent = parsed
	}
	places := 0
	if dot := strings.IndexByte(mantissa, '.'); dot != -1 {
		places = len(mantissa) - dot - 1
	}
	return max(places-exponent, 0)
}

// DecimalsFn is the dynamic variant of Decimals; resolves the max decimal places per request.
func DecimalsFn(fn func(ctx ctxrules.ICtxRule) (maxPlaces int, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxrules.ICtxRule, value []string) error {
			maxPlaces, run := fn(ctx)
			if !run {
				return nil
			}
			return Decimals(maxPlaces).ValidationCallback(ctx, value)
		},
	}
}

// NumberBetween fails if any non-empty value, parsed as a float, is outside [min, max].
func NumberBetween(min, max float64) *Rule {
	return &Rule{
		CurrentlyRequired: false,
		ValidationCallback: func(ctx ctxrules.ICtxRule, value []string) error {
			for _, s := range value {
				if s == "" {
					continue
				}
				n, err := parseFiniteFloat(s)
				if err != nil {
					return NewValidationError(Message(ctx, "validation.numeric"))
				}
				if n < min || n > max {
					return NewValidationError(numberRangeMessage(ctx, min, max))
				}
			}
			return nil
		},
	}
}

// numberRangeMessage names only the bounds a range has. A bound at the edge
// of float64's range is none: an input with only a minimum has the largest
// float as its maximum, which a message spelled out in 309 digits.
func numberRangeMessage(ctx ctxrules.ICtxRule, min, max float64) string {
	switch {
	case max >= math.MaxFloat64 && min > -math.MaxFloat64:
		return Message(ctx, "validation.greater_than_or_equal", fmtFloat(min))
	case min <= -math.MaxFloat64 && max < math.MaxFloat64:
		return Message(ctx, "validation.less_than_or_equal", fmtFloat(max))
	}
	return Message(ctx, "validation.between_number", fmtFloat(min), fmtFloat(max))
}

// NumberBetweenFn is the dynamic variant of NumberBetween; resolves min and max per request.
func NumberBetweenFn(fn func(ctx ctxrules.ICtxRule) (min, max float64, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxrules.ICtxRule, value []string) error {
			min, max, run := fn(ctx)
			if !run {
				return nil
			}
			return NumberBetween(min, max).ValidationCallback(ctx, value)
		},
	}
}

// Digits fails if any non-empty value is not exactly n digits 0-9 long.
// Digits of other scripts (full-width, Arabic-Indic) fail, as in Integer.
func Digits(n int) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxrules.ICtxRule, value []string) error {
			for _, v := range value {
				if v == "" {
					continue
				}
				if utf8.RuneCountInString(v) != n {
					return NewValidationError(Message(ctx, "validation.digits", strconv.Itoa(n)))
				}
				for _, r := range v {
					if r < '0' || r > '9' {
						return NewValidationError(Message(ctx, "validation.digits", strconv.Itoa(n)))
					}
				}
			}
			return nil
		},
	}
}

// DigitsFn is the dynamic variant of Digits; resolves the required digit count per request.
func DigitsFn(fn func(ctx ctxrules.ICtxRule) (n int, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxrules.ICtxRule, value []string) error {
			n, run := fn(ctx)
			if !run {
				return nil
			}
			return Digits(n).ValidationCallback(ctx, value)
		},
	}
}

// EqualsInteger fails if any non-empty value does not equal target as an integer.
func EqualsInteger(target int64) *Rule {
	return &Rule{
		CurrentlyRequired: false,
		ValidationCallback: func(ctx ctxrules.ICtxRule, value []string) error {
			for _, s := range value {
				if s == "" {
					continue
				}
				n, err := strconv.ParseInt(s, 10, 64)
				if err != nil {
					return NewValidationError(Message(ctx, "validation.numeric"))
				}
				if err != nil || n != target {
					return NewValidationError(Message(ctx, "validation.equals_integer", strconv.FormatInt(target, 10)))
				}
			}
			return nil
		},
	}
}

// EqualsIntegerFn is the dynamic variant of EqualsInteger; resolves the target per request.
func EqualsIntegerFn(fn func(ctx ctxrules.ICtxRule) (target int64, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxrules.ICtxRule, value []string) error {
			target, run := fn(ctx)
			if !run {
				return nil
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
		func(ctx ctxrules.ICtxRule) string {
			return Message(ctx, "validation.equals_float", fmtFloat(target))
		},
	)
}

// EqualsFn is the dynamic variant of Equals (uses default epsilon); resolves the target per request.
func EqualsFn(fn func(ctx ctxrules.ICtxRule) (target float64, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxrules.ICtxRule, value []string) error {
			target, run := fn(ctx)
			if !run {
				return nil
			}
			return Equals(target).ValidationCallback(ctx, value)
		},
	}
}

// GreaterThan fails if any non-empty float value is not strictly greater than threshold.
func GreaterThan(threshold float64) *Rule {
	return cmpFloatAll(
		func(n float64) bool { return n > threshold },
		func(ctx ctxrules.ICtxRule) string {
			return Message(ctx, "validation.greater_than", fmtFloat(threshold))
		},
	)
}

// GreaterThanFn is the dynamic variant of GreaterThan; resolves the threshold per request.
func GreaterThanFn(fn func(ctx ctxrules.ICtxRule) (threshold float64, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxrules.ICtxRule, value []string) error {
			threshold, run := fn(ctx)
			if !run {
				return nil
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
		func(ctx ctxrules.ICtxRule) string {
			return Message(ctx, "validation.greater_than_or_equal", fmtFloat(threshold))
		},
	)
}

// GreaterThanOrEqualFn is the dynamic variant of GreaterThanOrEqual (uses default epsilon).
func GreaterThanOrEqualFn(fn func(ctx ctxrules.ICtxRule) (threshold float64, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxrules.ICtxRule, value []string) error {
			threshold, run := fn(ctx)
			if !run {
				return nil
			}
			return GreaterThanOrEqual(threshold).ValidationCallback(ctx, value)
		},
	}
}

// LessThan fails if any non-empty float value is not strictly less than threshold.
func LessThan(threshold float64) *Rule {
	return cmpFloatAll(
		func(n float64) bool { return n < threshold },
		func(ctx ctxrules.ICtxRule) string {
			return Message(ctx, "validation.less_than", fmtFloat(threshold))
		},
	)
}

// LessThanFn is the dynamic variant of LessThan; resolves the threshold per request.
func LessThanFn(fn func(ctx ctxrules.ICtxRule) (threshold float64, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxrules.ICtxRule, value []string) error {
			threshold, run := fn(ctx)
			if !run {
				return nil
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
		func(ctx ctxrules.ICtxRule) string {
			return Message(ctx, "validation.less_than_or_equal", fmtFloat(threshold))
		},
	)
}

// LessThanOrEqualFn is the dynamic variant of LessThanOrEqual (uses default epsilon).
func LessThanOrEqualFn(fn func(ctx ctxrules.ICtxRule) (threshold float64, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxrules.ICtxRule, value []string) error {
			threshold, run := fn(ctx)
			if !run {
				return nil
			}
			return LessThanOrEqual(threshold).ValidationCallback(ctx, value)
		},
	}
}

// Step fails if any non-empty value is not a multiple of step.
func Step(step float64, epsilon ...float64) *Rule {
	return StepFrom(0, step, epsilon...)
}

// StepFrom fails if any non-empty value is not base plus a multiple of step.
// A browser counts a number or range input's steps from its min, so a field
// with a minimum validates its step from there. The numbers are compared as
// the decimals they spell; epsilon (default 1e-9) also lets a value within
// that fraction of a step pass.
func StepFrom(base, step float64, epsilon ...float64) *Rule {
	e := EPSILON
	if len(epsilon) > 0 {
		e = epsilon[0]
	}

	return &Rule{
		CurrentlyRequired: false,
		ValidationCallback: func(ctx ctxrules.ICtxRule, value []string) error {
			if step <= 0 {
				return NewValidationError(Message(ctx, "validation.step_invalid"))
			}

			for _, s := range value {
				if s == "" {
					continue
				}

				n, err := parseFiniteFloat(s)
				if err != nil {
					return NewValidationError(Message(ctx, "validation.numeric"))
				}

				q := (n - base) / step
				if !isDecimalStep(n, base, step) && math.Abs(q-math.Round(q)) > e {
					if base == 0 {
						return NewValidationError(Message(ctx, "validation.step", fmtFloat(step)))
					}
					return NewValidationError(Message(ctx, "validation.step_from", fmtFloat(step), fmtFloat(base)))
				}
			}

			return nil
		},
	}
}

// isDecimalStep reports whether n is base plus a whole number of steps,
// reading each number as the shortest decimal that spells it (0.01 as one
// hundredth, not the binary fraction nearest to it). Dividing the floats
// instead leaves a rounding error that grows with n, enough for
// 1234567.89 / 0.01 to miss a whole number.
func isDecimalStep(n, base, step float64) bool {
	q := new(big.Rat).Sub(decimalRat(n), decimalRat(base))
	q.Quo(q, decimalRat(step))
	return q.IsInt()
}

func decimalRat(f float64) *big.Rat {
	r, _ := new(big.Rat).SetString(strconv.FormatFloat(f, 'f', -1, 64))
	return r
}

// StepFn is the dynamic variant of Step; resolves the step size per request.
func StepFn(fn func(ctx ctxrules.ICtxRule) (step float64, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxrules.ICtxRule, value []string) error {
			step, run := fn(ctx)
			if !run {
				return nil
			}
			return Step(step).ValidationCallback(ctx, value)
		},
	}
}
