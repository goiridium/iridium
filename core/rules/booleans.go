package rules

import (
	"slices"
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

// Accepted passes when every non-empty value represents an explicit user “yes/accept”.
func Accepted() *Rule {
	return &Rule{
		CurrentlyRequired: true,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, s := range value {
				s = strings.ToLower(strings.TrimSpace(s))
				if s == "" {
					continue
				}
				if _, ok := trueBools[s]; !ok {
					return false, w(i18n.T("validation.accepted"))
				}
			}
			return true, []string{}
		},
	}
}

// AcceptedIf requires Accepted to pass only if another field equals a specific value.
func AcceptedIf(field string, equals []string) *Rule {
	return &Rule{
		CurrentlyRequired: false,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			if other, err := ctx.GetArr(field); err == nil && slices.Equal(other, equals) {
				return Accepted().ValidationCallback(ctx, value)
			}
			return true, []string{}
		},
	}
}

// Boolean passes when every non-empty value is a valid boolean representation.
func Boolean() *Rule {
	return &Rule{
		CurrentlyRequired: false,
		ValidationCallback: func(ctx ctxRules.ICtxRule, values []string) (bool, []string) {
			for _, s := range values {
				s = strings.ToLower(strings.TrimSpace(s))
				if s == "" {
					continue
				}
				if _, ok := bools[s]; !ok {
					return false, w(i18n.T("validation.boolean"))
				}
			}
			return true, nil
		},
	}
}

// Declined passes when every non-empty value represents an explicit user “no/decline”.
func Declined() *Rule {
	return &Rule{
		CurrentlyRequired: true,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, s := range value {
				s = strings.ToLower(strings.TrimSpace(s))
				if s == "" {
					continue
				}
				if _, ok := falseBools[s]; !ok {
					return false, w(i18n.T("validation.declined"))
				}
			}
			return true, []string{}
		},
	}
}

// DeclinedIf requires Declined to pass only if another field equals a specific value.
func DeclinedIf(field, equals string) *Rule {
	return &Rule{
		CurrentlyRequired: false,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			if other, err := ctx.GetArr(field); err == nil && len(other) > 0 && other[0] == equals {
				return Declined().ValidationCallback(ctx, value)
			}
			return true, []string{}
		},
	}
}

// --- Fn (dynamic) variants ---

// AcceptedFn runs Accepted only when the callback returns true.
func AcceptedFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, Accepted()) }

// BooleanFn runs Boolean only when the callback returns true.
func BooleanFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, Boolean()) }

// DeclinedFn runs Declined only when the callback returns true.
func DeclinedFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, Declined()) }

// AcceptedIfFn is the dynamic variant of AcceptedIf: field name, expected values,
// and whether the rule runs are all resolved per request.
func AcceptedIfFn(fn func(ctx ctxRules.ICtxRule) (field string, equals []string, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			field, equals, run := fn(ctx)
			if !run {
				return true, []string{}
			}
			return AcceptedIf(field, equals).ValidationCallback(ctx, value)
		},
	}
}

// DeclinedIfFn is the dynamic variant of DeclinedIf.
func DeclinedIfFn(fn func(ctx ctxRules.ICtxRule) (field string, equals string, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			field, equals, run := fn(ctx)
			if !run {
				return true, []string{}
			}
			return DeclinedIf(field, equals).ValidationCallback(ctx, value)
		},
	}
}
