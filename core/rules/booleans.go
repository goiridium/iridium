package rules

import (
	"strings"

	"github.com/iridiumgo/iridium/core/context/ctxRules"
	"github.com/iridiumgo/iridium/i18n"
)

// Accepted passes when every non-empty value represents an explicit user “yes/accept”.
func Accepted() Rule {
	acceptedMap := map[string]bool{"yes": true, "on": true, "1": true, "true": true}
	return Rule{
		DeterminesRequiredState: true, // Usually, if you check "Accepted", you require the user to say yes.
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, string) {
			for _, s := range value {
				if s == "" {
					continue
				}
				if !acceptedMap[strings.ToLower(strings.TrimSpace(s))] {
					return false, i18n.T("validation.accepted")
				}
			}
			return true, ""
		},
	}
}

// AcceptedIf requires Accepted to pass only if another field equals a specific value.
func AcceptedIf(field string, equals string) Rule {
	return Rule{
		DeterminesRequiredState: false, // Requirement is conditional, hard to mark static UI asterisk
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, string) {
			if other, err := ctx.GetArr(field); err == nil && len(other) > 0 && other[0] == equals {
				return Accepted().ValidationCallback(ctx, value)
			}
			return true, ""
		},
	}
}

// Boolean passes when every non-empty value is a valid boolean representation.
func Boolean() Rule {
	valid := map[string]bool{
		"true": true, "false": true,
		"1": true, "0": true,
		"on": true, "off": true,
		"yes": true, "no": true,
	}
	return Rule{
		DeterminesRequiredState: false,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, string) {
			for _, s := range value {
				if s == "" {
					continue
				}
				if !valid[strings.ToLower(strings.TrimSpace(s))] {
					return false, i18n.T("validation.boolean")
				}
			}
			return true, ""
		},
	}
}

// Declined passes when every non-empty value represents an explicit user “no/decline”.
func Declined() Rule {
	declinedMap := map[string]bool{"no": true, "off": true, "0": true, "false": true}
	return Rule{
		DeterminesRequiredState: true,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, string) {
			for _, s := range value {
				if s == "" {
					continue
				}
				if !declinedMap[strings.ToLower(strings.TrimSpace(s))] {
					return false, i18n.T("validation.declined")
				}
			}
			return true, ""
		},
	}
}

// DeclinedIf requires Declined to pass only if another field equals a specific value.
func DeclinedIf(field, equals string) Rule {
	return Rule{
		DeterminesRequiredState: false,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, string) {
			if other, err := ctx.GetArr(field); err == nil && len(other) > 0 && other[0] == equals {
				return Declined().ValidationCallback(ctx, value)
			}
			return true, ""
		},
	}
}
