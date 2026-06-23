package rules

import (
	"strings"

	"github.com/iridiumgo/iridium/core/context/ctxRules"
	"github.com/iridiumgo/iridium/i18n"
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

// Accepted fails if any non-empty value is not a truthy boolean (true, 1, on, yes).
// Marks the field as required.
func Accepted() *Rule {
	return &Rule{
		CurrentlyRequired: true,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) *ValidationError {
			for _, s := range value {
				s = strings.ToLower(strings.TrimSpace(s))
				if s == "" {
					continue
				}
				if _, ok := trueBools[s]; !ok {
					return NewValidationError(i18n.T("validation.accepted"))
				}
			}
			return nil
		},
	}
}

// AcceptedFn runs Accepted only when the callback returns true.
func AcceptedFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, Accepted()) }

// Boolean fails if any non-empty value is not a recognised boolean string (true/false, 1/0, on/off, yes/no).
func Boolean() *Rule {
	return &Rule{
		CurrentlyRequired: false,
		ValidationCallback: func(ctx ctxRules.ICtxRule, values []string) *ValidationError {
			for _, s := range values {
				s = strings.ToLower(strings.TrimSpace(s))
				if s == "" {
					continue
				}
				if _, ok := bools[s]; !ok {
					return NewValidationError(i18n.T("validation.boolean"))
				}
			}
			return nil
		},
	}
}

// BooleanFn runs Boolean only when the callback returns true.
func BooleanFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, Boolean()) }

// Declined fails if any non-empty value is not a falsy boolean (false, 0, off, no).
// Marks the field as required.
func Declined() *Rule {
	return &Rule{
		CurrentlyRequired: true,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) *ValidationError {
			for _, s := range value {
				s = strings.ToLower(strings.TrimSpace(s))
				if s == "" {
					continue
				}
				if _, ok := falseBools[s]; !ok {
					return NewValidationError(i18n.T("validation.declined"))
				}
			}
			return nil
		},
	}
}

// DeclinedFn runs Declined only when the callback returns true.
func DeclinedFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, Declined()) }
