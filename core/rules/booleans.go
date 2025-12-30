package rules

import (
	"strings"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
)

// Accepted passes when every non-empty value represents an explicit user “yes/accept”.
// Accepted strings (case-insensitive): "yes", "on", "1", "true".
// Empty values are skipped (treated as not provided).
func Accepted[M core.Model]() ValidationCallback[M] {
	accepted := map[string]bool{"yes": true, "on": true, "1": true, "true": true}
	return func(ctx *ctxPage.FieldContext[M], v []string) (bool, string) {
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
func AcceptedIf[M core.Model](field string, equals string) ValidationCallback[M] {
	return func(ctx *ctxPage.FieldContext[M], v []string) (bool, string) {
		if other, err := ctx.GetArr(field); err == nil && len(other) > 0 && other[0] == equals {
			return Accepted[M]()(ctx, v)
		}
		return true, ""
	}
}

// Boolean passes when every non-empty value is a valid boolean representation.
// Allowed (case-insensitive): "true","false","1","0","on","off","yes","no".
func Boolean[M core.Model]() ValidationCallback[M] {
	valid := map[string]bool{
		"true": true, "false": true,
		"1": true, "0": true,
		"on": true, "off": true,
		"yes": true, "no": true,
	}
	return func(ctx *ctxPage.FieldContext[M], v []string) (bool, string) {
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
func Declined[M core.Model]() ValidationCallback[M] {
	declined := map[string]bool{"no": true, "off": true, "0": true, "false": true}
	return func(ctx *ctxPage.FieldContext[M], v []string) (bool, string) {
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
func DeclinedIf[M core.Model](field, equals string) ValidationCallback[M] {
	return func(ctx *ctxPage.FieldContext[M], v []string) (bool, string) {
		if other, err := ctx.GetArr(field); err == nil && len(other) > 0 && other[0] == equals {
			return Declined[M]()(ctx, v)
		}
		return true, ""
	}
}
