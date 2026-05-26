package rules

import (
	"strings"

	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxRules"
	"github.com/iridiumgo/iridium/i18n"
)

// This file holds the "dynamic" rule constructors: variants whose arguments
// (and whether they run at all) are resolved at validation time from a callback
// rather than fixed when the form is defined. They deliberately take the
// non-generic ctxRules.ICtxRule so the rules package never needs to be generic -
// the field builders wrap a typed func(*ctxForm.Field[T]) ... via
// field.AdaptRuleCtx / AdaptRuleArgsN before handing it here.
//
// Convention: every dynamic arg callback returns its argument(s) followed by a
// trailing `run bool`. When run is false the rule is skipped entirely (the
// value passes), which is how a rule can be turned off per request.

// InFn is the dynamic variant of In. The callback returns the allowed set and
// whether the rule should run at all, both resolved per request from the live
// field context (model, request, sibling field values).
func InFn(fn func(ctx ctxRules.ICtxRule) (allowed []string, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			allowed, run := fn(ctx)
			if !run {
				return true, []string{}
			}
			set := collections.SetOf[string](allowed...)
			for _, v := range value {
				if v == "" {
					continue
				}
				if !set.Contains(v) {
					return false, w(i18n.T("validation.in", strings.Join(allowed, ", ")))
				}
			}
			return true, []string{}
		},
	}
}

// NotInFn is the dynamic variant of NotIn. The callback returns the disallowed
// set and whether the rule should run.
func NotInFn(fn func(ctx ctxRules.ICtxRule) (disallowed []string, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			disallowed, run := fn(ctx)
			if !run {
				return true, []string{}
			}
			set := collections.SetOf[string](disallowed...)
			for _, v := range value {
				if v == "" {
					continue
				}
				if set.Contains(v) {
					return false, w(i18n.T("validation.not_in", strings.Join(disallowed, ", ")))
				}
			}
			return true, []string{}
		},
	}
}

// Conditional wraps a rule so it only runs when predicate returns true at
// validation time. When the predicate returns false the wrapped rule is treated
// as absent (the value passes). This backs the conditional Fn variants of
// no-arg rules (EmailFn, RequiredFn, ...).
//
// Requiredness is propagated dynamically: if the predicate is false the wrapped
// rule contributes no requiredness, and when true it defers to the wrapped
// rule's own (possibly dynamic) Required. This is what lets toggling a Required
// rule off also clear the field's required state.
func Conditional(predicate func(ctx ctxRules.ICtxRule) bool, rule *Rule) *Rule {
	return &Rule{
		RequiredFn: func(ctx ctxRules.ICtxRule) bool {
			return predicate(ctx) && rule.Required(ctx)
		},
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			if !predicate(ctx) {
				return true, []string{}
			}
			return rule.ValidationCallback(ctx, value)
		},
	}
}

// Dynamic builds the entire rule set for a field at validation time from a
// callback (backs the RulesFn builders). The returned rules are run in order
// and their results aggregated; requiredness is the OR of the resolved rules'
// (possibly dynamic) Required, so a Required rule surfaced dynamically still
// marks the field required after validation.
func Dynamic(fn func(ctx ctxRules.ICtxRule) []*Rule) *Rule {
	return &Rule{
		RequiredFn: func(ctx ctxRules.ICtxRule) bool {
			for _, r := range fn(ctx) {
				if r != nil && r.Required(ctx) {
					return true
				}
			}
			return false
		},
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			ok := true
			var msgs []string
			for _, r := range fn(ctx) {
				if r == nil {
					continue
				}
				if pass, m := r.Validate(ctx, value); !pass {
					ok = false
					msgs = append(msgs, m...)
				}
			}
			return ok, msgs
		},
	}
}
