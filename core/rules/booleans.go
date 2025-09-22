package rules

import (
	"strings"

	"github.com/asosick/iridium/core/context"
)

// GetField is a callback used by cross-field rules to read the value(s) of another field.
// It returns that field's values and whether it was found.
type GetField[Context context.CustomContext] func(ctx Context, path string) ([]string, bool)

// Accepted passes when every non-empty value represents an explicit user “yes/accept”.
// Accepted strings (case-insensitive): "yes", "on", "1", "true".
// Empty values are skipped (treated as not provided).
func Accepted[Context context.CustomContext]() ValidationCallback[Context] {
	accepted := map[string]bool{"yes": true, "on": true, "1": true, "true": true}
	return func(ctx Context, v []string) (bool, string) {
		for _, s := range v {
			if s == "" {
				continue
			}
			if !accepted[strings.ToLower(strings.TrimSpace(s))] {
				return false, "Must be accepted"
			}
		}
		return true, ""
	}
}

// AcceptedIf requires Accepted to pass only if another field equals a specific value.
// If the condition is not met, this rule does nothing (passes).
func AcceptedIf[Context context.CustomContext](field string, equals string, get GetField[Context]) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
		if other, ok := get(ctx, field); ok && len(other) > 0 && other[0] == equals {
			return Accepted[Context]()(ctx, v)
		}
		return true, ""
	}
}

// BooleanRule passes when every non-empty value is a valid boolean representation.
// Allowed (case-insensitive): "true","false","1","0","on","off","yes","no".
func BooleanRule[Context context.CustomContext]() ValidationCallback[Context] {
	valid := map[string]bool{
		"true": true, "false": true,
		"1": true, "0": true,
		"on": true, "off": true,
		"yes": true, "no": true,
	}
	return func(ctx Context, v []string) (bool, string) {
		for _, s := range v {
			if s == "" {
				continue
			}
			if !valid[strings.ToLower(strings.TrimSpace(s))] {
				return false, "Must be boolean"
			}
		}
		return true, ""
	}
}

// Declined passes when every non-empty value represents an explicit user “no/decline”.
// Declined strings (case-insensitive): "no", "off", "0", "false".
// Empty values are skipped (treated as not provided).
func Declined[Context context.CustomContext]() ValidationCallback[Context] {
	declined := map[string]bool{"no": true, "off": true, "0": true, "false": true}
	return func(ctx Context, v []string) (bool, string) {
		for _, s := range v {
			if s == "" {
				continue
			}
			if !declined[strings.ToLower(strings.TrimSpace(s))] {
				return false, "Must be declined"
			}
		}
		return true, ""
	}
}

// DeclinedIf requires Declined to pass only if another field equals a specific value.
// If the condition is not met, this rule does nothing (passes).
func DeclinedIf[Context context.CustomContext](field, equals string, get GetField[Context]) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
		if other, ok := get(ctx, field); ok && len(other) > 0 && other[0] == equals {
			return Declined[Context]()(ctx, v)
		}
		return true, ""
	}
}
