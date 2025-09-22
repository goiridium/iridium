package rules

import (
	"strconv"
	"strings"

	"github.com/asosick/iridium/core/context"
)

// ArrayBetween ensures the number of non-empty items in the []string is within [min, max].
func ArrayBetween[Context context.CustomContext](min, max int) ValidationCallback[Context] {
	return CountBetween[Context](min, max)
}

// ArrayContains passes if the []string contains the exact needle at least once.
func ArrayContains[Context context.CustomContext](needle string) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
		for _, s := range v {
			if s == needle {
				return true, ""
			}
		}
		return false, "Array must contain " + needle
	}
}

// ArrayDoesntContain fails if the []string contains the exact needle anywhere.
func ArrayDoesntContain[Context context.CustomContext](needle string) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
		for _, s := range v {
			if s == needle {
				return false, "Array must not contain " + needle
			}
		}
		return true, ""
	}
}

// Distinct ensures all non-empty items in the []string are unique (case- and space-sensitive except leading/trailing trim).
func Distinct[Context context.CustomContext]() ValidationCallback[Context] {
	return func(ctx Context, value []string) (bool, string) {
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
func InArray[Context context.CustomContext](other string, get GetField[Context]) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
		ov, _ := get(ctx, other)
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

// InArrayKeys checks values against the "keys" of another array-like field.
// Treats the other field's values as the allowed key set.
func InArrayKeys[Context context.CustomContext](other string, get GetField[Context]) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
		keys, _ := get(ctx, other)
		set := map[string]struct{}{}
		for _, k := range keys {
			set[k] = struct{}{}
		}
		for _, s := range v {
			if s == "" {
				continue
			}
			if _, ok := set[s]; !ok {
				return false, "Key not allowed"
			}
		}
		return true, ""
	}
}

// MinCount requires at least min non-empty items in the []string.
func MinCount[Context context.CustomContext](min int) ValidationCallback[Context] {
	return func(ctx Context, value []string) (bool, string) {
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
func MaxCount[Context context.CustomContext](max int) ValidationCallback[Context] {
	return func(ctx Context, value []string) (bool, string) {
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
func CountBetween[Context context.CustomContext](min int, max int) ValidationCallback[Context] {
	return func(ctx Context, value []string) (bool, string) {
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
func ArrayMax[Context context.CustomContext](max int) ValidationCallback[Context] {
	return MaxCount[Context](max)
}

// ArrayMin convenience alias for MinCount.
func ArrayMin[Context context.CustomContext](min int) ValidationCallback[Context] {
	return MinCount[Context](min)
}

// ArraySize requires exactly 'exact' non-empty items (CountBetween with same bounds).
func ArraySize[Context context.CustomContext](exact int) ValidationCallback[Context] {
	return CountBetween[Context](exact, exact)
}

// ArrayDistinct convenience alias for Distinct.
func ArrayDistinct[Context context.CustomContext]() ValidationCallback[Context] {
	return Distinct[Context]()
}
