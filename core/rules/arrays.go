package rules

import (
	"strconv"
	"strings"

	"github.com/iridiumgo/iridium/core/context/ctxRules"
	"github.com/iridiumgo/iridium/i18n"
)

// ArrayContains passes if the []string contains the exact needle at least once.
func ArrayContains(needle string) *Rule {
	return &Rule{
		CurrentlyRequired: false,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, s := range value {
				if s == needle {
					return true, []string{}
				}
			}
			return false, w(i18n.T("validation.array_contains", needle))
		},
	}
}

// ArrayDoesntContain fails if the []string contains the exact needle anywhere.
func ArrayDoesntContain(needle string) *Rule {
	return &Rule{
		CurrentlyRequired: false,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, s := range value {
				if s == needle {
					return false, w(i18n.T("validation.array_doesnt_contain", needle))
				}
			}
			return true, []string{}
		},
	}
}

// Distinct ensures all non-empty items in the []string are unique.
func ArrayDistinct() *Rule {
	return &Rule{
		CurrentlyRequired: false,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			seen := make(map[string]struct{}, len(value))
			for _, v := range value {
				k := strings.TrimSpace(v)
				if k == "" {
					continue
				}
				if _, exists := seen[k]; exists {
					return false, w(i18n.T("validation.distinct"))
				}
				seen[k] = struct{}{}
			}
			return true, []string{}
		},
	}
}

// ArrayCount requires exactly count non-empty items in the []string.
func ArrayCount(count int) *Rule {
	return &Rule{
		CurrentlyRequired: false,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			if len(value) != count {
				return false, w(i18n.T("validation.count", strconv.Itoa(count)))
			}
			return true, []string{}
		},
	}
}

const RuleArrayCount string = "Count"

// MinCount requires at least min non-empty items in the []string.
func ArrayMinCount(min int) *Rule {
	return &Rule{
		CurrentlyRequired: false,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			count := 0
			for _, v := range value {
				if strings.TrimSpace(v) != "" {
					count++
				}
			}
			if count < min {
				return false, w(i18n.T("validation.min_count", strconv.Itoa(min)))
			}
			return true, []string{}
		},
	}
}

// MaxCount requires no more than max non-empty items in the []string.
func ArrayMaxCount(max int) *Rule {
	return &Rule{
		CurrentlyRequired: false,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			count := 0
			for _, v := range value {
				if strings.TrimSpace(v) != "" {
					count++
				}
			}
			if count > max {
				return false, w(i18n.T("validation.max_count", strconv.Itoa(max)))
			}
			return true, []string{}
		},
	}
}

// CountBetween requires the number of non-empty items to be within [min, max].
func ArrayCountBetween(min int, max int) *Rule {
	return &Rule{
		CurrentlyRequired: false,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			var count int = 0
			for _, v := range value {
				if strings.TrimSpace(v) != "" {
					count++
				}
			}
			if count < min || count > max {
				return false, w(i18n.T("validation.count_between", strconv.Itoa(min), strconv.Itoa(max)))
			}
			return true, []string{}
		},
	}
}
