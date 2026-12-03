package rules

import (
	"strings"

	"github.com/goiridium/iridium/core/context/ctxrules"
	"github.com/goiridium/iridium/i18n"
)

var trueBools = map[string]any{
	"true": nil, "1": nil, "on": nil, "yes": nil,
}

var falseBools = map[string]any{
	"false": nil, "0": nil, "off": nil, "no": nil,
}

var bools = map[string]any{
	"true": nil, "1": nil, "on": nil, "yes": nil,
	"false": nil, "0": nil, "off": nil, "no": nil,
}

// Accepted fails unless every value is a truthy boolean (true, 1, on, yes);
// an empty or missing value fails too. Marks the field as required.
func Accepted() *Rule {
	return &Rule{
		CurrentlyRequired: true,
		ValidationCallback: func(ctx ctxrules.ICtxRule, value []string) error {
			return requireAnswer(ctx, value, trueBools, "validation.accepted")
		},
	}
}

// AcceptedFn runs Accepted only when the callback returns true.
func AcceptedFn(fn func(ctx ctxrules.ICtxRule) bool) *Rule { return Conditional(fn, Accepted()) }

// Boolean fails if any non-empty value is not a recognised boolean string (true/false, 1/0, on/off, yes/no).
func Boolean() *Rule {
	return &Rule{
		CurrentlyRequired: false,
		ValidationCallback: func(ctx ctxrules.ICtxRule, values []string) error {
			for _, s := range values {
				s = strings.ToLower(strings.TrimSpace(s))
				if s == "" {
					continue
				}
				if _, ok := bools[s]; !ok {
					return NewValidationError(i18n.T(ctx, "validation.boolean"))
				}
			}
			return nil
		},
	}
}

// BooleanFn runs Boolean only when the callback returns true.
func BooleanFn(fn func(ctx ctxrules.ICtxRule) bool) *Rule { return Conditional(fn, Boolean()) }

// Declined fails unless every value is a falsy boolean (false, 0, off, no);
// an empty or missing value fails too. Marks the field as required.
func Declined() *Rule {
	return &Rule{
		CurrentlyRequired: true,
		ValidationCallback: func(ctx ctxrules.ICtxRule, value []string) error {
			return requireAnswer(ctx, value, falseBools, "validation.declined")
		},
	}
}

// requireAnswer fails unless there is a value and every one is among
// answers. A rule's requiredness only marks the field, so Accepted and
// Declined refuse a missing answer themselves.
func requireAnswer(ctx ctxrules.ICtxRule, value []string, answers map[string]any, key string) error {
	if len(value) == 0 {
		return NewValidationError(i18n.T(ctx, key))
	}
	for _, s := range value {
		if _, ok := answers[strings.ToLower(strings.TrimSpace(s))]; !ok {
			return NewValidationError(i18n.T(ctx, key))
		}
	}
	return nil
}

// DeclinedFn runs Declined only when the callback returns true.
func DeclinedFn(fn func(ctx ctxrules.ICtxRule) bool) *Rule { return Conditional(fn, Declined()) }
