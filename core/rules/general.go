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

// Required checks if then length of the value array is non-zero,
// and all trimmed values are not equal to ""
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

// Prohibits fails if this field is present and the other field is also present.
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

// MaxLength ensures all values in the value array are less than or equal to N in length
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

// MinLength ensures all values in the value array are greater than or equal to N in length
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

// Bail groups together multiple rules and stops on the first failure.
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

// Is is a rule that states this field must be EXACTLY equal to the provided string.
func Is(expected []string) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			// Check lengths first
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

// --- Fn (dynamic) variants ---

// SingleFn runs Single only when the callback returns true.
func SingleFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, Single()) }

// ProhibitedFn runs Prohibited only when the callback returns true.
func ProhibitedFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, Prohibited()) }

// ProhibitsFn is the dynamic variant of Prohibits: the other field name and
// whether the rule runs are resolved per request.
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

// MaxLengthFn is the dynamic variant of MaxLength.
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

// MinLengthFn is the dynamic variant of MinLength.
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

// ExactLengthFn is the dynamic variant of ExactLength.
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

// LengthBetweenFn is the dynamic variant of LengthBetween.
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

// IsFn is the dynamic variant of Is: the expected values and whether the rule
// runs are resolved per request.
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
