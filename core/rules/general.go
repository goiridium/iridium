package rules

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/iridiumgo/iridium/core/context/ctxRules"
	"github.com/iridiumgo/iridium/i18n"
)

// Note: utf8.RuneCountInString does not necessarily mean things
// that appear as two chars will have a length of 2. On my mac,
// the heart emoji is converted to two characters, whereas a
// smiley face is considered one. 😁=1 & ❤️=2

// Single fails if more than one value is provided.
func Single() *Rule {
	return &Rule{
		CurrentlyRequired: false,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			if len(value) > 1 {
				return false, w(i18n.T("validation.single"))
			}
			return true, []string{}
		},
	}
}

// SingleFn runs Single only when the callback returns true.
func SingleFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, Single()) }

// Required fails if no value is provided, or all values are blank after trimming.
func Required() *Rule {
	return &Rule{
		CurrentlyRequired: true,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			if len(value) == 0 {
				return false, w(i18n.T("validation.required"))
			}
			for _, v := range value {
				if strings.TrimSpace(v) == "" {
					return false, w(i18n.T("validation.required"))
				}
			}
			return true, []string{}
		},
	}
}

// Prohibited fails if any non-empty value is provided.
func Prohibited() *Rule {
	return &Rule{
		CurrentlyRequired: false,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			if len(value) > 0 {
				for _, s := range value {
					if strings.TrimSpace(s) != "" {
						return false, w(i18n.T("validation.prohibited"))
					}
				}
			}
			return true, []string{}
		},
	}
}

// ProhibitedFn runs Prohibited only when the callback returns true.
func ProhibitedFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, Prohibited()) }

// Prohibits fails if this field has a value and the named other field also has a value.
func Prohibits(other string) *Rule {
	return &Rule{
		CurrentlyRequired: false,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			thisPresent := false
			for _, s := range value {
				if strings.TrimSpace(s) != "" {
					thisPresent = true
					break
				}
			}
			if !thisPresent {
				return true, []string{}
			}

			if ov, err := ctx.GetArr(other); err == nil {
				for _, s := range ov {
					if strings.TrimSpace(s) != "" {
						return false, w(i18n.T("validation.prohibits", other))
					}
				}
			}
			return true, []string{}
		},
	}
}

// ProhibitsFn is the dynamic variant of Prohibits; resolves the other field name per request.
func ProhibitsFn(fn func(ctx ctxRules.ICtxRule) (other string, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			other, run := fn(ctx)
			if !run {
				return true, []string{}
			}
			return Prohibits(other).ValidationCallback(ctx, value)
		},
	}
}

// MaxLength fails if any non-empty value exceeds length runes.
func MaxLength(length int) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			if slices.ContainsFunc(value, func(s string) bool {
				if strings.TrimSpace(s) == "" {
					return false
				}
				return utf8.RuneCountInString(s) > length
			}) {
				return false, w(i18n.T("validation.max_length", length))
			}
			return true, nil
		},
	}
}

// MaxLengthFn is the dynamic variant of MaxLength; resolves the limit per request.
func MaxLengthFn(fn func(ctx ctxRules.ICtxRule) (length int, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			length, run := fn(ctx)
			if !run {
				return true, []string{}
			}
			return MaxLength(length).ValidationCallback(ctx, value)
		},
	}
}

// MinLength fails if any non-empty value is shorter than length runes.
func MinLength(length int) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			if slices.ContainsFunc(value, func(s string) bool {
				if strings.TrimSpace(s) == "" {
					return false
				}
				return utf8.RuneCountInString(s) < length
			}) {
				return false, w(i18n.T("validation.min_length", length))
			}
			return true, []string{}
		},
	}
}

// MinLengthFn is the dynamic variant of MinLength; resolves the minimum per request.
func MinLengthFn(fn func(ctx ctxRules.ICtxRule) (length int, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			length, run := fn(ctx)
			if !run {
				return true, []string{}
			}
			return MinLength(length).ValidationCallback(ctx, value)
		},
	}
}

// ExactLength fails if any non-empty value is not exactly length runes.
func ExactLength(length int) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, s := range value {
				if strings.TrimSpace(s) == "" {
					continue
				}
				if utf8.RuneCountInString(s) != length {
					return false, w(i18n.T("validation.exact_length", length))
				}
			}
			return true, []string{}
		},
	}
}

// ExactLengthFn is the dynamic variant of ExactLength; resolves the required length per request.
func ExactLengthFn(fn func(ctx ctxRules.ICtxRule) (length int, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			length, run := fn(ctx)
			if !run {
				return true, []string{}
			}
			return ExactLength(length).ValidationCallback(ctx, value)
		},
	}
}

// LengthBetween fails if any non-empty value's rune count is outside [min, max].
func LengthBetween(min, max int) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, s := range value {
				if strings.TrimSpace(s) == "" {
					continue
				}
				if utf8.RuneCountInString(s) < min || utf8.RuneCountInString(s) > max {
					return false, w(i18n.T("validation.length_between", min, max))
				}
			}
			return true, []string{}
		},
	}
}

// LengthBetweenFn is the dynamic variant of LengthBetween; resolves min and max per request.
func LengthBetweenFn(fn func(ctx ctxRules.ICtxRule) (min, max int, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			min, max, run := fn(ctx)
			if !run {
				return true, []string{}
			}
			return LengthBetween(min, max).ValidationCallback(ctx, value)
		},
	}
}

// Bail runs the given rules in order and stops on the first failure.
func Bail(rulesList ...IRule) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, r := range rulesList {
				if ok, msg := r.Validate(ctx, value); !ok {
					return false, msg
				}
			}
			return true, []string{}
		},
	}
}

// Is fails if the submitted values differ from expected in length or content.
// Useful for asserting a readonly field was not tampered with.
func Is(expected []string) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			if len(value) != len(expected) {
				return false, w(i18n.T("validation.readonly_modified"))
			}
			for i := range len(value) {
				if value[i] != expected[i] {
					return false, w(i18n.T("validation.readonly_modified"))
				}
			}
			return true, []string{}
		},
	}
}

// IsFn is the dynamic variant of Is; resolves the expected values per request.
func IsFn(fn func(ctx ctxRules.ICtxRule) (expected []string, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			expected, run := fn(ctx)
			if !run {
				return true, []string{}
			}
			return Is(expected).ValidationCallback(ctx, value)
		},
	}
}
