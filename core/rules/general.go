package rules

import (
	"strings"

	"github.com/iridiumgo/iridium/core/context/ctxRules"
	"github.com/iridiumgo/iridium/i18n"
)

func Single() *Rule {
	return &Rule{
		CurrentlyRequired: true,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			if len(value) > 1 {
				return false, w(i18n.T("validation.single"))
			}
			return true, []string{}
		},
	}
}

// Required checks if a field has at least one non-empty value.
func Required() *Rule {
	return &Rule{
		CurrentlyRequired: true,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			if len(value) == 0 {
				return false, w(i18n.T("validation.required"))
			}
			for _, v := range value {
				if strings.TrimSpace(v) != "" {
					return true, []string{}
				}
			}
			return false, w(i18n.T("validation.required"))
		},
	}
}

// RequiredIf requires this field when another field equals a specific value.
// TODO - for ths currently required mutation i think we need to return a pointer?
func RequiredIf(field, equals string) *Rule {
	r := &Rule{}
	r.ValidationCallback = func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
		if ov, err := ctx.GetArr(field); err == nil && len(ov) > 0 && ov[0] == equals {
			r.CurrentlyRequired = true
			return Required().ValidationCallback(ctx, value) // TODO - check if value in here
		}
		return true, []string{}
	}
	return r
}

// RequiredWith requires this field when any of the listed fields are present.
func RequiredWith(fields []string) *Rule {
	return &Rule{
		CurrentlyRequired: true,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, f := range fields {
				if ov, err := ctx.GetArr(f); err == nil && len(ov) > 0 && strings.TrimSpace(ov[0]) != "" {
					return Required().ValidationCallback(ctx, value) // TODO - check if value in here
				}
			}
			return true, []string{}
		},
	}
}

// Filled passes if at least one item is non-empty.
func Filled() *Rule {
	return &Rule{
		CurrentlyRequired: true,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, s := range value {
				if strings.TrimSpace(s) != "" {
					return true, []string{}
				}
			}
			return false, w(i18n.T("validation.filled"))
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

func MaxLength(length int) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, s := range value {
				if len(s) > length {
					return false, w(i18n.T("validation.max_length", length))
				}
			}
			return true, []string{}
		},
	}
}

func MinLength(length int) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, s := range value {
				if len(s) < length {
					return false, w(i18n.T("validation.min_length", length))
				}
			}
			return true, []string{}
		},
	}
}

func ExactLength(length int) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, s := range value {
				if len(s) != length {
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
				if len(s) < min || len(s) > max {
					return false, w(i18n.T("validation.length_between", min, max))
				}
			}
			return true, []string{}
		},
	}
}

// Bail groups together multiple rules and stops on the first failure.
func Bail(rulesList ...Rule) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			var failed = false
			for _, r := range rulesList {
				if ok, msg := r.ValidationCallback(ctx, value); !ok {
					failed = true
					return false, msg
				}
			}
			return !failed, []string{}
		},
	}
}

func ExactMatch(expected []string) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			// Check lengths first
			if len(value) != len(expected) {
				return false, w(i18n.T("validation.readonly_modified"))
			}

			// Create a map for order-independent comparison (typical for multi-selects)
			expectedMap := make(map[string]struct{})
			for _, v := range expected {
				expectedMap[v] = struct{}{}
			}

			for _, v := range value {
				if _, ok := expectedMap[v]; !ok {
					return false, w(i18n.T("validation.readonly_modified"))
				}
			}

			return true, []string{}
		},
	}
}
