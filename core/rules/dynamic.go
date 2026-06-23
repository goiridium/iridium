package rules

import (
	"github.com/iridiumgo/iridium/core/context/ctxRules"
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
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) *ValidationError {
			if !predicate(ctx) {
				return nil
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
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) *ValidationError {
			out := &ValidationError{}
			for _, r := range fn(ctx) {
				if r == nil {
					continue
				}
				if err := r.Validate(ctx, value); err != nil {
					out.Messages = append(out.Messages, err.Error())
				}
			}
			if out.Messages == nil || len(out.Messages) == 0 {
				return nil
			}
			return out
		},
	}
}
