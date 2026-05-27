package rules

import (
	"strconv"
	"strings"

	"github.com/iridiumgo/iridium/core/context/ctxRules"
	"github.com/iridiumgo/iridium/i18n"
)

// ArrayContains fails if the value slice does not contain needle at least once.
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

// ArrayContainsFn is the dynamic variant of ArrayContains; resolves the needle per request.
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

// ArrayDoesntContain fails if the value slice contains needle anywhere.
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

// ArrayDoesntContainFn is the dynamic variant of ArrayDoesntContain; resolves the needle per request.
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

// ArrayDistinct fails if any two non-empty items in the slice are equal after trimming.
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

// ArrayDistinctFn runs ArrayDistinct only when the callback returns true.
func ArrayDistinctFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule {
	return Conditional(fn, ArrayDistinct())
}

// ArrayCount fails if the number of items in the slice is not exactly count.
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

// ArrayCountFn is the dynamic variant of ArrayCount; resolves the required count per request.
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

// ArrayMinCount fails if fewer than min non-empty items are present.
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

// ArrayMinCountFn is the dynamic variant of ArrayMinCount; resolves the minimum per request.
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

// ArrayMaxCount fails if more than max non-empty items are present.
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

// ArrayMaxCountFn is the dynamic variant of ArrayMaxCount; resolves the maximum per request.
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

// ArrayCountBetween fails if the number of non-empty items is outside [min, max].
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

// ArrayCountBetweenFn is the dynamic variant of ArrayCountBetween; resolves min and max per request.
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
