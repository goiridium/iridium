package rules

import (
	"strconv"
	"strings"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
)

// ArrayBetween ensures the number of non-empty items in the []string is within [min, max].

func ArrayBetween[M core.Model](min, max int) *Rule[M] {
	return &Rule[M]{
		DeterminesRequiredState: false,
		ValidationCallback:      CountBetween[M](min, max),
	}
}

// ArrayContains passes if the []string contains the exact needle at least once.
func ArrayContains[M core.Model](needle string) ValidationCallback[M] {
	return func(ctx *ctxPage.Field[M], v []string) (bool, string) {
		for _, s := range v {
			if s == needle {
				return true, ""
			}
		}
		return false, "Array must contain " + needle
	}
}

// ArrayDoesntContain fails if the []string contains the exact needle anywhere.
func ArrayDoesntContain[M core.Model](needle string) ValidationCallback[M] {
	return func(ctx *ctxPage.Field[M], v []string) (bool, string) {
		for _, s := range v {
			if s == needle {
				return false, "Array must not contain " + needle
			}
		}
		return true, ""
	}
}

// Distinct ensures all non-empty items in the []string are unique (case and space-sensitive except leading/trailing trim).
func Distinct[M core.Model]() ValidationCallback[M] {
	return func(ctx *ctxPage.Field[M], value []string) (bool, string) {
		seen := make(map[string]struct{}, len(value))
		for _, v := range value {
			k := strings.TrimSpace(v)
			if k == "" {
				continue
			}
			if _, exists := seen[k]; exists {
				return false, "Values must be unique"
			}
			seen[k] = struct{}{}
		}
		return true, ""
	}
}

// InArray checks that every non-empty value appears in another field's values.
// Useful when selected values must come from a provided list in "other".
func InArray[M core.Model](other string) ValidationCallback[M] {
	return func(ctx *ctxPage.Field[M], v []string) (bool, string) {
		ov, _ := ctx.GetArr(other)
		set := map[string]struct{}{}
		for _, s := range ov {
			set[s] = struct{}{}
		}
		for _, s := range v {
			if s == "" {
				continue
			}
			if _, ok := set[s]; !ok {
				return false, "Must be in " + other
			}
		}
		return true, ""
	}
}

// MinCount requires at least min non-empty items in the []string.
func MinCount[M core.Model](min int) ValidationCallback[M] {
	return func(ctx *ctxPage.Field[M], value []string) (bool, string) {
		count := 0
		for _, v := range value {
			if strings.TrimSpace(v) != "" {
				count++
			}
		}
		if count < min {
			return false, "Please select at least " + strconv.Itoa(min) + " option(s)"
		}
		return true, ""
	}
}

// MaxCount requires no more than max non-empty items in the []string.
func MaxCount[M core.Model](max int) ValidationCallback[M] {
	return func(ctx *ctxPage.Field[M], value []string) (bool, string) {
		count := 0
		for _, v := range value {
			if strings.TrimSpace(v) != "" {
				count++
			}
		}
		if count > max {
			return false, "Please select no more than " + strconv.Itoa(max) + " option(s)"
		}
		return true, ""
	}
}

// CountBetween requires the number of non-empty items to be within [min, max].
func CountBetween[M core.Model](min int, max int) ValidationCallback[M] {
	return func(ctx *ctxPage.Field[M], value []string) (bool, string) {
		count := 0
		for _, v := range value {
			if strings.TrimSpace(v) != "" {
				count++
			}
		}
		if count < min || count > max {
			return false, "Please select between " + strconv.Itoa(min) + " and " + strconv.Itoa(max) + " option(s)"
		}
		return true, ""
	}
}

// ArrayMax convenience alias for MaxCount.
func ArrayMax[M core.Model](max int) ValidationCallback[M] {
	return MaxCount[M](max)
}

// ArrayMin convenience alias for MinCount.
func ArrayMin[M core.Model](min int) ValidationCallback[M] {
	return MinCount[M](min)
}

// ArraySize requires exactly 'exact' non-empty items (CountBetween with same bounds).
func ArraySize[M core.Model](exact int) ValidationCallback[M] {
	return CountBetween[M](exact, exact)
}

// ArrayDistinct convenience alias for Distinct.
func ArrayDistinct[M core.Model]() ValidationCallback[M] {
	return Distinct[M]()
}
