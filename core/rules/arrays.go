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

// ArrayCount the length of the value array must equal count exactly.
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

// --- Fn (dynamic) variants ---

// ArrayDistinctFn runs ArrayDistinct only when the callback returns true.
func ArrayDistinctFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule {
	return Conditional(fn, ArrayDistinct())
}

// ArrayContainsFn is the dynamic variant of ArrayContains.
func ArrayContainsFn(fn func(ctx ctxRules.ICtxRule) (needle string, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			needle, run := fn(ctx)
			if !run {
				return true, []string{}
			}
			return ArrayContains(needle).ValidationCallback(ctx, value)
		},
	}
}

// ArrayDoesntContainFn is the dynamic variant of ArrayDoesntContain.
func ArrayDoesntContainFn(fn func(ctx ctxRules.ICtxRule) (needle string, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			needle, run := fn(ctx)
			if !run {
				return true, []string{}
			}
			return ArrayDoesntContain(needle).ValidationCallback(ctx, value)
		},
	}
}

// ArrayCountFn is the dynamic variant of ArrayCount.
func ArrayCountFn(fn func(ctx ctxRules.ICtxRule) (count int, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			count, run := fn(ctx)
			if !run {
				return true, []string{}
			}
			return ArrayCount(count).ValidationCallback(ctx, value)
		},
	}
}

// ArrayMinCountFn is the dynamic variant of ArrayMinCount.
func ArrayMinCountFn(fn func(ctx ctxRules.ICtxRule) (min int, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			min, run := fn(ctx)
			if !run {
				return true, []string{}
			}
			return ArrayMinCount(min).ValidationCallback(ctx, value)
		},
	}
}

// ArrayMaxCountFn is the dynamic variant of ArrayMaxCount.
func ArrayMaxCountFn(fn func(ctx ctxRules.ICtxRule) (max int, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			max, run := fn(ctx)
			if !run {
				return true, []string{}
			}
			return ArrayMaxCount(max).ValidationCallback(ctx, value)
		},
	}
}

// ArrayCountBetweenFn is the dynamic variant of ArrayCountBetween.
func ArrayCountBetweenFn(fn func(ctx ctxRules.ICtxRule) (min, max int, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			min, max, run := fn(ctx)
			if !run {
				return true, []string{}
			}
			return ArrayCountBetween(min, max).ValidationCallback(ctx, value)
		},
	}
}
