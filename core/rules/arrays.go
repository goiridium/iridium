package rules

import (
	"strconv"
	"strings"

	"github.com/goiridium/iridium/core/context/ctxRules"
	"github.com/goiridium/iridium/i18n"
)

// ArrayContains fails if the value slice does not contain needle at least once.
func ArrayContains(needle string) *Rule {
	return &Rule{
		CurrentlyRequired: false,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			for _, s := range value {
				if s == needle {
					return nil
				}
			}
			return NewValidationError(i18n.T(ctx, "validation.array_contains", needle))
		},
	}
}

// ArrayContainsFn is the dynamic variant of ArrayContains; resolves the needle per request.
func ArrayContainsFn(fn func(ctx ctxRules.ICtxRule) (needle string, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			needle, run := fn(ctx)
			if !run {
				return nil
			}
			return ArrayContains(needle).ValidationCallback(ctx, value)
		},
	}
}

// ArrayDoesntContain fails if the value slice contains needle anywhere.
func ArrayDoesntContain(needle string) *Rule {
	return &Rule{
		CurrentlyRequired: false,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			for _, s := range value {
				if s == needle {
					return NewValidationError(i18n.T(ctx, "validation.array_doesnt_contain", needle))
				}
			}
			return nil
		},
	}
}

// ArrayDoesntContainFn is the dynamic variant of ArrayDoesntContain; resolves the needle per request.
func ArrayDoesntContainFn(fn func(ctx ctxRules.ICtxRule) (needle string, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			needle, run := fn(ctx)
			if !run {
				return nil
			}
			return ArrayDoesntContain(needle).ValidationCallback(ctx, value)
		},
	}
}

// ArrayDistinct fails if any two non-empty items in the slice are equal after trimming.
func ArrayDistinct() *Rule {
	return &Rule{
		CurrentlyRequired: false,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			seen := make(map[string]struct{}, len(value))
			for _, v := range value {
				k := strings.TrimSpace(v)
				if k == "" {
					continue
				}
				if _, exists := seen[k]; exists {
					return NewValidationError(i18n.T(ctx, "validation.distinct"))
				}
				seen[k] = struct{}{}
			}
			return nil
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
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			if len(value) != count {
				return NewValidationError(i18n.T(ctx, "validation.count", strconv.Itoa(count)))
			}
			return nil
		},
	}
}

// ArrayCountFn is the dynamic variant of ArrayCount; resolves the required count per request.
func ArrayCountFn(fn func(ctx ctxRules.ICtxRule) (count int, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			count, run := fn(ctx)
			if !run {
				return nil
			}
			return ArrayCount(count).ValidationCallback(ctx, value)
		},
	}
}

// ArrayMinCount fails if fewer than min items have something besides
// whitespace; like Required, it does not count a blank entry as given.
func ArrayMinCount(min int) *Rule {
	return &Rule{
		CurrentlyRequired: false,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			if filled, _ := countEntries(value); filled < min {
				return NewValidationError(i18n.T(ctx, "validation.min_count", strconv.Itoa(min)))
			}
			return nil
		},
	}
}

// ArrayMinCountFn is the dynamic variant of ArrayMinCount; resolves the minimum per request.
func ArrayMinCountFn(fn func(ctx ctxRules.ICtxRule) (min int, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			min, run := fn(ctx)
			if !run {
				return nil
			}
			return ArrayMinCount(min).ValidationCallback(ctx, value)
		},
	}
}

// ArrayMaxCount fails if more than max non-empty items are present.
func ArrayMaxCount(max int) *Rule {
	return &Rule{
		CurrentlyRequired: false,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			if _, nonEmpty := countEntries(value); nonEmpty > max {
				return NewValidationError(i18n.T(ctx, "validation.max_count", strconv.Itoa(max)))
			}
			return nil
		},
	}
}

// countEntries counts the entries with something besides whitespace
// (filled), which is what a minimum asks for, and every non-empty entry,
// which is what a maximum limits. An empty entry is no entry.
func countEntries(value []string) (filled, nonEmpty int) {
	for _, v := range value {
		if v == "" {
			continue
		}
		nonEmpty++
		if strings.TrimSpace(v) != "" {
			filled++
		}
	}
	return filled, nonEmpty
}

// ArrayMaxCountFn is the dynamic variant of ArrayMaxCount; resolves the maximum per request.
func ArrayMaxCountFn(fn func(ctx ctxRules.ICtxRule) (max int, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			max, run := fn(ctx)
			if !run {
				return nil
			}
			return ArrayMaxCount(max).ValidationCallback(ctx, value)
		},
	}
}

// ArrayCountBetween fails if fewer than min items have something besides
// whitespace, or more than max items are non-empty.
func ArrayCountBetween(min int, max int) *Rule {
	return &Rule{
		CurrentlyRequired: false,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			if filled, nonEmpty := countEntries(value); filled < min || nonEmpty > max {
				return NewValidationError(i18n.T(ctx, "validation.count_between", strconv.Itoa(min), strconv.Itoa(max)))
			}
			return nil
		},
	}
}

// ArrayCountBetweenFn is the dynamic variant of ArrayCountBetween; resolves min and max per request.
func ArrayCountBetweenFn(fn func(ctx ctxRules.ICtxRule) (min, max int, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			min, max, run := fn(ctx)
			if !run {
				return nil
			}
			return ArrayCountBetween(min, max).ValidationCallback(ctx, value)
		},
	}
}
