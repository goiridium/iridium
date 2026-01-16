package rules

import (
	"strconv"
	"strings"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	"github.com/iridiumgo/iridium/i18n"
)

// ArrayContains passes if the []string contains the exact needle at least once.
func ArrayContains[M core.Model](needle string) *Rule[M] {
	return &Rule[M]{
		DeterminesRequiredState: false,
		ValidationCallback: func(ctx *ctxPage.Field[M], v []string) (bool, string) {
			for _, s := range v {
				if s == needle {
					return true, ""
				}
			}
			return false, i18n.T("validation.array_contains", needle)
		},
	}
}

// ArrayDoesntContain fails if the []string contains the exact needle anywhere.
func ArrayDoesntContain[M core.Model](needle string) *Rule[M] {
	return &Rule[M]{
		DeterminesRequiredState: false,
		ValidationCallback: func(ctx *ctxPage.Field[M], v []string) (bool, string) {
			for _, s := range v {
				if s == needle {
					return false, i18n.T("validation.array_doesnt_contain", needle)
				}
			}
			return true, ""
		},
	}
}

// Distinct ensures all non-empty items in the []string are unique.
func ArrayDistinct[M core.Model]() *Rule[M] {
	return &Rule[M]{
		DeterminesRequiredState: false,
		ValidationCallback: func(ctx *ctxPage.Field[M], value []string) (bool, string) {
			seen := make(map[string]struct{}, len(value))
			for _, v := range value {
				k := strings.TrimSpace(v)
				if k == "" {
					continue
				}
				if _, exists := seen[k]; exists {
					return false, i18n.T("validation.distinct")
				}
				seen[k] = struct{}{}
			}
			return true, ""
		},
	}
}

// MinCount requires at least min non-empty items in the []string.
func ArrayMinCount[M core.Model](min int) *Rule[M] {
	return &Rule[M]{
		DeterminesRequiredState: min > 0,
		ValidationCallback: func(ctx *ctxPage.Field[M], value []string) (bool, string) {
			count := 0
			for _, v := range value {
				if strings.TrimSpace(v) != "" {
					count++
				}
			}
			if count < min {
				return false, i18n.T("validation.min_count", strconv.Itoa(min))
			}
			return true, ""
		},
	}
}

// MaxCount requires no more than max non-empty items in the []string.
func ArrayMaxCount[M core.Model](max int) *Rule[M] {
	return &Rule[M]{
		DeterminesRequiredState: false,
		ValidationCallback: func(ctx *ctxPage.Field[M], value []string) (bool, string) {
			count := 0
			for _, v := range value {
				if strings.TrimSpace(v) != "" {
					count++
				}
			}
			if count > max {
				return false, i18n.T("validation.max_count", strconv.Itoa(max))
			}
			return true, ""
		},
	}
}

// CountBetween requires the number of non-empty items to be within [min, max].
func ArrayCountBetween[M core.Model](min int, max int) *Rule[M] {
	return &Rule[M]{
		DeterminesRequiredState: min > 0,
		ValidationCallback: func(ctx *ctxPage.Field[M], value []string) (bool, string) {
			count := 0
			for _, v := range value {
				if strings.TrimSpace(v) != "" {
					count++
				}
			}
			if count < min || count > max {
				return false, i18n.T("validation.count_between", strconv.Itoa(min), strconv.Itoa(max))
			}
			return true, ""
		},
	}
}
